package form

import (
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
)

func TestSearchRenders(t *testing.T) {
	html := testutil.RenderToString(t, SearchSimple("q", "", ""))
	for _, want := range []string{`for="q">Search</label>`, `type="search"`, `placeholder="Search..."`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
}

func TestSearchRepeatedQuery(t *testing.T) {
	for _, id := range []string{"past-meetings", "decisions"} {
		html := testutil.RenderToString(t, SearchControl(SearchProps{
			ID: id, Name: "q", Label: "Buscar <actas>", LabelHidden: true,
			Hint: "Por fecha", Error: "Fecha inválida", InputClass: "input--small",
			Attrs: templ.Attributes{"data-preserve-attr": "value", "aria-controls": "results"},
		}))
		if strings.Contains(html, "<div") {
			t.Fatal("unexpected wrapper in filter bar")
		}
		assertDescribedByResolves(t, html, 2)
		for _, want := range []string{`for="` + id + `"`, `id="` + id + `"`, `name="q"`, "visually-hidden",
			"Buscar &lt;actas&gt;", `class="input--small error"`, `data-preserve-attr="value"`, `aria-controls="results"`} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %s in %s", want, html)
			}
		}
	}
}

func TestSearchWithError(t *testing.T) {
	html := testutil.RenderToString(t, Search(SearchProps{
		Name:  "q",
		Error: "Search failed",
	}))
	if !strings.Contains(html, `class="error"`) {
		t.Error("expected error class")
	}
	if !strings.Contains(html, `aria-invalid="true"`) {
		t.Error("expected aria-invalid")
	}
	if !strings.Contains(html, `id="q-error"`) {
		t.Error("expected error message id")
	}
	if !strings.Contains(html, "Search failed") {
		t.Error("expected error message text")
	}
}

func TestSearchSanitizesControlID(t *testing.T) {
	html := testutil.RenderToString(t, Search(SearchProps{Name: "q term", Error: "Bad"}))
	assertLabelPointsAtControl(t, html, "q term")
	if !strings.Contains(html, `id="`+ControlID("q term")+`"`) {
		t.Fatal("summary links must target the rendered ID")
	}
	assertDescribedByResolves(t, html, 1)
}
