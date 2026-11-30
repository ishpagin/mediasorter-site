// mediasorter-site: the product page, English at / and Russian at /ru/. Go renders the whole page, Vue (web/)
// only brings the download picker, the theme switch and Кадрик the mascot to life. The latest release comes
// from the GitHub API, refreshed hourly. For search engines and LLMs: sitemap.xml, robots.txt, llms.txt and
// every page as markdown (index.md).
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
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const repo = "ishpagin/mediasorter"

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

// htmlOf: our own drawings, not user input
func htmlOf(s string) template.HTML { return template.HTML(s) }

func comics() Comics {
	var raw struct{ LaneA, LaneB [][2]string }
	if err := json.Unmarshal(comicsSrc, &raw); err != nil {
		log.Fatalf("art/comics.json: %v", err)
	}
	conv := func(in [][2]string) []Frame {
		out := make([]Frame, len(in))
		for i, f := range in {
			out[i] = Frame{Cap: f[0], Art: htmlOf(f[1])}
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
	MB    map[string]int // asset name -> size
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
	r := &Release{Tag: gh.Tag, Date: gh.Date, MB: map[string]int{}}
	for _, a := range gh.Assets {
		r.MB[a.Name] = (a.Size + 1<<19) >> 20
	}
	return r, nil
}

// in: the release with its downloads described in lang
func (r *Release) in(lang string) *Release {
	out := *r
	out.Files = filesIn(lang)
	for i := range out.Files {
		out.Files[i].MB = r.MB[out.Files[i].Name]
	}
	return &out
}

func funcs(lang string) template.FuncMap {
	return template.FuncMap{
		"json": func(v any) (string, error) { // props for a Vue island, escaped by the attribute context
			b, err := json.Marshal(v)
			return string(b), err
		},
		"inc":       func(i int) int { return i + 1 },
		"helpLabel": func(os string) string { return helpLabelIn(lang, os) },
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
		"date": func(t time.Time) string { return dateIn(lang, t) },
	}
}

// site: each page rendered once per release (it only changes with it), with its markdown read off it
type site struct {
	tmpl  map[string]*template.Template
	art   Comics
	ver   string
	rel   atomic.Pointer[Release]
	mu    sync.Mutex
	for_  *Release // the release cache is for
	cache map[string]*rendered
}

type rendered struct {
	html []byte
	md   string
}

func (s *site) page(lang string) (*rendered, error) {
	r := s.rel.Load()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.for_ != r {
		s.for_, s.cache = r, map[string]*rendered{}
	}
	if p := s.cache[lang]; p != nil {
		return p, nil
	}
	data := map[string]any{
		"Lang": lang, "Base": base, "URL": base + pathOf(lang), "MD": base + pathOf(lang) + "index.md",
		"Release": r.in(lang), "Comics": comicsIn(lang, s.art), "Ver": s.ver, "Year": time.Now().Year(),
	}
	var buf bytes.Buffer
	name := "page." + lang + ".html"
	if err := s.tmpl[lang].ExecuteTemplate(&buf, name, data); err != nil {
		return nil, err
	}
	// the structured data comes from the page itself (its FAQ and description), so render it twice
	faq, desc, md := readPage(buf.Bytes(), base+pathOf(lang))
	data["LD"] = ld(lang, r, faq, desc)
	buf.Reset()
	if err := s.tmpl[lang].ExecuteTemplate(&buf, name, data); err != nil {
		return nil, err
	}
	p := &rendered{buf.Bytes(), md}
	s.cache[lang] = p
	return p, nil
}

// load: the site with both pages rendered once, so a broken template fails the start, not the first visitor
func load() (*site, fs.FS, error) {
	static, _ := fs.Sub(dist, "web/dist")
	s := &site{tmpl: map[string]*template.Template{}, art: comics(), ver: hashOf(static)} // ver: cache busting
	for _, l := range langs {
		t, err := template.New("").Funcs(funcs(l)).ParseFS(i18nFS, "i18n/shared.html", "i18n/page."+l+".html")
		if err != nil {
			return nil, nil, err
		}
		s.tmpl[l] = t
	}
	s.rel.Store(&Release{})
	for _, l := range langs {
		if _, err := s.page(l); err != nil {
			return nil, nil, fmt.Errorf("page %s: %w", l, err)
		}
	}
	return s, static, nil
}

func main() {
	s, static, err := load()
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		for {
			if r, err := fetchRelease(); err != nil {
				log.Printf("release: %v", err)
			} else {
				s.rel.Store(r)
			}
			time.Sleep(time.Hour)
		}
	}()

	addr := ":" + env("PORT", "8080")
	log.Printf("mediasorter-site on %s", addr)
	log.Fatal(http.ListenAndServe(addr, headers(gzipped(s.routes(static)))))
}

func (s *site) routes(static fs.FS) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", cached(http.FileServerFS(static))))
	htmlPage := func(lang string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if lang == "en" && remembers(r, "ru") { // came back to / after picking Russian: go there again
				http.Redirect(w, r, "/ru/", http.StatusFound)
				return
			}
			p, err := s.page(lang)
			if err != nil {
				log.Print(err)
				http.Error(w, "page error", http.StatusInternalServerError)
				return
			}
			if lang == "ru" || switched(r) {
				http.SetCookie(w, &http.Cookie{Name: "lang", Value: lang, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
			}
			w.Header().Set("Vary", "Cookie")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=300")
			w.Write(p.html)
		}
	}
	text := func(ctype string, body func() (string, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, err := body()
			if err != nil {
				log.Print(err)
				http.Error(w, "error", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", ctype+"; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=3600")
			io.WriteString(w, b)
		}
	}
	md := func(lang string) func() (string, error) {
		return func() (string, error) {
			p, err := s.page(lang)
			if err != nil {
				return "", err
			}
			return p.md, nil
		}
	}
	for _, l := range langs {
		mux.HandleFunc("GET "+pathOf(l)+"{$}", htmlPage(l))
		mux.HandleFunc("GET "+pathOf(l)+"index.md", text("text/markdown", md(l)))
	}
	mux.Handle("GET /ru", http.RedirectHandler("/ru/", http.StatusMovedPermanently))
	mux.HandleFunc("GET /robots.txt", text("text/plain", func() (string, error) { return robots, nil }))
	mux.HandleFunc("GET /sitemap.xml", text("application/xml", func() (string, error) {
		if r := s.rel.Load(); r.Tag != "" {
			return sitemap(r.Date.Format("2006-01-02")), nil
		}
		return sitemap(time.Now().Format("2006-01-02")), nil
	}))
	mux.HandleFunc("GET /llms.txt", text("text/plain", func() (string, error) {
		b, err := i18nFS.ReadFile("i18n/llms.en.md")
		return string(b), err
	}))
	mux.HandleFunc("GET /llms-full.txt", text("text/plain", md("en")))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		lang := "en"
		if strings.HasPrefix(r.URL.Path, "/ru/") {
			lang = "ru"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		s.tmpl[lang].ExecuteTemplate(w, "notfound", map[string]any{"Lang": lang, "Ver": s.ver})
	})
	return mux
}

// remembers: the visitor picked lang on an earlier visit (the cookie the language switch leaves)
func remembers(r *http.Request, lang string) bool {
	c, err := r.Cookie("lang")
	return err == nil && c.Value == lang && !switched(r)
}

// switched: the visitor came here with the language switch, from the other language's page of this site
func switched(r *http.Request) bool {
	ref := r.Header.Get("Referer")
	return strings.HasPrefix(ref, base+"/ru/") || strings.HasPrefix(ref, "http://"+r.Host+"/ru/")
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
