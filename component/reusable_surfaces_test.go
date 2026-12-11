package component

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
)

func checkSurface(t *testing.T, c templ.Component, want, absent []string) {
	t.Helper()
	rendered := testutil.RenderToString(t, c)
	for _, snippet := range want {
		if !strings.Contains(rendered, snippet) {
			t.Errorf("missing %q in %s", snippet, rendered)
		}
	}
	for _, snippet := range absent {
		if strings.Contains(rendered, snippet) {
			t.Errorf("unexpected %q in %s", snippet, rendered)
		}
	}
}

func withSurfaceChildren(c, child templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, child), w)
	})
}

func TestDialogNativeCloseAndAccessibleNaming(t *testing.T) {
	props := DialogProps{
		ID: "editor", Title: "Edit details", HeadingLevel: "h3", TitleID: "editor-title",
		DescriptionID: "editor-hint", CloseIcon: templ.Raw("<svg></svg>"),
	}
	child := templ.Raw(`<p id="editor-hint">Make changes</p>`)
	checkSurface(t, withSurfaceChildren(DialogComponent(props), child), []string{
		`id="editor"`, `aria-labelledby="editor-title"`, `aria-describedby="editor-hint"`,
		`aria-modal="true"`, `<h3 id="editor-title">Edit details</h3>`,
		`<form method="dialog"><button class="dialog-close" type="submit" aria-label="Close">`,
		`<span aria-hidden="true"><svg></svg></span>`, `<p id="editor-hint">Make changes</p>`,
	}, nil)

	props.FormlessClose = true
	props.NonModalFallback = true
	checkSurface(t, DialogComponent(props), []string{`aria-modal="false"`, `type="button"`}, []string{"<form", `aria-modal="true"`, " else "})
	checkSurface(t, DialogComponent(DialogProps{Title: "Native close", NativeClose: true}), []string{`<form method="dialog">`}, nil)
	checkSurface(t, Dialog("Legacy"), []string{`type="button"`}, []string{"<form", "aria-modal"})
}

func TestButtonLinkAndIconSlots(t *testing.T) {
	start := templ.Raw(`<svg data-icon="start"></svg>`)
	end := templ.Raw(`<svg data-icon="end"></svg>`)
	child := templ.Raw("Read")
	props := ButtonProps{Href: "/item?q=a&ready=yes", Variant: "accent", Size: "small", Icon: start, IconEnd: end, Attrs: templ.Attributes{"data-nav": "true"}}
	checkSurface(t, withSurfaceChildren(ButtonComponent(props), child), []string{
		`<a href="/item?q=a&amp;ready=yes" class="button button--accent button--small" data-nav="true">`,
		`aria-hidden="true"><svg data-icon="start"`, "Read", `aria-hidden="true"><svg data-icon="end"`,
	}, []string{"<button", `type="button"`})

	props.Disabled = true
	checkSurface(t, withSurfaceChildren(ButtonComponent(props), child), []string{`role="link"`, `aria-disabled="true"`, "button--disabled"}, []string{"href="})
	props.Href, props.Disabled, props.Busy, props.Size, props.Type = "", false, true, "large", "submit"
	checkSurface(t, withSurfaceChildren(ButtonComponent(props), child), []string{
		`<button type="submit"`, "button--large", `aria-busy="true"`, "loader--ratchet", `data-icon="end"`,
	}, []string{`data-icon="start"`})
}

func TestEmptyStateOptionalHeadingLevel(t *testing.T) {
	for _, tc := range []struct {
		level int
		tag   string
	}{{0, "p"}, {2, "h2"}, {3, "h3"}, {4, "h4"}, {5, "p"}} {
		checkSurface(t, EmptyStateComponent(EmptyStateProps{
			Message: "Nothing yet", Detail: "More details", HeadingLevel: tc.level,
		}), []string{"<" + tc.tag + ">Nothing yet</" + tc.tag + ">", `<p class="detail">More details</p>`}, nil)
	}
}

func TestPaginationCursorLinksShareAndOverrideAttributes(t *testing.T) {
	shared := templ.Attributes{"data-on:click": "@get(el.href)", "data-scope": "shared"}
	props := PaginationProps{
		PreviousURL: "/items?before=a&filter=b", NextURL: "/items?after=z#results",
		Status: "Items 21–40", Label: "Filtered results", TotalPages: 99, StaticLinkAttrs: shared,
		LinkAttrs: func(page int, href string) templ.Attributes {
			if page != 0 {
				t.Errorf("cursor callback got page %d", page)
			}
			if strings.Contains(href, "after=") {
				return templ.Attributes{"data-scope": "next"}
			}
			return nil
		},
	}
	checkSurface(t, Pagination(props), []string{
		`aria-label="Filtered results"`, `href="/items?before=a&amp;filter=b" rel="prev"`,
		`href="/items?after=z#results" rel="next"`, `<li>Items 21–40</li>`, `data-scope="shared"`, `data-scope="next"`,
		`data-on:click="@get(el.href)"`,
	}, []string{"page=", "aria-current"})
	if shared["data-scope"] != "shared" {
		t.Fatal("link rendering mutated caller attributes")
	}
	props.PreviousURL = ""
	checkSurface(t, Pagination(props), []string{`rel="next"`}, []string{`rel="prev"`})
	props.NextURL = ""
	checkSurface(t, Pagination(props), []string{"Items 21–40"}, []string{"href="})
}

