// Local, read-only Fixture example. No membership or settings are persisted.
package main

import (
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type list struct {
	Query, Member, Base string
	Page, Total, Count  int
	Rows                []string
}

func meetings(values url.Values) list {
	page, _ := strconv.Atoi(values.Get("page"))
	v := list{Query: values.Get("q"), Member: values.Get("member")}
	if v.Member != "ada" && v.Member != "lee" {
		v.Member = ""
	}
	v.Base = "/?" + url.Values{"q": {v.Query}, "member": {v.Member}}.Encode()
	for _, row := range []struct{ title, member string }{
		{"Budget review", "ada"}, {"Budget planning", "lee"}, {"Budget follow-up", "ada"},
		{"Accessibility review", "lee"}, {"Budget approval", "ada"}, {"New members", "lee"},
	} {
		if (v.Member == "" || v.Member == row.member) && strings.Contains(strings.ToLower(row.title), strings.ToLower(v.Query)) {
			v.Rows = append(v.Rows, row.title)
		}
	}
	const size = 2
	v.Count = len(v.Rows)
	v.Total = (v.Count + size - 1) / size
	v.Page = max(1, min(page, v.Total))
	start := (v.Page - 1) * size
	v.Rows = v.Rows[start:min(start+size, v.Count)]
	return v
}

func main() {
	http.HandleFunc("GET /main.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/assets/main.css")
	})
	http.HandleFunc("GET /datastar.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/assets/datastar.js")
	})
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		v := meetings(r.URL.Query())
		w.Header().Set("Vary", "Datastar-Request")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		view := page(v, "", "", false)
		if r.Header.Get("Datastar-Request") == "true" {
			view = results(v)
		}
		if err := view.Render(r.Context(), w); err != nil {
			log.Print(err)
		}
	})
	http.HandleFunc("POST /check", func(w http.ResponseWriter, r *http.Request) {
		raw := r.PostFormValue("quorum")
		n, err := strconv.Atoi(raw)
		message := ""
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil || n < 1 || n > 12 {
			message = "Enter a quorum from 1 to 12."
			w.WriteHeader(http.StatusUnprocessableEntity)
		}
		if err := page(meetings(nil), raw, message, true).Render(r.Context(), w); err != nil {
			log.Print(err)
		}
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
