package component

import (
	"math"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
	"github.com/a-h/templ"
)

func TestPaginationRanges(t *testing.T) {
	for _, tc := range []struct {
		name           string
		current, total int
		want           string
		active         string
	}{
		{"short", 2, 7, "Previous 1 2 3 4 5 6 7 Next", "2"},
		{"start", 1, 50, "1 2 3 … 50 Next", "1"},
		{"middle", 25, 50, "Previous 1 … 23 24 25 26 27 … 50 Next", "25"},
		{"end", 50, 50, "Previous 1 … 48 49 50", "50"},
		{"one", 1, 1, "1", "1"},
		{"empty", 1, 0, "", ""},
		{"stale empty", 5, 0, "Previous", ""},
		{"out of range", 55, 50, "Previous 1 … 48 49 50", ""},
		{"huge", math.MaxInt, math.MaxInt, "Previous 1 … " + strconv.Itoa(math.MaxInt-2) + " " + strconv.Itoa(math.MaxInt-1) + " " + strconv.Itoa(math.MaxInt), strconv.Itoa(math.MaxInt)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := testutil.RenderToString(t, Pagination(PaginationProps{CurrentPage: tc.current, TotalPages: tc.total, BaseURL: "/items"}))
			nodes := testutil.ParseFragment(t, output)
			if tc.want == "" {
				if len(nodes) != 0 {
					t.Fatalf("empty pagination: %s", output)
				}
				return
			}
			list := testutil.FindElement(nodes, "ol")
			if list == nil {
				t.Fatal("missing page list")
			}
			var labels, active []string
			for item := list.FirstChild; item != nil; item = item.NextSibling {
				label := strings.TrimSpace(testutil.NodeText(item))
				labels = append(labels, label)
				link := item.FirstChild
				if label == "…" {
					hidden, _ := testutil.AttrVal(item, "aria-hidden")
					if link.Data != "…" || hidden != "true" {
						t.Fatal("gap must be non-interactive")
					}
					continue
				}
				if link.Data != "a" {
					t.Fatalf("missing link for %q", label)
				}
				if value, _ := testutil.AttrVal(link, "aria-current"); value == "page" {
					active = append(active, label)
				}
			}
			var wantActive []string
			if tc.active != "" {
				wantActive = []string{tc.active}
			}
			if strings.Join(labels, " ") != tc.want || !slices.Equal(active, wantActive) {
				t.Fatalf("labels %v, current %v", labels, active)
			}
		})
	}
}

func TestPaginationStaleEmptyLink(t *testing.T) {
	var callbackPage int
	var callbackURL string
	output := testutil.RenderToString(t, Pagination(PaginationProps{
		CurrentPage: 5, TotalPages: 0, BaseURL: "/items?tag=a&page=5#results",
		LinkAttrs: func(page int, href string) templ.Attributes {
			callbackPage, callbackURL = page, href
			return templ.Attributes{"data-nav": "items"}
		},
	}))
	link := testutil.FindElement(testutil.ParseFragment(t, output), "a")
	if link == nil {
		t.Fatal("missing return link")
	}
	href, _ := testutil.AttrVal(link, "href")
	rel, _ := testutil.AttrVal(link, "rel")
	nav, _ := testutil.AttrVal(link, "data-nav")
	if href != "/items?page=1&tag=a#results" || rel != "prev" || nav != "items" || callbackPage != 1 || callbackURL != href {
		t.Fatalf("unexpected return link or callback: %s, page %d, URL %q", output, callbackPage, callbackURL)
	}
}

