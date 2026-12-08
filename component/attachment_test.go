package component

import (
	"math"
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
	"golang.org/x/net/html"
)

func renderCard(t *testing.T, props AttachmentCardProps) (string, []*html.Node) {
	t.Helper()
	out := testutil.RenderToString(t, AttachmentCardComponent(props))
	return out, testutil.ParseFragment(t, out)
}

func attachmentAttr(n *html.Node, key string) string { v, _ := testutil.AttrVal(n, key); return v }

func attachmentHasAttr(n *html.Node, key string) bool { _, ok := testutil.AttrVal(n, key); return ok }

func TestAttachmentCardStates(t *testing.T) {
	tests := []struct {
		state, wantData string
		busy, loader    bool
	}{
		{"", "", false, false},
		{"unknown", "", false, false},
		{"queued", "queued", true, true},
		{"uploading", "uploading", true, true},
		{"ready", "ready", false, false},
		{"failed", "failed", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.state, func(t *testing.T) {
			out, nodes := renderCard(t, AttachmentCardProps{Name: "a.pdf", Href: "/f/1", State: tc.state, Icon: "file-pdf"})
			li := testutil.FindElement(nodes, "li")
			if got, ok := testutil.AttrVal(li, "data-attachment-state"); ok != (tc.wantData != "") || got != tc.wantData {
				t.Fatalf("data-attachment-state = %q (%v), want %q", got, ok, tc.wantData)
			}
			if busy := attachmentAttr(li, "aria-busy"); (busy == "true") != tc.busy || (!tc.busy && attachmentHasAttr(li, "aria-busy")) {
				t.Fatalf("aria-busy = %q, want busy=%v", busy, tc.busy)
			}
			if strings.Contains(out, "loader--torque") != tc.loader {
				t.Fatalf("loader presence mismatch: %s", out)
			}
			if !tc.loader && !strings.Contains(out, `href="/icons/phosphor-bold.svg#file-pdf"`) {
				t.Fatalf("sprite icon missing: %s", out)
			}
			icon := testutil.FindElementByClass(nodes, "attachment-card-icon")
			if attachmentAttr(icon, "aria-hidden") != "true" {
				t.Fatal("icon wrapper must be hidden")
			}
			posted := tc.wantData == ""
			if (testutil.FindElement(nodes, "a") != nil) != posted {
				t.Fatalf("link only for posted: %s", out)
			}
		})
	}
}

func TestAttachmentCardNameLinkAndSpan(t *testing.T) {
	_, nodes := renderCard(t, AttachmentCardProps{Name: "Budget 2027.pdf", Href: "/files/7"})
	a := testutil.FindElement(nodes, "a")
	if attachmentAttr(a, "class") != "attachment-card-name attachment-card-link" || attachmentAttr(a, "href") != "/files/7" ||
		attachmentAttr(a, "download") != "Budget 2027.pdf" || attachmentAttr(a, "title") != "Budget 2027.pdf" || testutil.NodeText(a) != "Budget 2027.pdf" {
		t.Fatalf("posted link wrong: %+v", a.Attr)
	}
	_, nodes = renderCard(t, AttachmentCardProps{Name: "Budget 2027.pdf", Href: "/files/7", State: "ready"})
	name := testutil.FindElementByClass(nodes, "attachment-card-name")
	if name.Data != "span" || attachmentAttr(name, "title") != "Budget 2027.pdf" || attachmentHasAttr(name, "href") || attachmentHasAttr(name, "download") {
		t.Fatalf("non-posted name must be a span: %+v", name)
	}
	_, nodes = renderCard(t, AttachmentCardProps{Name: "No link.pdf"})
	if testutil.FindElement(nodes, "a") != nil {
		t.Fatal("posted card without Href must not emit a link")
	}
}

func TestAttachmentCardHrefSanitized(t *testing.T) {
	_, nodes := renderCard(t, AttachmentCardProps{Name: "x", Href: "javascript:alert(1)"})
	if href := attachmentAttr(testutil.FindElement(nodes, "a"), "href"); href != "about:invalid#TemplFailedSanitizationURL" {
		t.Fatalf("unsafe href not sanitized: %q", href)
	}
}

