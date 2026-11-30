package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// What search engines and LLMs get besides the page: the page as markdown (one source with the HTML, so they
// never drift), its FAQ as structured data, robots.txt, sitemap.xml and llms.txt.

// QA: one question of the FAQ, for FAQPage structured data
type QA struct{ Q, A string }

// readPage: the FAQ and a markdown version of the rendered page (its <main>, decoration left out)
func readPage(page []byte, pageURL string) (faq []QA, desc, md string) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil, "", ""
	}
	var title string
	var main *html.Node
	for n := range doc.Descendants() {
		switch {
		case n.DataAtom == atom.Title && title == "":
			title = text(n)
		case n.DataAtom == atom.Meta && attr(n, "name") == "description":
			desc = attr(n, "content")
		case n.DataAtom == atom.Main:
			main = n
		case n.DataAtom == atom.Details:
			var q QA
			for c := range n.ChildNodes() {
				if c.DataAtom == atom.Summary {
					q.Q = text(c)
				} else if c.Type == html.ElementNode {
					q.A = strings.TrimSpace(q.A + " " + text(c))
				}
			}
			faq = append(faq, q)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n> %s\n\nSource: %s\n", title, desc, pageURL)
	if main != nil {
		m := &mdWriter{b: &b, url: pageURL}
		m.node(main)
	}
	return faq, desc, regexp.MustCompile(`\n{3,}`).ReplaceAllString(strings.TrimSpace(b.String()), "\n\n") + "\n"
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

var spaces = regexp.MustCompile(`\s+`)

// text: the visible words of a node, whitespace collapsed
func text(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode && !hidden(d.Parent) {
			b.WriteString(d.Data)
		}
	}
	return strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
}

// hidden: drawings, scripts and pure decoration, none of it words a reader needs
func hidden(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		switch n.DataAtom {
		case atom.Svg, atom.Script, atom.Style, atom.Img:
			return true
		}
		if attr(n, "aria-hidden") == "true" {
			return true
		}
		for _, c := range strings.Fields(attr(n, "class")) {
			if c == "edge" || c == "no" { // film edge print and frame numbers
				return true
			}
		}
	}
	return false
}

type mdWriter struct {
	b   *strings.Builder
	url string
}

func (m *mdWriter) node(n *html.Node) {
	if n.Type == html.ElementNode && hidden(n) {
		return
	}
	if l := attr(n, "aria-label"); attr(n, "role") == "img" && l != "" { // a drawn screen: its description
		fmt.Fprintf(m.b, "\n\n_%s_\n\n", l)
		return
	}
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3:
		fmt.Fprintf(m.b, "\n\n%s %s\n\n", strings.Repeat("#", int(n.Data[1]-'0')), text(n))
		return
	case atom.Summary:
		fmt.Fprintf(m.b, "\n\n### %s\n\n", text(n))
		return
	case atom.P, atom.Figcaption, atom.Li, atom.Dt, atom.Dd:
		prefix := ""
		if n.DataAtom == atom.Li {
			prefix = "- "
		}
		if s := m.inline(n); s != "" {
			fmt.Fprintf(m.b, "\n%s%s\n", prefix, s)
		}
		return
	}
	for c := range n.ChildNodes() {
		m.node(c)
	}
}

// inline: a paragraph with its links, bold and code kept
func (m *mdWriter) inline(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := range n.ChildNodes() {
			if c.Type == html.ElementNode && hidden(c) {
				continue
			}
			switch {
			case c.Type == html.TextNode:
				b.WriteString(c.Data)
			case c.DataAtom == atom.A:
				href := attr(c, "href")
				if strings.HasPrefix(href, "#") {
					href = m.url + href
				}
				fmt.Fprintf(&b, "[%s](%s)", text(c), href)
			case c.DataAtom == atom.B || c.DataAtom == atom.Strong:
				fmt.Fprintf(&b, "**%s**", text(c))
			case c.DataAtom == atom.Code:
				fmt.Fprintf(&b, "`%s`", text(c))
			default: // a span or a tooltip next to a link: keep the words apart
				b.WriteString(" ")
				walk(c)
				b.WriteString(" ")
			}
		}
	}
	walk(n)
	return strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
}

