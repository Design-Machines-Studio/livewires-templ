package form

import (
	"slices"
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
)

func TestFieldTextareaAndSelectWithEnhancedFeedback(t *testing.T) {
	hint := templ.Raw("<strong>Keep this private</strong>")
	for _, tc := range []struct {
		name, control string
		c             templ.Component
	}{
		{"field", "input", Field(FieldProps{ID: "profile-new", Name: "profile[name]", Label: "Name", LabelHidden: true,
			Hint: "Replaced hint", HintContent: hint, Error: "Server error", ErrorSignal: "profileError"})},
		{"textarea", "textarea", Textarea(TextareaProps{ID: "profile-new", Name: "profile[name]", Label: "Name", LabelHidden: true,
			Hint: "Replaced hint", HintContent: hint, Error: "Server error", ErrorSignal: "$profileError"})},
		{"select", "select", Select(SelectProps{ID: "profile-new", Name: "profile[name]", Label: "Name", LabelHidden: true,
			Hint: "Replaced hint", HintContent: hint, Error: "Server error", ErrorSignal: "profileError"})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rendered := testutil.RenderToString(t, tc.c)
			for _, want := range []string{
				`<label for="profile-new" class="error visually-hidden">`,
				`id="profile-new" name="profile[name]"`, `aria-invalid="true"`,
				`data-attr:aria-invalid="$profileError ? &#39;true&#39; : null"`, `data-class:error="!!$profileError"`,
				`id="profile-new-hint" class="hint"><strong>Keep this private</strong>`,
				`id="profile-new-error" class="error" role="alert"`, "Server error</p>",
			} {
				if !strings.Contains(rendered, want) {
					t.Errorf("missing %q in %s", want, rendered)
				}
			}
			refs := assertDescribedByResolves(t, rendered, 2)
			if !slices.Equal(refs, []string{"profile-new-hint", "profile-new-error"}) {
				t.Errorf("unexpected description refs %v", refs)
			}
			if strings.Contains(rendered, "Replaced hint") || !strings.Contains(rendered, "<"+tc.control+" ") {
				t.Errorf("unexpected control or rich hint markup in %s", rendered)
			}
		})
	}
}

func TestFieldSignalWithoutServerError(t *testing.T) {
	rendered := testutil.RenderToString(t, Field(FieldProps{Label: "Email", Name: "email", ErrorSignal: "emailError"}))
	assertDescribedByResolves(t, rendered, 1)
	if !strings.Contains(rendered, `role="alert" hidden data-attr:hidden="!$emailError"`) || strings.Contains(rendered, ` aria-invalid="`) {
		t.Errorf("expected a hidden error placeholder and initially valid input, got %s", rendered)
	}
}

func TestSelectInlineAndOptionGroups(t *testing.T) {
	rendered := testutil.RenderToString(t, Select(SelectProps{
		Name: "visibility", Label: "Visibility", Inline: true, Placeholder: "Choose",
		Options: []SelectOption{{Value: "public", Label: "Public"}},
		OptionGroups: []SelectOptionGroup{{Label: "Restricted & private", Options: []SelectOption{{Value: "team", Label: "Team", Selected: true}}},
			{Label: "Unavailable", Disabled: true, Options: []SelectOption{{Value: "guest", Label: "Guest"}}}},
	}))
	for _, want := range []string{
		`class="field flex flex-wrap items-center gap-025"`,
		`<label for="visibility">Visibility</label>`,
		`<option value="">Choose</option>`,
		`<option value="public">Public</option>`,
		`<optgroup label="Restricted &amp; private"><option value="team" selected>Team</option></optgroup>`,
		`<optgroup label="Unavailable" disabled><option value="guest">Guest</option></optgroup>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("missing %q in %s", want, rendered)
		}
	}
}

func TestRadioAndOptionPropagateEnhancedFeedback(t *testing.T) {
	attrs := templ.Attributes{"data-bind": "plan"}
	hint := templ.Raw("<strong>Billed annually</strong>")
	cases := []templ.Component{
		Radio(RadioProps{ID: "annual-plan", Name: "plan", Value: "annual", Label: "Annual", HintContent: hint,
			ErrorSignal: "planError", LabelHidden: true, InputAttrs: attrs, Checked: true}),
		RadioGroup(RadioGroupProps{Name: "plan", Selected: "annual", Options: []RadioOption{{
			ID: "annual-plan", Value: "annual", Label: "Annual", HintContent: hint, ErrorSignal: "planError",
			LabelHidden: true, InputAttrs: attrs,
		}}}),
	}
	for _, c := range cases {
		rendered := testutil.RenderToString(t, c)
		refs := assertDescribedByResolves(t, rendered, 2)
		if !slices.Equal(refs, []string{"annual-plan-hint", "annual-plan-error"}) {
			t.Errorf("unexpected refs %v", refs)
		}
		for _, want := range []string{
			`name="plan" value="annual" id="annual-plan"`, `checked data-bind="plan"`,
			`id="annual-plan-label" class="visually-hidden">Annual</span>`,
			`id="annual-plan-hint" class="hint"><strong>Billed annually</strong>`,
			`id="annual-plan-error" class="error" role="alert" hidden`,
			`data-attr:aria-invalid="$planError ?`,
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("missing %q in %s", want, rendered)
			}
		}
	}
}

func TestFileUploadEnhancedAccessibleFeedback(t *testing.T) {
	props := FileUploadProps{ID: "resume-upload", Name: "document", ButtonText: "Choose résumé", LabelHidden: true,
		HintContent: templ.Raw("<strong>PDF only</strong>"), Error: "Unsupported file type", ErrorSignal: "uploadError"}
	rendered := testutil.RenderToString(t, FileUpload(props))
	refs := assertDescribedByResolves(t, rendered, 2)
	if !slices.Equal(refs, []string{"resume-upload-hint", "resume-upload-error"}) {
		t.Errorf("unexpected refs %v", refs)
	}
	for _, want := range []string{
		`name="document" id="resume-upload" aria-labelledby="resume-upload-label"`,
		`class="file-upload-button visually-hidden" id="resume-upload-label">Choose résumé</span>`,
		`id="resume-upload-hint" class="hint"><strong>PDF only</strong>`,
		`id="resume-upload-error" class="error" role="alert"`, "Unsupported file type</p>",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("missing %q in %s", want, rendered)
		}
	}
	props.ID = ""
	if rendered := testutil.RenderToString(t, FileUpload(props)); !strings.Contains(rendered, `id="document" aria-labelledby="document-label"`) {
		t.Errorf("expected enhanced upload to derive its control ID from the name, got %s", rendered)
	}
}