func TestAttachmentCardMeta(t *testing.T) {
	_, nodes := renderCard(t, AttachmentCardProps{Name: "x", Meta: []string{"PDF", "1.4 MB", "Edited"}})
	meta := testutil.FindElementByClass(nodes, "attachment-card-meta")
	count := 0
	for c := meta.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "span" {
			count++
		} else if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" {
			t.Fatalf("separator text emitted: %q", c.Data)
		}
	}
	if count != 3 || testutil.NodeText(meta) != "PDF1.4 MBEdited" {
		t.Fatalf("meta spans = %d text %q", count, testutil.NodeText(meta))
	}
}

func TestAttachmentCardProgressClamp(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want string
	}{{-0.5, "--p: 0;"}, {0, "--p: 0;"}, {0.3, "--p: 0.3;"}, {1.7, "--p: 1;"}, {math.NaN(), "--p: 0;"}} {
		for _, state := range []string{"queued", "uploading"} {
			_, nodes := renderCard(t, AttachmentCardProps{Name: "x", State: state, Progress: tc.in})
			svg := testutil.FindElement(nodes, "svg")
			if attachmentAttr(svg, "style") != tc.want || attachmentAttr(svg, "data-state") != "pending" || attachmentAttr(svg, "aria-hidden") != "true" || attachmentAttr(svg, "focusable") != "false" {
				t.Fatalf("%s %v: loader attrs %+v", state, tc.in, svg.Attr)
			}
		}
	}
}

func TestAttachmentCardSprite(t *testing.T) {
	out, _ := renderCard(t, AttachmentCardProps{Name: "x", Icon: "file-csv", SpriteHref: "/static/sprite.svg", Removable: true})
	if !strings.Contains(out, `href="/static/sprite.svg#file-csv"`) || !strings.Contains(out, `href="/static/sprite.svg#trash"`) {
		t.Fatalf("sprite composition wrong: %s", out)
	}
	out, _ = renderCard(t, AttachmentCardProps{Name: "x"})
	if !strings.Contains(out, `href="/icons/phosphor-bold.svg#file"`) {
		t.Fatalf("default icon wrong: %s", out)
	}
}

