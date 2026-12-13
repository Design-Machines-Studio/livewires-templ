package component

import (
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
)

func TestErrorSummary(t *testing.T) {
	if got := testutil.RenderToString(t, ErrorSummary("errors", []FieldError{{ID: "name"}})); got != "" {
		t.Fatalf("empty summary: %s", got)
	}
	html := testutil.RenderToString(t, ErrorSummaryComponent(ErrorSummaryProps{
		ID: "errors", Title: "Revisar", HeadingLevel: "h3", Attrs: templ.Attributes{"autofocus": true},
		Errors: []FieldError{{}, {Message: "Try again"}, {ID: "meeting-q", Message: "Use <dates>"}, {}},
	}))
	for _, want := range []string{`id="errors"`, `tabindex="-1"`, "autofocus", `aria-labelledby="errors-title"`,
		`<h3 id="errors-title">Revisar</h3>`, "<li>Try again</li>", `href="#meeting-q">Use &lt;dates&gt;</a>`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	if strings.Count(html, "<li>") != 2 || strings.Contains(html, `role="alert"`) {
		t.Fatalf("unexpected summary: %s", html)
	}
}