// ld: structured data for search: the app (free, three systems, the latest version) and the FAQ
func ld(lang string, r *Release, faq []QA, desc string) map[string]any {
	app := map[string]any{
		"@type":               "SoftwareApplication",
		"name":                "Mediasorter",
		"url":                 base + pathOf(lang),
		"description":         desc,
		"applicationCategory": "MultimediaApplication",
		"operatingSystem":     "Windows 10, Windows 11, macOS 11+ (Apple Silicon), Linux",
		"offers":              map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
		"license":             "https://polyformproject.org/licenses/noncommercial/1.0.0/",
		"downloadUrl":         "https://github.com/" + repo + "/releases/latest",
		"image":               base + "/static/og-" + lang + ".png",
		"inLanguage":          lang,
		"author":              map[string]any{"@type": "Person", "name": "ishpagin", "url": "https://github.com/ishpagin"},
	}
	if r.Tag != "" {
		app["softwareVersion"] = strings.TrimPrefix(r.Tag, "v")
		app["datePublished"] = r.Date.Format("2006-01-02")
	}
	graph := []any{app}
	if len(faq) > 0 {
		qs := make([]any, len(faq))
		for i, q := range faq {
			qs[i] = map[string]any{"@type": "Question", "name": q.Q,
				"acceptedAnswer": map[string]any{"@type": "Answer", "text": q.A}}
		}
		graph = append(graph, map[string]any{"@type": "FAQPage", "inLanguage": lang, "mainEntity": qs})
	}
	return map[string]any{"@context": "https://schema.org", "@graph": graph}
}

// robots: everyone in, AI crawlers named so it is plain they are welcome
const robots = `User-agent: *
Allow: /

User-agent: GPTBot
User-agent: OAI-SearchBot
User-agent: ChatGPT-User
User-agent: ClaudeBot
User-agent: Claude-User
User-agent: Claude-SearchBot
User-agent: PerplexityBot
User-agent: Google-Extended
User-agent: CCBot
Allow: /

Sitemap: ` + base + `/sitemap.xml
`

func sitemap(lastmod string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
`)
	for _, l := range langs {
		fmt.Fprintf(&b, "  <url>\n    <loc>%s%s</loc>\n    <lastmod>%s</lastmod>\n", base, pathOf(l), lastmod)
		for _, a := range langs {
			fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"%s\" href=\"%s%s\"/>\n", a, base, pathOf(a))
		}
		fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=\"%s/\"/>\n  </url>\n", base)
	}
	b.WriteString("</urlset>\n")
	return b.String()
}

// gzipped: text answers compressed for clients that take it (pages, css, js, svg, txt, md, xml)
func gzipped(h http.Handler) http.Handler {
	pool := sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed); return w }}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Method == http.MethodHead {
			h.ServeHTTP(w, r)
			return
		}
		gz := &gzWriter{ResponseWriter: w, pool: &pool}
		defer gz.close()
		h.ServeHTTP(gz, r)
	})
}

type gzWriter struct {
	http.ResponseWriter
	pool *sync.Pool
	gz   *gzip.Writer
	done bool // decided: compress or pass through
}

var compressible = regexp.MustCompile(`^(text/|application/(javascript|json|xml|ld\+json)|image/svg\+xml)`)

func (g *gzWriter) WriteHeader(code int) {
	if !g.done {
		g.done = true
		h := g.Header()
		if compressible.MatchString(h.Get("Content-Type")) && h.Get("Content-Encoding") == "" && code != http.StatusNoContent && code != http.StatusNotModified {
			h.Del("Content-Length")
			h.Set("Content-Encoding", "gzip")
			g.gz = g.pool.Get().(*gzip.Writer)
			g.gz.Reset(g.ResponseWriter)
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzWriter) Write(p []byte) (int, error) {
	if !g.done {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(p))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.gz != nil {
		return g.gz.Write(p)
	}
	return g.ResponseWriter.Write(p)
}

func (g *gzWriter) close() {
	if g.gz != nil {
		g.gz.Close()
		g.pool.Put(g.gz)
	}
}
