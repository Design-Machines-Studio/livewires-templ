package component

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/a-h/templ"

	"github.com/Design-Machines-Studio/livewires-templ/internal/testutil"
)

// zoneInstant is 9:14 AM on Tuesday, December 22, 2026 in Makassar (UTC+8).
var zoneInstant = time.Date(2026, 12, 22, 1, 14, 0, 0, time.UTC)

func zoneAtInstant(t *testing.T, now time.Time, viewer, zone string) (ZoneView, ZoneTime) {
	t.Helper()
	view, err := NewZoneView(now, viewer)
	if err != nil {
		t.Fatal(err)
	}
	zt, err := view.At(zone)
	if err != nil {
		t.Fatal(err)
	}
	return view, zt
}

func TestZoneTimeDescribesOtherZones(t *testing.T) {
	for _, tc := range []struct {
		zone, place, offset, time, day, difference string
	}{
		{"America/Los_Angeles", "Los Angeles", "UTC−8", "5:14 PM", "Monday · Yesterday", "16 hours behind you"},
		{"America/St_Johns", "St Johns", "UTC−3:30", "9:44 PM", "Monday · Yesterday", "11 hours 30 minutes behind you"},
		{"Asia/Kathmandu", "Kathmandu", "UTC+5:45", "6:59 AM", "Tuesday · Today", "2 hours 15 minutes behind you"},
		{"Asia/Makassar", "Makassar", "UTC+8", "9:14 AM", "Tuesday · Today", "Same time as you"},
		{"Asia/Tokyo", "Tokyo", "UTC+9", "10:14 AM", "Tuesday · Today", "1 hour ahead of you"},
		{"UTC", "UTC", "UTC+0", "1:14 AM", "Tuesday · Today", "8 hours behind you"},
	} {
		_, got := zoneAtInstant(t, zoneInstant, "Asia/Makassar", tc.zone)
		if got.Place != tc.place || got.OffsetLabel != tc.offset || got.Time != tc.time || got.Day != tc.day || got.Difference != tc.difference {
			t.Errorf("%s: got %+v", tc.zone, got)
		}
	}
	// Late evening west of the date line: Kiritimati is already in tomorrow.
	_, got := zoneAtInstant(t, zoneInstant, "Pacific/Honolulu", "Pacific/Kiritimati")
	if got.Day != "Tuesday · Tomorrow" {
		t.Errorf("date line day = %q", got.Day)
	}
}