func TestTableCaptionAndScrollableModifiers(t *testing.T) {
	children := templ.Raw("<tbody><tr><td>One</td></tr></tbody>")
	props := TableProps{Caption: "Circle roster", CaptionHidden: true, Hover: true, Fixed: true, ScrollWrapper: true, Variant: "lined", Attrs: templ.Attributes{"id": "roster"}}
	checkSurface(t, withSurfaceChildren(Table(props), children), []string{
		`<div class="overflow-auto" tabindex="0" role="region" aria-label="Circle roster">`,
		`class="table table--lined table--hover table--fixed"`, `data-horizontal-scroll id="roster"`,
		`<caption class="visually-hidden">Circle roster</caption>`, "<tbody>",
	}, nil)
	props.CaptionHidden, props.ScrollWrapper = false, false
	checkSurface(t, Table(props), []string{"<caption>Circle roster</caption>"}, []string{"overflow-auto", "data-horizontal-scroll", "visually-hidden"})
}

func TestAvatarResponsiveAndDecorative(t *testing.T) {
	props := AvatarProps{Name: "Ada Mercer", Src: "/ada.png", Srcset: "/ada.png 1x, /ada@2x.png 2x", Sizes: "2rem",
		Width: 32, Height: 32, Loading: "lazy", Decorative: true, ShowName: true}
	checkSurface(t, AvatarComponent(props), []string{
		`src="/ada.png" alt=""`, `srcset="/ada.png 1x, /ada@2x.png 2x"`,
		`sizes="2rem"`, `width="32"`, `height="32"`, `loading="lazy"`, "<span>Ada Mercer</span>",
	}, nil)
	props.Src, props.ShowName = "", false
	checkSurface(t, AvatarComponent(props), []string{`class="avatar" aria-hidden="true"`, "AM"}, []string{`role="img"`, "aria-label"})
}

func TestToastSilentOnlyDropsStandaloneRole(t *testing.T) {
	checkSurface(t, ToastComponent(ToastProps{Message: "Saved", Silent: true, MessageAttrs: templ.Attributes{
		"id": "feedback", "data-text": "$message",
	}}), []string{`data-toast-message data-text="$message" id="feedback">Saved</p>`}, []string{"role="})
	checkSurface(t, ToastComponent(ToastProps{Message: "Saved"}), []string{`role="status"`}, nil)
}

func TestStatusIndicatorChildrenAndEmptyState(t *testing.T) {
	checkSurface(t, StatusIndicator("", "warning"), []string{`aria-hidden="true"`}, nil)
	checkSurface(t, withSurfaceChildren(StatusIndicatorComponent(StatusIndicatorProps{Variant: "success"}), templ.Raw("<strong>Ready</strong>")),
		[]string{"<strong>Ready</strong>"}, []string{`aria-hidden="true"`})
	checkSurface(t, withSurfaceChildren(StatusIndicatorComponent(StatusIndicatorProps{Label: "Ready"}), templ.Raw("Other")),
		[]string{"Ready"}, []string{"Other"})
	want := errors.New("child render failed")
	failing := templ.ComponentFunc(func(context.Context, io.Writer) error { return want })
	if got := withSurfaceChildren(StatusIndicatorComponent(StatusIndicatorProps{}), failing).Render(context.Background(), io.Discard); !errors.Is(got, want) {
		t.Fatalf("got error %v, want %v", got, want)
	}
}

func TestSortableCustomButtonsAndExternalForm(t *testing.T) {
	icon := templ.Raw(`<svg data-move-icon></svg>`)
	checkSurface(t, SortableHandleComponent(SortableHandleProps{Label: "Ada", Icon: icon}),
		[]string{`aria-label="Move Ada"`, `<span aria-hidden="true"><svg data-move-icon>`}, []string{"⠿"})
	props := SortableMoveProps{Label: "Ada", Direction: "down", FormID: "reorder", Name: "direction", Value: "later", Icon: icon}
	checkSurface(t, SortableMoveComponent(props), []string{`type="submit" form="reorder" name="direction" value="later"`,
		`data-sortable-move="down"`, `aria-label="Move Ada down"`, "data-move-icon"}, []string{"<form", "↓"})
	props.Action = "/reorder"
	checkSurface(t, SortableMoveComponent(props), []string{`<form method="post" action="/reorder">`, `name="direction" value="later"`}, []string{`form="reorder"`})
}

