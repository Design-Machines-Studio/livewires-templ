package component

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestTooltipRendersNamedInfoIconAndText(t *testing.T) {
	var html strings.Builder
	err := TooltipComponent(TooltipProps{
		ID: "help", Label: "Allowed files", Text: "<details>",
		Class: "custom", Attrs: templ.Attributes{"data-example": "help"},
	}).Render(context.Background(), &html)
	if err != nil {
		t.Fatal(err)
	}
	got := html.String()
	for _, want := range []string{
		`<button type="button" class="tooltip-trigger" aria-label="Allowed files" aria-describedby="help" data-tooltip-target="help" popovertarget="help"><svg`,
		`<circle cx="12" cy="12" r="9"`,
		`<span id="help" class="tooltip tooltip-surface custom" role="tooltip" popover="auto" data-example="help">&lt;details&gt;</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("tooltip missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, ">Allowed files<") {
		t.Error("the trigger must remain icon only")
	}
}
