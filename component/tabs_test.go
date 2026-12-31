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
		Items: []TabProps{{Label: "Agenda", Href: "/agenda", Icon: templ.Raw(`<svg class="icon"></svg>`), Active: true}},
		End:   templ.Raw(`<button type="button">Settings</button>`),
	}))
	icon, label, end := strings.Index(html, `<svg class="icon">`), strings.Index(html, "Agenda</a>"), strings.Index(html, `<span class="end"><button`)
	if icon < 0 || label < icon || end < label {
		t.Fatalf("expected the icon, its label and then the end control: %s", html)
	}
	if plain := testutil.RenderToString(t, Tabs(TabsProps{Items: []TabProps{{Label: "Agenda", Href: "/agenda"}}})); strings.Contains(plain, `class="end"`) || !strings.Contains(plain, `<a class="tab" href="/agenda">Agenda</a>`) {
		t.Fatalf("tabs without an icon or end control changed: %s", plain)
	}
}
