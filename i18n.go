package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
)

// i18n/: the page in each language (page.<lang>.html), what both share (shared.html) and the English
// strings for what Go and the drawings carry in Russian (strings.en.json).
//
//go:embed i18n
var i18nFS embed.FS

const base = "https://mediasorter.shpagin.dev"

// langs: English is the default at /, Russian lives under /ru/
var langs = []string{"en", "ru"}

func pathOf(lang string) string {
	if lang == "en" {
		return "/"
	}
	return "/" + lang + "/"
}

// English: the English text for what is written in Russian in this file and in art/comics.json
type English struct {
	Files     map[string]FileText `json:"files"`
	HelpLabel map[string]string   `json:"helpLabel"`
	Comics    struct {
		Captions map[string]string `json:"captions"`
		SVG      map[string]string `json:"svg"`
	} `json:"comics"`
}

type FileText struct {
	Label string `json:"label"`
	Note  string `json:"note"`
	Sys   string `json:"sys"`
	Mem   string `json:"mem"`
	How   string `json:"how"`
	Why   string `json:"why"`
	Help  string `json:"help"`
	Reqs  []Req  `json:"reqs"`
}

var en = func() English {
	var e English
	b, err := i18nFS.ReadFile("i18n/strings.en.json")
	if err == nil {
		err = json.Unmarshal(b, &e)
	}
	if err != nil {
		log.Fatalf("i18n/strings.en.json: %v", err)
	}
	return e
}()

// filesIn: the downloads with their texts in lang
func filesIn(lang string) []File {
	out := files()
	if lang != "en" {
		return out
	}
	for i, f := range out {
		t, ok := en.Files[f.OS]
		if !ok {
			continue
		}
		out[i].Label, out[i].Note, out[i].Sys, out[i].Mem, out[i].How, out[i].Why, out[i].Reqs =
			t.Label, t.Note, t.Sys, t.Mem, t.How, t.Why, t.Reqs
		if t.Help != "" {
			out[i].Help = t.Help
		}
	}
	return out
}

// comicsIn: the captions and the words drawn in the speech bubbles, in lang
func comicsIn(lang string, c Comics) Comics {
	if lang != "en" {
		return c
	}
	conv := func(in []Frame) []Frame {
		out := make([]Frame, len(in))
		for i, f := range in {
			art := string(f.Art)
			for ru, t := range en.Comics.SVG { // text nodes only: ">текст<"
				art = strings.ReplaceAll(art, ">"+ru+"<", ">"+escapeXML(t)+"<")
			}
			cp := f.Cap
			if t, ok := en.Comics.Captions[cp]; ok {
				cp = t
			}
			out[i] = Frame{Cap: cp, Art: htmlOf(art)}
		}
		return out
	}
	return Comics{conv(c.LaneA), conv(c.LaneB)}
}

func escapeXML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func dateIn(lang string, t time.Time) string {
	if lang == "en" {
		return t.Format("January 2, 2006")
	}
	months := []string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября",
		"октября", "ноября", "декабря"}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}

// helpLabelIn: the link text for File.Help, naming whose page it is
func helpLabelIn(lang, os string) string {
	if lang == "en" {
		return en.HelpLabel[os]
	}
	return helpLabel(os)
}
