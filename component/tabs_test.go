package component

import (
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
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