func TestPaginationLinks(t *testing.T) {
	for _, tc := range []struct {
		base     string
		filters  url.Values
		fragment string
	}{
		{base: "/items"},
		{
			base:     "/items?tag=a&tag=b&q=two+words%26more&empty=&page=9&page=10#results",
			filters:  url.Values{"tag": {"a", "b"}, "q": {"two words&more"}, "empty": {""}},
			fragment: "results",
		},
	} {
		t.Run(tc.base, func(t *testing.T) {
			var callbackPages []int
			var callbackURLs []string
			output := testutil.RenderToString(t, Pagination(PaginationProps{
				CurrentPage: 2, TotalPages: 3, BaseURL: tc.base,
				Class: "example", Label: "Items", ListClass: "example-list",
				Attrs: templ.Attributes{"data-nav": "items"},
				LinkAttrs: func(page int, href string) templ.Attributes {
					callbackPages = append(callbackPages, page)
					callbackURLs = append(callbackURLs, href)
					return templ.Attributes{"data-on:click": "page(" + strconv.Itoa(page) + ")"}
				},
			}))
			nodes := testutil.ParseFragment(t, output)
			nav := testutil.FindElement(nodes, "nav")
			if label, _ := testutil.AttrVal(nav, "aria-label"); label != "Items" {
				t.Fatalf("wrong nav label %q", label)
			}
			if value, _ := testutil.AttrVal(nav, "data-nav"); value != "items" {
				t.Fatalf("missing nav attributes: %s", output)
			}
			list := testutil.FindElementByClass(nodes, "example-list")
			if list == nil {
				t.Fatalf("missing list class: %s", output)
			}
			wantPages := []int{1, 1, 2, 3, 3}
			wantRels := []string{"prev", "", "", "", "next"}
			if !slices.Equal(callbackPages, wantPages) {
				t.Fatalf("attribute callback pages = %v", callbackPages)
			}
			i := 0
			for item := list.FirstChild; item != nil; item = item.NextSibling {
				link := item.FirstChild
				href, _ := testutil.AttrVal(link, "href")
				rel, _ := testutil.AttrVal(link, "rel")
				action, _ := testutil.AttrVal(link, "data-on:click")
				page := strconv.Itoa(wantPages[i])
				target, err := url.Parse(href)
				if err != nil || target.Path != "/items" || target.Fragment != tc.fragment || href != callbackURLs[i] || rel != wantRels[i] || action != "page("+page+")" {
					t.Fatalf("link %d: href %q, rel %q, action %q, parse error %v", i, href, rel, action, err)
				}
				query := target.Query()
				if !slices.Equal(query["page"], []string{page}) {
					t.Fatalf("page parameter: %v", query)
				}
				query.Del("page")
				if (len(query) > 0 || len(tc.filters) > 0) && !reflect.DeepEqual(query, tc.filters) {
					t.Fatalf("filter parameters: %v, want %v", query, tc.filters)
				}
				i++
			}
			if i != len(wantPages) {
				t.Fatalf("rendered %d links, want %d", i, len(wantPages))
			}
		})
	}
}

func TestPaginationDirectionalIcons(t *testing.T) {
	output := testutil.RenderToString(t, Pagination(PaginationProps{
		CurrentPage: 2, TotalPages: 3, BaseURL: "/items",
		PreviousIcon: templ.Raw(`<svg id="previous-icon"></svg>`),
		NextIcon:     templ.Raw(`<svg id="next-icon"></svg>`),
	}))
	nodes := testutil.ParseFragment(t, output)
	for _, tc := range []struct {
		id, rel, label string
		leading        bool
	}{
		{"previous-icon", "prev", "Previous", true},
		{"next-icon", "next", "Next", false},
	} {
		icon := testutil.FindElementByID(nodes, tc.id)
		if icon == nil {
			t.Fatalf("missing %s", tc.id)
		}
		decorative := icon.Parent
		link := decorative.Parent
		hidden, _ := testutil.AttrVal(decorative, "aria-hidden")
		rel, _ := testutil.AttrVal(link, "rel")
		if hidden != "true" || link.Data != "a" || rel != tc.rel || strings.TrimSpace(testutil.NodeText(link)) != tc.label {
			t.Fatalf("incorrect icon markup for %s: %s", tc.label, output)
		}
		if tc.leading && link.FirstChild != decorative || !tc.leading && link.LastChild != decorative {
			t.Fatalf("incorrect icon placement for %s: %s", tc.label, output)
		}
	}
}
