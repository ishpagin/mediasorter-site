// mediasorter-site: the product page. Go renders the whole page, Vue (web/) only brings the hero table and the
// download button to life. The latest release comes from the GitHub API, refreshed hourly.
//
//	PORT=8080 GITHUB_TOKEN=... mediasorter-site
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

const repo = "ishpagin/mediasorter"

//go:embed page.html
var pageSrc string

//go:embed all:web/dist
var dist embed.FS

// File: one download of a release, with what the system needs to run it
type File struct {
	OS    string `json:"os"` // windows | mac | linux, matched against the visitor's system
	Label string `json:"label"`
	Note  string `json:"note"`
	Name  string `json:"-"`
	URL   string `json:"url"`
	MB    int    `json:"mb"`
	Sys   string `json:"sys"` // which system versions it runs on
	Mem   string `json:"mem"` // what happens with 8 GB of memory, it differs per system
	Reqs  []Req  `json:"reqs"`
}

// Req: one part of the computer, what it runs on and what makes it fast (Good may be empty)
type Req struct {
	What string `json:"what"`
	Min  string `json:"min"`
	Good string `json:"good"`
}

type Release struct {
	Tag   string
	Date  time.Time
	Files []File
}

func files() []File {
	// memory: the first scan holds the models and takes 5-7 GB itself (measured, see README of mediasorter)
	out := []File{
		{OS: "windows", Label: "Windows", Note: "10 и 11, x64", Name: "Mediasorter-windows-x64.zip",
			Sys: "Windows 10 версии 1903 и новее или Windows 11, 64-битная",
			Mem: "Запустится, но первый разбор пойдёт через файл подкачки и в разы медленнее", Reqs: []Req{
				{"Процессор", "64-битный, 4 ядра", "8 ядер и больше"},
				{"Видеокарта", "Не нужна", "Любая с DirectX 12: NVIDIA, AMD или Intel, подключится сама"},
				{"Диск", "5 ГБ свободно", "SSD"},
			}},
		{OS: "mac", Label: "macOS", Note: "Apple Silicon, M1 и новее", Name: "Mediasorter-macos-arm64.zip",
			Sys: "macOS 11 Big Sur и новее",
			Mem: "Запустится, но на первом разборе macOS уйдёт в своп и всё замедлится", Reqs: []Req{
				{"Процессор", "Apple M1 и новее. На Mac с Intel не запустится", "M1 Pro и выше"},
				{"Видеокарта", "Встроенная, подключается сама", ""},
				{"Диск", "5 ГБ свободно", ""},
			}},
		{OS: "linux", Label: "Linux", Note: "x64, нужен WebKitGTK 4.1", Name: "Mediasorter-linux-x64.tar.gz",
			Sys: "x64 с glibc 2.34 и WebKitGTK 4.1: Ubuntu 22.04, Debian 12, Fedora 36 или новее",
			Mem: "Хватит, если на время первого разбора закрыть браузер", Reqs: []Req{
				{"Процессор", "64-битный, 4 ядра", "8 ядер и больше"},
				{"Видеокарта", "Не нужна", "NVIDIA с драйвером 525 и новее, программа один раз докачает CUDA (1.5 ГБ)"},
				{"Диск", "5 ГБ свободно, 8 ГБ с NVIDIA", "SSD"},
			}},
	}
	for i := range out {
		out[i].URL = "https://github.com/" + repo + "/releases/latest/download/" + out[i].Name
	}
	return out
}

