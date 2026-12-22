package component

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

// Daytime is the local span drawn on each day bar. It describes daytime in a
// place, not anyone's working hours or availability.
const (
	zoneDaytimeStart = 8
	zoneDaytimeEnd   = 20
)

// DaySpan is a span of one day, in percent (0 to 100).
type DaySpan struct {
	Start float64
	End   float64
}

// ZoneView is one instant seen from the viewer's time zone. Create it with
// NewZoneView, then call At for each zone to compare.
type ZoneView struct {
	Zone string  // Viewer's IANA zone
	Time string  // Viewer's local time, e.g. "9:14 AM"
	Now  float64 // Position in the viewer's day, in percent

	now              time.Time
	dayStart, dayEnd time.Time
}

// ZoneTime is one zone at the instant of its ZoneView, described from the
// viewer's side.
type ZoneTime struct {
	Zone        string    // IANA zone
	Place       string    // City from the zone name, e.g. "St Johns"
	Offset      int       // Seconds east of UTC, for sorting and grouping
	OffsetLabel string    // "UTC−3:30"
	Time        string    // "5:14 PM"
	Day         string    // "Monday · Yesterday"
	Difference  string    // "3 hours ahead of you"
	Daytime     []DaySpan // 8 AM to 8 PM there, placed on the viewer's day
	DaytimeText string    // The same span as a sentence
}

// NewZoneView describes now in the viewer's IANA zone. The application must
// have time zone data, for example by importing time/tzdata.
func NewZoneView(now time.Time, viewerZone string) (ZoneView, error) {
	loc, err := loadZone(viewerZone)
	if err != nil {
		return ZoneView{}, err
	}
	local := now.In(loc)
	y, m, d := local.Date()
	v := ZoneView{
		Zone:     viewerZone,
		Time:     zoneClock(local),
		now:      local,
		dayStart: startOfDay(y, m, d, loc),
		dayEnd:   startOfDay(y, m, d+1, loc),
	}
	v.Now = v.percent(now)
	return v, nil
}

// At describes another IANA zone at the same instant.
func (v ZoneView) At(zone string) (ZoneTime, error) {
	loc, err := loadZone(zone)
	if err != nil {
		return ZoneTime{}, err
	}
	local := v.now.In(loc)
	_, offset := local.Zone()
	_, viewerOffset := v.now.Zone()
	out := ZoneTime{
		Zone:        zone,
		Place:       zonePlace(zone),
		Offset:      offset,
		OffsetLabel: zoneOffsetLabel(offset),
		Time:        zoneClock(local),
		Day:         zoneDay(local, v.now),
		Difference:  zoneDifference(offset - viewerOffset),
	}
	out.Daytime, out.DaytimeText = v.daytime(local)
	return out, nil
}

// loadZone rejects names that would silently mean the server's own zone.
func loadZone(zone string) (*time.Location, error) {
	if zone == "" || zone == "Local" {
		return nil, fmt.Errorf("zone times: %q is not an IANA time zone", zone)
	}
	return time.LoadLocation(zone)
}

// startOfDay is the first instant of a date. Some zones skip midnight when
// their clocks change, and time.Date may then return the evening before.
func startOfDay(y int, m time.Month, d int, loc *time.Location) time.Time {
	start := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if dayKey(start) != dayKey(time.Date(y, m, d, 12, 0, 0, 0, loc)) {
		_, start = start.ZoneBounds()
	}
	return start
}

func zoneClock(t time.Time) string { return t.Format("3:04 PM") }

func zonePlace(zone string) string {
	return strings.ReplaceAll(zone[strings.LastIndex(zone, "/")+1:], "_", " ")
}

// zoneOffsetLabel uses a true minus sign and keeps minutes for fractional zones.
func zoneOffsetLabel(seconds int) string {
	sign := "+"
	if seconds < 0 {
		sign, seconds = "−", -seconds
	}
	label := "UTC" + sign + strconv.Itoa(seconds/3600)
	if minutes := seconds % 3600 / 60; minutes != 0 {
		label += fmt.Sprintf(":%02d", minutes)
	}
	return label
}

func zoneDay(local, viewer time.Time) string {
	weekday := local.Weekday().String()
	switch {
	case dayKey(local) == dayKey(viewer):
		return weekday + " · Today"
	case dayKey(local) == dayKey(viewer.AddDate(0, 0, -1)):
		return weekday + " · Yesterday"
	case dayKey(local) == dayKey(viewer.AddDate(0, 0, 1)):
		return weekday + " · Tomorrow"
	}
	return weekday
}

func zoneDifference(seconds int) string {
	if seconds == 0 {
		return "Same time as you"
	}
	direction := "ahead of you"
	if seconds < 0 {
		direction, seconds = "behind you", -seconds
	}
	var parts []string
	for _, part := range []struct {
		n    int
		unit string
	}{{seconds / 3600, "hour"}, {seconds % 3600 / 60, "minute"}} {
		switch part.n {
		case 0:
		case 1:
			parts = append(parts, "1 "+part.unit)
		default:
			parts = append(parts, strconv.Itoa(part.n)+" "+part.unit+"s")
		}
	}
	return strings.Join(append(parts, direction), " ")
}

// percent places t by the viewer's clock, not by elapsed time, so noon stays in
// the middle and matches the slider on days when the clocks change.
func (v ZoneView) percent(t time.Time) float64 {
	if !t.Before(v.dayEnd) {
		return 100
	}
	local := t.In(v.now.Location())
	return float64(local.Hour()*3600+local.Minute()*60+local.Second()) / 864
}