func TestAttachmentCardActions(t *testing.T) {
	out, _ := renderCard(t, AttachmentCardProps{Name: "x", Retryable: true})
	if strings.Contains(out, "attachment-card-actions") {
		t.Fatalf("actions wrapper must be omitted without actions (Retry needs failed): %s", out)
	}
	out, nodes := renderCard(t, AttachmentCardProps{Name: "Board photo.tiff", State: "failed", Retryable: true, Removable: true})
	retry, remove := strings.Index(out, "Retry Board photo.tiff"), strings.Index(out, "Remove Board photo.tiff")
	if retry < 0 || remove < 0 || retry > remove {
		t.Fatalf("Retry must precede Remove: %s", out)
	}
	btn := testutil.FindElement(nodes, "button")
	if attachmentAttr(btn, "type") != "button" || attachmentAttr(btn, "class") != "button button--small button--ghost" || testutil.NodeText(btn) != "Retry" {
		t.Fatalf("retry button wrong: %+v", btn.Attr)
	}
	rm := testutil.FindElementByClass(nodes, "attachment-card-remove")
	if attachmentAttr(rm, "class") != "button button--ghost button--icon attachment-card-remove" || attachmentAttr(rm, "type") != "button" {
		t.Fatalf("remove button wrong: %+v", rm.Attr)
	}
	out, _ = renderCard(t, AttachmentCardProps{Name: "x", State: "failed", Retryable: true, RetryLabel: "Try x again", RetryText: "Again", Removable: true, RemoveLabel: "Delete x"})
	for _, want := range []string{`aria-label="Try x again"`, `>Again<`, `aria-label="Delete x"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s: %s", want, out)
		}
	}
	out, _ = renderCard(t, AttachmentCardProps{Name: "x", State: "failed", Retryable: true, RetryText: "Again"})
	if !strings.Contains(out, `aria-label="Again x"`) {
		t.Fatalf("default retry label must contain the visible text: %s", out)
	}
	out, _ = renderCard(t, AttachmentCardProps{Name: "x", Removable: true, Actions: staticHTML(`<a class="button" href="/v">View</a>`)})
	if !strings.Contains(out, `<span class="attachment-card-actions"><a class="button" href="/v">View</a></span>`) || strings.Contains(out, "attachment-card-remove") {
		t.Fatalf("Actions must replace generated buttons: %s", out)
	}
}

func TestAttachmentCardButtonAttrsTwoMap(t *testing.T) {
	out, _ := renderCard(t, AttachmentCardProps{
		Name: "x", State: "failed", Retryable: true, Removable: true,
		RemoveAttrs: templ.Attributes{"data-on:click": "@delete('/f/1')", "type": "submit", "aria-label": "Hijack"},
		RetryAttrs:  templ.Attributes{"data-retry": "1", "class": "evil"},
	})
	rm := testutil.RawTag(t, out[strings.LastIndex(out[:strings.Index(out, "attachment-card-remove")], "<button"):], "button")
	if !strings.Contains(rm, `data-on:click="@delete(&#39;/f/1&#39;)"`) {
		t.Fatalf("RemoveAttrs not spread: %s", rm)
	}
	if strings.Index(rm, `type="button"`) > strings.Index(rm, `type="submit"`) || strings.Index(rm, `aria-label="Remove x"`) > strings.Index(rm, `aria-label="Hijack"`) {
		t.Fatalf("component attributes must come first so they win: %s", rm)
	}
	rt := testutil.RawTag(t, out, "button")
	if !strings.Contains(rt, `data-retry="1"`) || strings.Index(rt, `class="button button--small button--ghost"`) > strings.Index(rt, `class="evil"`) {
		t.Fatalf("RetryAttrs ordering wrong: %s", rt)
	}
	nodes := testutil.ParseFragment(t, out)
	if btn := testutil.FindElement(nodes, "button"); attachmentAttr(btn, "class") != "button button--small button--ghost" {
		t.Fatalf("parsed first-occurrence class must be the component's: %+v", btn.Attr)
	}
}

func TestAttachmentEscaping(t *testing.T) {
	name := `<b>"Q&A"</b> 'notes'.pdf`
	out, nodes := renderCard(t, AttachmentCardProps{Name: name, Href: "/f?a=1&b=2", Meta: []string{"<i>x</i>"}, Removable: true})
	if strings.Contains(out, "<b>") || strings.Contains(out, "<i>") {
		t.Fatalf("unescaped markup: %s", out)
	}
	a := testutil.FindElement(nodes, "a")
	if attachmentAttr(a, "title") != name || attachmentAttr(a, "download") != name || testutil.NodeText(a) != name || attachmentAttr(a, "href") != "/f?a=1&b=2" {
		t.Fatalf("escaped values must round-trip: %+v", a.Attr)
	}
	if rm := testutil.FindElementByClass(nodes, "attachment-card-remove"); attachmentAttr(rm, "aria-label") != "Remove "+name {
		t.Fatalf("label: %q", attachmentAttr(rm, "aria-label"))
	}
	if meta := testutil.FindElementByClass(nodes, "attachment-card-meta"); testutil.NodeText(meta) != "<i>x</i>" {
		t.Fatalf("meta: %q", testutil.NodeText(meta))
	}
	removed := testutil.RenderToString(t, AttachmentRemoved("<s>x</s>"))
	if strings.Contains(removed, "<s>") {
		t.Fatalf("removed text unescaped: %s", removed)
	}
}

func TestAttachmentClassAndAttrs(t *testing.T) {
	list := testutil.RenderToString(t, AttachmentListComponent(AttachmentListProps{Label: "Files", Stacked: true, Class: "extra", Attrs: templ.Attributes{"id": "files"}}))
	ul := testutil.FindElement(testutil.ParseFragment(t, list), "ul")
	if attachmentAttr(ul, "class") != "attachment-list attachment-list--stacked extra" || attachmentAttr(ul, "role") != "list" || attachmentAttr(ul, "aria-label") != "Files" || attachmentAttr(ul, "id") != "files" {
		t.Fatalf("list attrs: %+v", ul.Attr)
	}
	plain := testutil.FindElement(testutil.ParseFragment(t, testutil.RenderToString(t, AttachmentList("Files"))), "ul")
	if attachmentAttr(plain, "class") != "attachment-list" {
		t.Fatalf("unstacked class: %q", attachmentAttr(plain, "class"))
	}
	_, nodes := renderCard(t, AttachmentCardProps{Name: "x", Class: "mine", Attrs: templ.Attributes{"data-id": "7"}})
	li := testutil.FindElement(nodes, "li")
	if attachmentAttr(li, "class") != "attachment-card mine" || attachmentAttr(li, "data-id") != "7" {
		t.Fatalf("card attrs: %+v", li.Attr)
	}
	removed := testutil.FindElement(testutil.ParseFragment(t, testutil.RenderToString(t, AttachmentRemovedComponent(AttachmentRemovedProps{Text: "a (removed)", Class: "k", Attrs: templ.Attributes{"data-x": "1"}}))), "span")
	if attachmentAttr(removed, "class") != "markdown-file-removed k" || attachmentAttr(removed, "data-x") != "1" || testutil.NodeText(removed) != "a (removed)" {
		t.Fatalf("removed: %+v", removed.Attr)
	}
}

func refCard(name, icon string, meta ...string) AttachmentCardProps {
	return AttachmentCardProps{Name: name, Href: "#", Icon: icon, Meta: meta}
}

func attachmentList(props AttachmentListProps, cards ...AttachmentCardProps) templ.Component {
	children := make([]templ.Component, len(cards))
	for i, c := range cards {
		children[i] = AttachmentCardComponent(c)
	}
	return withChildren(AttachmentListComponent(props), children...)
}

func TestReferenceFileCardsPosted(t *testing.T) {
	assertMatchesReference(t, "file-cards-posted.html", attachmentList(AttachmentListProps{Label: "Files"},
		refCard("Budget 2027.pdf", "file-pdf", "PDF", "1.4 MB"),
		refCard("Membership roster with emergency contacts and dietary notes.xlsx", "file-xls", "Excel spreadsheet", "220 KB"),
		refCard("Site plan.png", "file-png", "PNG image", "3.8 MB"),
	))
}

func TestReferenceFileCardsStates(t *testing.T) {
	assertMatchesReference(t, "file-cards-states.html", attachmentList(AttachmentListProps{Label: "Attached files"},
		AttachmentCardProps{Name: "Minutes March.docx", State: AttachmentQueued, Meta: []string{"Waiting", "48 KB"}, Removable: true},
		AttachmentCardProps{Name: "Annual report 2026 final final.pdf", State: AttachmentUploading, Progress: 0.3, Meta: []string{"Uploading 30%", "12.6 MB"}, Removable: true},
		AttachmentCardProps{Name: "extra notes.csv", State: AttachmentReady, Icon: "file-csv", Meta: []string{"CSV", "8 bytes"}, Removable: true},
		AttachmentCardProps{Name: "Board photo.tiff", State: AttachmentFailed, Icon: "file-image", Meta: []string{"Too large", "20 MB max"}, Retryable: true, Removable: true},
	))
}

func TestReferenceFileCardsStacked(t *testing.T) {
	budget, roster := refCard("Budget 2027.pdf", "file-pdf", "PDF", "1.4 MB"), refCard("Membership roster.xlsx", "file-xls", "Excel spreadsheet", "220 KB")
	budget.Removable, roster.Removable = true, true
	assertMatchesReference(t, "file-cards-stacked.html", attachmentList(AttachmentListProps{Label: "Files", Stacked: true},
		budget, roster,
		AttachmentCardProps{Name: "Quarterly numbers.csv", State: AttachmentUploading, Progress: 0.64, Meta: []string{"Uploading 64%", "2.1 MB"}, Removable: true},
	))
}

func TestReferenceFileRemoved(t *testing.T) {
	assertMatchesReference(t, "file-cards-removed.html", AttachmentRemoved("Budget draft.pdf (removed)"))
}