// fetchRelease: the latest release; on any error the caller keeps what it had (the links work without it)
func fetchRelease() (*Release, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	c := http.Client{Timeout: 10 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: %s", resp.Status)
	}
	var gh struct {
		Tag    string    `json:"tag_name"`
		Date   time.Time `json:"published_at"`
		Assets []struct {
			Name string `json:"name"`
			Size int    `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return nil, err
	}
	r := &Release{Tag: gh.Tag, Date: gh.Date, Files: files()}
	for i, f := range r.Files {
		for _, a := range gh.Assets {
			if a.Name == f.Name {
				r.Files[i].MB = (a.Size + 1<<19) >> 20
			}
		}
	}
	return r, nil
}

// Tile: a print on the hero table, at its sorted place (x, y in % of the table)
type Tile struct {
	Pile  int           `json:"pile"`
	X     float64       `json:"x"`
	Y     float64       `json:"y"`
	Rot   float64       `json:"rot"`
	Best  bool          `json:"best"`
	Photo template.HTML `json:"photo"`
}

type Pile struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
}

// shots: the drawings on the prints, a few colours apart so a pile does not look copy-pasted
var shots = [][]string{
	{ // a person
		`<rect width="40" height="50" fill="%s"/><circle cx="20" cy="21" r="8" fill="#F3E3D3"/><path d="M5 50c2-11 8-16 15-16s13 5 15 16z" fill="%s"/>`,
		"#A9BED1", "#5D7A93", "#B9AFC9", "#6F6387", "#8FA59B", "#4F6B5E", "#E8C99B", "#9C7A45", "#A9BED1", "#7C5C5C",
	},
	{ // the sea
		`<rect width="40" height="50" fill="%s"/><rect y="28" width="40" height="22" fill="%s"/><path d="M0 33q5-2 10 0t10 0 10 0 10 0" stroke="#FBFBF8" stroke-width="1.2" fill="none" opacity=".7"/>`,
		"#CFDCE6", "#5D86A6", "#DCE5EC", "#4E7898", "#E6DDD0", "#6C93AD", "#D3E0E8", "#3F6E90", "#E8E2D6", "#5A8AA8",
	},
	{ // a document
		`<rect width="40" height="50" fill="%s"/><rect x="8" y="7" width="24" height="36" fill="#FBFBF8"/><path d="M12 14h16M12 19h16M12 24h11M12 31h16M12 36h9" stroke="%s" stroke-width="1.6"/>`,
		"#8FA59B", "#9AA3AB", "#B9AFC9", "#9AA3AB", "#A9BED1", "#9AA3AB", "#E8C99B", "#9AA3AB", "#8FA59B", "#9AA3AB",
	},
	{ // a series of the same sunset, the sun a bit lower each time
		`<rect width="40" height="50" fill="%s"/><circle cx="20" cy="%s" r="7" fill="#F2B705"/><rect y="32" width="40" height="18" fill="#6B5B73"/>`,
		"#E8C99B", "27", "#EBC497", "28.5", "#E6C29A", "30", "#E9C595", "31.5", "#E4C79C", "33",
	},
}

func table() ([]Pile, []Tile) {
	names := []string{"Мама", "Море", "Документы", "Серия"}
	var piles []Pile
	var tiles []Tile
	for p, s := range shots {
		x := 2 + float64(p)*24.5
		piles = append(piles, Pile{Name: names[p], X: x})
		for j := 0; j < 5; j++ {
			svg := fmt.Sprintf(s[0], s[1+2*j], s[2+2*j])
			tiles = append(tiles, Tile{
				Pile: p, X: x + float64(j%2)*1.4, Y: 12 + float64(j)*13.5,
				Rot:   float64((p*5+j*3)%7-3) * 8 / 10, // a hand-made pile, not a grid
				Best:  p == 3 && j == 2,
				Photo: template.HTML(`<svg viewBox="0 0 40 50" preserveAspectRatio="xMidYMid slice" aria-hidden="true">` + svg + `</svg>`),
			})
		}
	}
	return piles, tiles
}

func main() {
	page := template.Must(template.New("page").Funcs(template.FuncMap{
		"json": func(v any) (string, error) { // props for a Vue island, escaped by the attribute context
			b, err := json.Marshal(v)
			return string(b), err
		},
		"date": func(t time.Time) string {
			months := []string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября",
				"октября", "ноября", "декабря"}
			return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
		},
	}).Parse(pageSrc))

	static, _ := fs.Sub(dist, "web/dist")
	ver := hashOf(static) // cache busting for app.js / app.css

	var rel atomic.Pointer[Release]
	rel.Store(&Release{Files: files()})
	go func() {
		for {
			if r, err := fetchRelease(); err != nil {
				log.Printf("release: %v", err)
			} else {
				rel.Store(r)
			}
			time.Sleep(time.Hour)
		}
	}()

	piles, tiles := table()
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", cached(http.FileServerFS(static))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		err := page.Execute(&buf, map[string]any{
			"Release": rel.Load(), "Piles": piles, "Tiles": tiles, "Ver": ver, "Year": time.Now().Year(),
		})
		if err != nil {
			log.Print(err)
			http.Error(w, "page error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		buf.WriteTo(w)
	})

	addr := ":" + env("PORT", "8080")
	log.Printf("mediasorter-site on %s", addr)
	log.Fatal(http.ListenAndServe(addr, headers(mux)))
}

func headers(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.ServeHTTP(w, r)
	})
}

// cached: app.js / app.css carry ?v=<hash>, the rest (font, logo) changes about never
func cached(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		h.ServeHTTP(w, r)
	})
}

func hashOf(fsys fs.FS) string {
	h := sha256.New()
	for _, name := range []string{"app.js", "app.css"} {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			log.Fatalf("web/dist/%s: %v (run npm run build in web/)", name, err)
		}
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:10]
}

func env(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return def
}
