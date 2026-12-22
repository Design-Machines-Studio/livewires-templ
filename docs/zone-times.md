# Zone times

Compare local times across time zones on the viewer's day. Each bar shows
8 AM to 8 PM in one place, and its marker is a slider: moving it shows every
clock at another time. The bars describe daytime, not working hours or
availability.

Requires `zone-times.css` from Live Wires. The slider and live clocks need the
open-source Datastar bundle, v1.0 or later. No Datastar Pro feature is used.
Without Datastar, the server times stay in place and the sliders are disabled.

## Build the times

```go
view, err := component.NewZoneView(time.Now(), "Asia/Makassar") // the viewer
zone, err := view.At("America/St_Johns")                         // anyone else
```

Both return an error for an unknown name, an empty name and `Local`. Import
`time/tzdata` if the host may not have time zone data. Keep that data
current: browsers use their own copy, so an old server copy shows a different
time until the page starts. `ZoneTime.Offset` is the
offset in seconds, for sorting rows or grouping people who share a time.

## Render them

```templ
@component.ZoneSummary(view, zone)

@component.ZoneTable(view, []component.ZoneTableRow{
	{Zone: zone, Note: "Newfoundland", Detail: people(group)},
})
```

| Component | Use |
| --- | --- |
| `ZoneSummary` | One zone: its time and day, the gap from the viewer, a slider and the viewer's time. |
| `ZoneTable` | Many zones. `Place` overrides the city from the zone name, `Note` adds a line under it, and `Detail` fills the third column. `DetailLabel` names that column and defaults to "People". |
| `ZoneTimes` | The scope for a custom layout. Put `ZoneClock`, `DayBar` and `ZoneViewerTime` inside it. |
| `DayBarComponent` | Any spans of one day. Without a `Label` it is a read-only bar whose marker stays put. |

## Behavior

- All scopes on a page share one slider position and one viewer zone. The
  signals are `_zoneNow`, `_zoneShift` and `_zoneViewer`.
- Clocks refresh every 15 seconds in the browser. Nothing is fetched and
  nothing is announced as time passes.
- The slider speaks the viewer's time and the time in its zone. A table has one
  slider in the tab order, because every row moves the same time.
- The UTC offset, the gap from the viewer and the filled spans describe the
  moment the page was rendered. They do not follow the slider past a clock
  change.
- Text is US English with a 12-hour clock.

## What the application owns

Who may see a person's time zone, consent to share it, grouping people, and
every link. Never infer a zone from an address, IP or device.
