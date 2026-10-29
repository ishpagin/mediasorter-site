// mediasorter-site: the product page. Go renders the whole page, Vue (web/) only brings the download picker,
// the theme switch and Кадрик the mascot to life. The latest release comes from the GitHub API, refreshed hourly.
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

// revision: the commit this build came from, written by the deploy workflow ("dev" locally); sent as
// X-Revision so the workflow can tell when Amvera has switched to it
//
//go:embed REVISION
var revision string

//go:embed all:web/dist
var dist embed.FS

// comics: the two lanes of "Две истории", [caption, svg] per frame, drawn in the mockup generator
//
//go:embed art/comics.json
var comicsSrc []byte

type Comics struct{ LaneA, LaneB []Frame }

type Frame struct {
	Cap string
	Art template.HTML
}

func comics() Comics {
	var raw struct{ LaneA, LaneB [][2]string }
	if err := json.Unmarshal(comicsSrc, &raw); err != nil {
		log.Fatalf("art/comics.json: %v", err)
	}
	conv := func(in [][2]string) []Frame {
		out := make([]Frame, len(in))
		for i, f := range in {
			out[i] = Frame{Cap: f[0], Art: template.HTML(f[1])} // our own drawings, not user input
		}
		return out
	}
	return Comics{conv(raw.LaneA), conv(raw.LaneB)}
}

// File: one download of a release, with what the system needs to run it
type File struct {
	OS    string `json:"os"` // windows | mac | linux, matched against the visitor's system
	Label string `json:"label"`
	Note  string `json:"note"`
	Name  string `json:"-"`
	URL   string `json:"url"`
	MB    int    `json:"mb"`
	Sys   string `json:"sys"`  // which system versions it runs on
	Mem   string `json:"mem"`  // what happens with 8 GB of memory, it differs per system
	How   string `json:"how"`  // first launch, including how to get past the unsigned-app warning
	Why   string `json:"why"`  // why the system warns, shown on hover next to How
	Help  string `json:"help"` // the OS vendor's own page about that warning, so it doesn't look like we push a virus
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
			Sys:  "Windows 10 версии 1903 и новее или Windows 11, 64-битная",
			Mem:  "Запустится, но первый разбор пойдёт через файл подкачки и в разы медленнее",
			How:  "Распакуй и запусти Mediasorter.exe. Если Windows скажет \"защитила компьютер\", нажми Подробнее, потом Выполнить в любом случае. Это нормально для программы без платной подписи.",
			Why:  "SmartScreen предупреждает о любой программе, которую ещё мало кто скачивал или у которой нет платной подписи. Это не значит, что внутри вирус: так Windows встречает почти все домашние и открытые программы.",
			Help: "https://learn.microsoft.com/ru-ru/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/",
			Reqs: []Req{
				{"Процессор", "64-битный, 4 ядра", "8 ядер и больше"},
				{"Видеокарта", "Не нужна", "Любая с DirectX 12: NVIDIA, AMD или Intel, подключится сама"},
				{"Диск", "5 ГБ свободно", "SSD"},
			}},
		{OS: "mac", Label: "macOS", Note: "Apple Silicon, M1 и новее", Name: "Mediasorter-macos-arm64.zip",
			Sys:  "macOS 11 Big Sur и новее",
			Mem:  "Запустится, но на первом разборе macOS уйдёт в своп и всё замедлится",
			How:  "Перетащи в Программы. В первый раз macOS не даст открыть: зайди в Системные настройки, Конфиденциальность и безопасность и нажми Всё равно открыть.",
			Why:  "Apple пускает без вопросов только программы, за которые разработчик платит $99 в год за подпись и проверку. У Mediasorter такой подписи нет, поэтому macOS один раз спрашивает, доверяешь ли ты ей.",
			Help: "https://support.apple.com/ru-ru/102445",
			Reqs: []Req{
				{"Процессор", "Apple M1 и новее. На Mac с Intel не запустится", "M1 Pro и выше"},
				{"Видеокарта", "Встроенная, подключается сама", ""},
				{"Диск", "5 ГБ свободно", ""},
			}},
		{OS: "linux", Label: "Linux", Note: "x64, нужен WebKitGTK 4.1", Name: "Mediasorter-linux-x64.tar.gz",
			Sys: "x64 с glibc 2.34 и WebKitGTK 4.1: Ubuntu 22.04, Debian 12, Fedora 36 или новее",
			Mem: "Хватит, если на время первого разбора закрыть браузер",
			How: "Распакуй и запусти ./mediasorter. Чтобы он появился в меню, запусти ./install.sh.",
			Reqs: []Req{
				{"Процессор", "64-битный, 4 ядра", "8 ядер и больше"},
				{"Видеокарта", "Не нужна", "NVIDIA с драйвером 525 и новее, программа один раз докачает CUDA (1,5 ГБ)"},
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

func main() {
	page := template.Must(template.New("page").Funcs(template.FuncMap{
		"json": func(v any) (string, error) { // props for a Vue island, escaped by the attribute context
			b, err := json.Marshal(v)
			return string(b), err
		},
		"inc":       func(i int) int { return i + 1 },
		"helpLabel": helpLabel,
		"add":       func(a, b int) int { return a + b },
		"split":     strings.Fields,
		"splitc":    func(s string) []string { return strings.Split(s, ":") },
		"dict": func(kv ...any) map[string]any { // args for {{template}}: "key", value, ...
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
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

	art := comics()
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", cached(http.FileServerFS(static))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		err := page.Execute(&buf, map[string]any{
			"Release": rel.Load(), "Comics": art, "Ver": ver, "Year": time.Now().Year(),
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
		w.Header().Set("X-Revision", strings.TrimSpace(revision))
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

// helpLabel: the link text for File.Help, naming whose page it is
func helpLabel(os string) string {
	if os == "mac" {
		return "Как это устроено, объясняет Apple"
	}
	return "Что это за фильтр, объясняет Microsoft"
}
