package component

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestTooltipRendersTextDescription(t *testing.T) {
	var html strings.Builder
	err := TooltipComponent(TooltipProps{
		ID: "help", Text: "<details>", Activate: true,
		Class: "custom", Attrs: templ.Attributes{"data-example": "help"},
	}).Render(context.Background(), &html)
	if err != nil {
		t.Fatal(err)
	}
	want := `<span id="help" class="tooltip tooltip-surface custom" role="tooltip" popover="auto" data-example="help">&lt;details&gt;</span>`
	if got := html.String(); got != want {
		t.Fatalf("tooltip = %q, want %q", got, want)
	}
}

func TestTooltipTriggerAttributes(t *testing.T) {
	attrs := TooltipTargetAttrs("help", true, true)
	for _, key := range []string{"data-tooltip-target", "aria-describedby", "popovertarget"} {
		if attrs[key] != "help" {
			t.Errorf("%s = %v", key, attrs[key])
		}
	}
	attrs = TooltipTargetAttrs("label", false, false)
	if len(attrs) != 1 || attrs["data-tooltip-target"] != "label" {
		t.Errorf("label target attrs = %v", attrs)
	}
	attrs = TooltipLabelAttrs("Search")
	if len(attrs) != 1 || attrs["data-tooltip-text"] != "Search" {
		t.Errorf("label attrs = %v", attrs)
	}
}