// daytime maps each nearby local day's daytime onto the viewer's day.
// time.Date applies the zone's own daylight saving rules on each date.
func (v ZoneView) daytime(local time.Time) ([]DaySpan, string) {
	var spans []DaySpan
	var text []string
	y, m, d := local.Date()
	for delta := -1; delta <= 1; delta++ {
		start := time.Date(y, m, d+delta, zoneDaytimeStart, 0, 0, 0, local.Location())
		end := time.Date(y, m, d+delta, zoneDaytimeEnd, 0, 0, 0, local.Location())
		if start.Before(v.dayStart) {
			start = v.dayStart
		}
		if end.After(v.dayEnd) {
			end = v.dayEnd
		}
		if !start.Before(end) {
			continue
		}
		spans = append(spans, DaySpan{Start: v.percent(start), End: v.percent(end)})
		until := zoneClock(end.In(v.now.Location()))
		if end.Equal(v.dayEnd) {
			until = "midnight"
		}
		text = append(text, zoneClock(start.In(v.now.Location()))+" to "+until)
	}
	return spans, "Daytime there (8 AM to 8 PM) is " + strings.Join(text, " and ") + " your time."
}

// Datastar expressions. They use the browser's Intl, so they need only the
// open-source Datastar bundle. Each keeps the server text until the scope sets
// $_zoneNow, and none includes caller input.
const (
	// zoneAt is the instant every clock shows: now plus the slider's offset.
	zoneAt         = `$_zoneNow + $_zoneShift * 6e4`
	zoneTimeFormat = `hour: 'numeric', minute: '2-digit'}).format(` + zoneAt + `).replace(/\s/g, ' ')`
	zoneViewerText = `new Intl.DateTimeFormat('en-US', {timeZone: $_zoneViewer, ` + zoneTimeFormat
	zoneLocalText  = `new Intl.DateTimeFormat('en-US', {timeZone: el.dataset.zone, ` + zoneTimeFormat
	// The sv locale writes dates as 2026-12-22 and times as 08:15.
	zoneViewerMins = `new Intl.DateTimeFormat('sv', {timeZone: $_zoneViewer, hour: '2-digit', minute: '2-digit'}).format(` + zoneAt + `).split(':').reduce((h, m) => h * 60 + +m)`
	zoneDate       = `new Intl.DateTimeFormat('sv', {timeZone: `
	zoneDayGap     = `(Date.parse(` + zoneDate + `el.dataset.zone}).format(` + zoneAt + `)) - Date.parse(` + zoneDate + `$_zoneViewer}).format(` + zoneAt + `))) / 864e5`

	zoneTickExpression   = `$_zoneNow = Date.now()`
	zoneTimeExpression   = `$_zoneNow ? ` + zoneLocalText + ` : el.textContent`
	zoneViewerExpression = `$_zoneNow ? ` + zoneViewerText + ` : el.textContent`
	zoneDayExpression    = `$_zoneNow ? new Intl.DateTimeFormat('en-US', {timeZone: el.dataset.zone, weekday: 'long'}).format(` + zoneAt + `) + ({'-1': ' · Yesterday', '0': ' · Today', '1': ' · Tomorrow'}[` + zoneDayGap + `] ?? '') : el.textContent`
	zoneNowExpression    = `$_zoneNow ? ` + zoneViewerMins + ` / 14.4 + '%' : el.style.insetInlineStart`
	zoneSliderValue      = `$_zoneNow && (el.value = ` + zoneViewerMins + `)`
	// A jump across a clock change lands an hour off, so it is corrected once.
	// Single steps are not, or the arrow keys could not pass a skipped hour.
	zoneSliderInput = `const to = +el.value, by = to - ` + zoneViewerMins + `; $_zoneShift += by; Math.abs(by) > 60 && ($_zoneShift += (to - ` + zoneViewerMins + ` + 2160) % 1440 - 720)`
	zoneSliderText       = `$_zoneNow ? ` + zoneViewerText + ` + ($_zoneShift ? '' : ', now') + '. Their time ' + ` + zoneLocalText + ` : el.getAttribute('aria-valuetext')`
	zoneResetExpression  = `$_zoneShift = 0; el.closest('.zone-times').querySelector('input[type=range]')?.focus()`
)

// zoneViewerSignal is separate from the shared time, which a server patch must
// not reset, so a patch for another viewer zone still takes effect.
func zoneViewerSignal(viewerZone string) string {
	return `{_zoneViewer: ` + strconv.Quote(viewerZone) + `}`
}

// zoneValueText matches what the slider speaks once Datastar starts.
func zoneValueText(view ZoneView, zone ZoneTime) string {
	return view.Time + ", now. Their time " + zone.Time
}

// daySliderValue rounds to the slider's quarter-hour steps.
func daySliderValue(percent float64) string {
	return strconv.Itoa(min(1425, int(percent*14.4/15+0.5)*15))
}

func daySpanStyle(span DaySpan) templ.SafeCSS {
	return templ.SafeCSS(fmt.Sprintf("inset-inline-start: %.3f%%; inline-size: %.3f%%", span.Start, span.End-span.Start))
}

func dayNowStyle(percent float64) templ.SafeCSS {
	return templ.SafeCSS(fmt.Sprintf("inset-inline-start: %.3f%%", percent))
}
