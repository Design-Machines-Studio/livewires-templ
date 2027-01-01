package component

import (
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
)

func TestTabsRenders(t *testing.T) {
	tabs := TabsProps{
		Label: "Meeting views",
		Items: []TabProps{
			{Label: "Overview", Href: "#overview", Active: true},
			{Label: "Details", Href: "#details"},
		},
	}
	html := testutil.RenderToString(t, Tabs(tabs))
	if !strings.Contains(html, `<nav class="list" aria-label="Meeting views">`) ||
		strings.Count(html, `aria-current="page"`) != 1 || !strings.Contains(html, `href="#details"`) {
		t.Fatalf("expected named navigation with one current link: %s", html)
	}
}

func TestTabsIconAndEndControl(t *testing.T) {
	html := testutil.RenderToString(t, Tabs(TabsProps{
		Items: []TabProps{
			{Label: "Agenda", Href: "/agenda", Icon: templ.Raw(`<svg class="icon"><title>Calendar</title></svg>`), Active: true},
			{Label: "Minutes", Href: "/minutes", Icon: templ.Raw(`<svg class="icon"><title>File</title></svg>`)},
		},
		End: templ.Raw(`<button type="button">Settings</button>`),
	}))
	active := `<a class="tab" href="/agenda" aria-current="page"><span aria-hidden="true"><svg class="icon"><title>Calendar</title></svg></span> Agenda</a>`
	inactive := `<a class="tab" href="/minutes"><span aria-hidden="true"><svg class="icon"><title>File</title></svg></span> Minutes</a>`
	if !strings.Contains(html, active+" "+inactive+` <span class="end"><button`) {
		t.Fatalf("expected decorative icons before both labels and then the end control: %s", html)
	}
	if plain := testutil.RenderToString(t, Tabs(TabsProps{Items: []TabProps{{Label: "Agenda", Href: "/agenda"}}})); strings.Contains(plain, `class="end"`) || !strings.Contains(plain, `<a class="tab" href="/agenda">Agenda</a>`) {
		t.Fatalf("tabs without an icon or end control changed: %s", plain)
	}
}