func TestZoneViewRejectsUnknownAndServerZones(t *testing.T) {
	view, err := NewZoneView(zoneInstant, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	for _, zone := range []string{"", "Local", "Mars/Olympus", "../etc/passwd"} {
		if _, err := NewZoneView(zoneInstant, zone); err == nil {
			t.Errorf("NewZoneView(%q) accepted", zone)
		}
		if _, err := view.At(zone); err == nil {
			t.Errorf("At(%q) accepted", zone)
		}
	}
}

func TestZoneDaytimeSpans(t *testing.T) {
	// Toronto daytime is 9 PM to 9 AM in Makassar, so it wraps midnight.
	_, got := zoneAtInstant(t, zoneInstant, "Asia/Makassar", "America/Toronto")
	want := []DaySpan{{0, 37.5}, {87.5, 100}}
	if len(got.Daytime) != 2 || got.Daytime[0] != want[0] || got.Daytime[1] != want[1] {
		t.Errorf("spans = %v, want %v", got.Daytime, want)
	}
	if got.DaytimeText != "Daytime there (8 AM to 8 PM) is 12:00 AM to 9:00 AM and 9:00 PM to midnight your time." {
		t.Errorf("text = %q", got.DaytimeText)
	}
	// Toronto springs forward on March 8, 2026. The bar still follows the clock.
	view, got := zoneAtInstant(t, time.Date(2026, 3, 8, 16, 0, 0, 0, time.UTC), "America/Toronto", "America/Toronto")
	if view.Time != "12:00 PM" || view.Now != 50 || len(got.Daytime) != 1 || int(got.Daytime[0].Start*3) != 100 {
		t.Errorf("DST day: %s %v %v", view.Time, view.Now, got.Daytime)
	}
}

// Santiago skips midnight on September 6, 2026: the day starts at 1 AM.
func TestZoneDayThatSkipsMidnight(t *testing.T) {
	_, got := zoneAtInstant(t, time.Date(2026, 9, 6, 16, 0, 0, 0, time.UTC), "America/Santiago", "Asia/Tokyo")
	if len(got.Daytime) == 0 {
		t.Fatal("no daytime")
	}
	for _, span := range got.Daytime {
		if span.End <= span.Start {
			t.Errorf("reversed span %v", span)
		}
	}
	if !strings.Contains(got.DaytimeText, "is 1:00 AM to 8:00 AM and 8:00 PM to midnight") {
		t.Errorf("text = %q", got.DaytimeText)
	}
	// 11:30 PM the evening before is still before the end of that day.
	view, _ := zoneAtInstant(t, time.Date(2026, 9, 6, 3, 30, 0, 0, time.UTC), "America/Santiago", "UTC")
	if view.Time != "11:30 PM" || view.Now > 98 {
		t.Errorf("evening before: %s %v", view.Time, view.Now)
	}
}

func TestZoneSummarySlider(t *testing.T) {
	view, zone := zoneAtInstant(t, zoneInstant, "Asia/Makassar", "America/St_Johns")
	html := testutil.RenderToString(t, ZoneSummaryComponent(ZoneSummaryProps{View: view, Zone: zone, Class: "mt-1", Attrs: templ.Attributes{"id": "local"}}))
	for _, want := range []string{
		`class="zone-times zone-summary mt-1"`, `id="local"`,
		"9:44 PM", "Monday · Yesterday", "11 hours 30 minutes behind you", "9:14 AM",
		`value="555" disabled`, `aria-label="Your time"`, `aria-valuetext="9:14 AM, now. Their time 9:44 PM"`, `data-attr:disabled="!$_zoneNow"`,
		`style="visibility: hidden"`, `data-signals__ifmissing=`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	for _, reject := range []string{"aria-live", "<output", "@intl", "tabindex"} {
		if strings.Contains(html, reject) {
			t.Errorf("unexpected %q", reject)
		}
	}
}

func TestDayBarWithoutLabelIsReadOnly(t *testing.T) {
	html := testutil.RenderToString(t, DayBarComponent(DayBarProps{Spans: []DaySpan{{25, 50}}, Now: 99.9, Description: "Open 6 AM to noon."}))
	if strings.Contains(html, "<input") || strings.Contains(html, "data-") || !strings.Contains(html, "Open 6 AM to noon.") || !strings.Contains(html, "inset-inline-start: 25.000%; inline-size: 25.000%") {
		t.Errorf("unexpected markup: %s", html)
	}
	if got := daySliderValue(99.9); got != "1425" {
		t.Errorf("slider value past the last step = %s", got)
	}
}

func zoneTableExample(t *testing.T) templ.Component {
	view, west := zoneAtInstant(t, zoneInstant, "Asia/Makassar", "America/Los_Angeles")
	_, here := zoneAtInstant(t, zoneInstant, "Asia/Makassar", "Asia/Makassar")
	return ZoneTable(view, []ZoneTableRow{
		{Zone: west, Note: "Salt Spring Island", Detail: staticHTML(`<a href="#avery">Avery</a>`)},
		{Zone: here, Detail: staticHTML(`<a href="#kadek">Kadek</a>`)},
	})
}

func TestZoneTableHasOneTabStopAndEscapes(t *testing.T) {
	html := testutil.RenderToString(t, zoneTableExample(t))
	if n := strings.Count(html, `type="range"`); n != 2 {
		t.Errorf("sliders = %d", n)
	}
	if n := strings.Count(html, `tabindex="-1"`); n != 1 {
		t.Errorf("skipped tab stops = %d, want 1", n)
	}
	view, zone := zoneAtInstant(t, zoneInstant, "UTC", "UTC")
	html = testutil.RenderToString(t, ZoneTable(view, []ZoneTableRow{{Zone: zone, Place: `<b>"x"`, Note: "<i>"}}))
	if strings.Contains(html, "<b>") || strings.Contains(html, "<i>") {
		t.Errorf("caller text not escaped: %s", html)
	}
}

// The producer reference documents the CSS contract without Datastar attributes.
var datastarAttributes = regexp.MustCompile(` data-(signals|init|on|text|style|attr|effect|zone)[a-zA-Z0-9_:.\-]*="[^"]*"`)

func TestReferenceZoneTimes(t *testing.T) {
	view, zone := zoneAtInstant(t, zoneInstant, "Asia/Makassar", "America/St_Johns")
	for fixture, c := range map[string]templ.Component{
		"zone-summary.html": ZoneSummary(view, zone),
		"zone-table.html":   zoneTableExample(t),
	} {
		got := datastarAttributes.ReplaceAllString(testutil.RenderToString(t, c), "")
		if path := os.Getenv("ZONE_REFERENCE_OUT"); path != "" {
			if err := os.WriteFile(path+"/"+fixture, []byte(got+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		assertMatchesReference(t, fixture, staticHTML(got))
	}
}