func TestAlertSchemesAttrsAndChildren(t *testing.T) {
	c := AlertComponent(AlertProps{Variant: "error", Title: "Could not save", Message: "<retry>", Compact: true, Rounded: true,
		Role: "alert", Live: "assertive", ID: "failure", Class: "custom", Attrs: templ.Attributes{"data-retry": "true"}})
	checkSurface(t, withSurfaceChildren(c, templ.Raw("<a>Retry</a>")), []string{
		"box box-tight scheme-danger rounded custom", `id="failure" role="alert" aria-live="assertive" data-retry="true"`,
		"<strong>Could not save</strong>", "&lt;retry&gt;", "<a>Retry</a>",
	}, []string{"<retry>"})
	checkSurface(t, Alert("info", "Saved"), []string{"box scheme-subtle", "Saved"}, []string{"role=", "aria-live="})
}

func TestDisclosureKeepsHiddenSummaryAccessible(t *testing.T) {
	c := DisclosureComponent(DisclosureProps{ID: "details", Summary: "More details", SummaryHidden: true,
		Open: true, SummaryClass: "trigger", Class: "panel", SummaryAttrs: templ.Attributes{"title": "Details"},
		Attrs: templ.Attributes{"data-details": "yes"}})
	checkSurface(t, withSurfaceChildren(c, templ.Raw("<p>Content</p>")), []string{
		`<details id="details" class="panel" open data-details="yes">`,
		`<summary class="trigger" title="Details"><span class="visually-hidden">More details</span></summary>`, "<p>Content</p>",
	}, []string{"aria-hidden"})
	checkSurface(t, Disclosure("History"), []string{"<details><summary>History</summary>"}, []string{"open", "visually-hidden"})
}

func TestKeyValueListLayoutsAndRichValues(t *testing.T) {
	props := KeyValueListProps{Layout: "detail-grid", Class: "metadata", Attrs: templ.Attributes{"id": "facts"},
		Items: []KeyValueItem{{Term: "Name", Value: "<Ada>"}, {Term: "Notes", Value: "Unused", Content: templ.Raw("<em>Rich</em>"), FullWidth: true}}}
	checkSurface(t, KeyValueListComponent(props), []string{
		`<dl class="grid grid-narrow metadata" id="facts">`, "<dt>Name</dt>", "<dd>&lt;Ada&gt;</dd>",
		`class="grid-column-span-full"`, "<dt>Notes</dt>", "<dd><em>Rich</em></dd>",
	}, []string{"Unused"})
	props.Layout = "grid"
	checkSurface(t, KeyValueListComponent(props), []string{`class="grid metadata"`}, []string{"grid-narrow"})
	checkSurface(t, KeyValueList(props.Items), []string{"<dl>"}, []string{"grid-column-span-full"})
}

func TestSectionPanelOptionalHeadingAndDescription(t *testing.T) {
	c := SectionPanelComponent(SectionPanelProps{ID: "circles", HeadingID: "circles-heading", Heading: "Circles",
		HeadingLevel: "h4", HeadingClass: "text-lg", Description: "Circle settings", Scheme: "subtle",
		Class: "options", Attrs: templ.Attributes{"data-panel": "circles"}})
	checkSurface(t, withSurfaceChildren(c, templ.Raw("<p>Body</p>")), []string{
		`<section class="box scheme-subtle options" id="circles" aria-labelledby="circles-heading" data-panel="circles">`,
		`<h4 class="text-lg" id="circles-heading">Circles</h4>`, "<p>Circle settings</p>", "<p>Body</p>",
	}, nil)
	checkSurface(t, SectionPanel("Heading"), []string{"<h2>Heading</h2>"}, []string{"aria-labelledby"})
}

func TestConfirmationDialogSeparatesCancelAndPost(t *testing.T) {
	props := ConfirmationDialogProps{ID: "delete-circle", Title: "Delete circle?", Description: "Members will lose access.",
		CancelLabel: "Keep circle", ConfirmLabel: "Delete circle", Action: "/circles/delete", Class: "confirm-panel",
		Attrs: templ.Attributes{"data-dialog": "delete"}, FormAttrs: templ.Attributes{"data-on:submit": "@post(el.action)"},
		FormContent: templ.Raw(`<input type="hidden" name="token" value="abc">`)}
	checkSurface(t, withSurfaceChildren(ConfirmationDialogComponent(props), templ.Raw("<p>Extra information</p>")), []string{
		"confirm-panel", `data-dialog="delete"`, `aria-labelledby="delete-circle-title"`,
		`aria-describedby="delete-circle-description"`, `id="delete-circle-description">Members will lose access.`,
		"<p>Extra information</p>", `<form method="dialog"><button type="submit" class="button button--subtle" autofocus>Keep circle</button></form>`,
		`<form method="post" action="/circles/delete" data-on:submit="@post(el.action)">`, `name="token" value="abc"`, "Delete circle</button>",
	}, nil)
	props.TitleID, props.DescriptionID, props.Action = "custom-title", "custom-description", ""
	checkSurface(t, ConfirmationDialogComponent(props), []string{`aria-labelledby="custom-title" aria-describedby="custom-description"`},
		[]string{`method="post"`, `name="token"`})
	checkSurface(t, ConfirmationDialog("delete", "Delete?", "", "/delete"), []string{"Cancel</button>", "Confirm</button>"}, []string{"aria-describedby"})
}
