package main

import (
	"compress/gzip"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// get: status, headers and body of one request to the whole site (gzip and headers included)
func get(t *testing.T, h http.Handler, path string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	res := w.Result()
	var body io.Reader = res.Body
	if res.Header.Get("Content-Encoding") == "gzip" {
		z, err := gzip.NewReader(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = z
	}
	b, _ := io.ReadAll(body)
	return res, string(b)
}

var cyrillic = regexp.MustCompile(`[а-яА-ЯёЁ]`)

func TestSite(t *testing.T) {
	s, static, err := load()
	if err != nil {
		t.Fatal(err)
	}
	h := headers(gzipped(s.routes(static)))

	res, en := get(t, h, "/", "Accept-Encoding", "gzip")
	if res.StatusCode != 200 || res.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(en, `<html lang="en">`) {
		t.Fatalf("/: %d %q, lang en: %v", res.StatusCode, res.Header.Get("Content-Encoding"), strings.Contains(en, `lang="en"`))
	}
	for _, want := range []string{`rel="canonical" href="` + base + `/"`, `hreflang="ru" href="` + base + `/ru/"`, `hreflang="x-default"`, `og-en.png`} {
		if !strings.Contains(en, want) {
			t.Errorf("/ lacks %s", want)
		}
	}
	m := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(en)
	var ld struct {
		Graph []struct {
			Type       string `json:"@type"`
			MainEntity []any  `json:"mainEntity"`
		} `json:"@graph"`
	}
	if m == nil || json.Unmarshal([]byte(m[1]), &ld) != nil || len(ld.Graph) != 2 || ld.Graph[0].Type != "SoftwareApplication" || len(ld.Graph[1].MainEntity) < 5 {
		t.Fatalf("structured data: %+v", ld)
	}

	res, ru := get(t, h, "/ru/")
	if res.StatusCode != 200 || !strings.Contains(ru, `<html lang="ru">`) || !strings.Contains(res.Header.Get("Set-Cookie"), "lang=ru") {
		t.Fatalf("/ru/: %d, cookie %q", res.StatusCode, res.Header.Get("Set-Cookie"))
	}
	// Russian picked before: / sends there, unless the visitor just pressed EN on the Russian page
	if res, _ := get(t, h, "/", "Cookie", "lang=ru"); res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/ru/" {
		t.Errorf("remembered ru: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if res, _ := get(t, h, "/", "Cookie", "lang=ru", "Referer", base+"/ru/"); res.StatusCode != 200 || !strings.Contains(res.Header.Get("Set-Cookie"), "lang=en") {
		t.Errorf("switch to en: %d %q", res.StatusCode, res.Header.Get("Set-Cookie"))
	}

	// the English page and its markdown carry no Russian left untranslated
	_, md := get(t, h, "/index.md")
	if !strings.HasPrefix(md, "# ") || !strings.Contains(md, "## ") || cyrillic.MatchString(md) {
		t.Errorf("/index.md: %.300s\nRussian: %q", md, cyrillic.FindAllString(md, 5))
	}
	if _, md := get(t, h, "/ru/index.md"); !cyrillic.MatchString(md) {
		t.Error("/ru/index.md is not Russian")
	}
	if _, llms := get(t, h, "/llms.txt"); !strings.HasPrefix(llms, "# Mediasorter") {
		t.Errorf("/llms.txt: %.80s", llms)
	}
	if _, r := get(t, h, "/robots.txt"); !strings.Contains(r, "Sitemap: "+base+"/sitemap.xml") {
		t.Errorf("/robots.txt: %s", r)
	}
	_, sm := get(t, h, "/sitemap.xml")
	var urls struct {
		URL []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(sm), &urls); err != nil || len(urls.URL) != 2 {
		t.Errorf("/sitemap.xml: %v %+v", err, urls)
	}
	if res, _ := get(t, h, "/ru"); res.StatusCode != http.StatusMovedPermanently {
		t.Errorf("/ru: %d", res.StatusCode)
	}
	if res, body := get(t, h, "/ru/nope"); res.StatusCode != 404 || !strings.Contains(body, `lang="ru"`) {
		t.Errorf("404: %d", res.StatusCode)
	}
}
