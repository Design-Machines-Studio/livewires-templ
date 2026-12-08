# File cards

`component.AttachmentList`, `component.AttachmentCard` and
`component.AttachmentRemoved` render the Live Wires file card markup from
caller-supplied state. They only render. Nothing here uploads, queues, retries,
polls progress or deletes files, and the buttons do nothing until the caller
adds attributes.

## Required Live Wires version

Live Wires **v2.30.0** (`724510e75e2b9dc335c250a714281b23a2235ee2`, the merge
of [livewires#49](https://github.com/Design-Machines-Studio/livewires/pull/49)).
Earlier versions have no `.attachment-*` or `.markdown-file-removed` styles.
The contract is the header comment and rules in
[`src/css/6_components/attachments.css`](https://github.com/Design-Machines-Studio/livewires/blob/724510e75e2b9dc335c250a714281b23a2235ee2/src/css/6_components/attachments.css),
with golden markup in
[`public/reference/components/file-cards.html`](https://github.com/Design-Machines-Studio/livewires/blob/724510e75e2b9dc335c250a714281b23a2235ee2/public/reference/components/file-cards.html).
Copies of that reference are in `component/testdata/livewires/file-cards-*.html`
and the render tests compare against them.

## API

```go
@component.AttachmentListComponent(component.AttachmentListProps{Label: "Files", Stacked: true}) {
	@component.AttachmentCardComponent(component.AttachmentCardProps{
		Name: "Budget 2027.pdf", Href: downloadURL, Icon: "file-pdf",
		Meta: []string{"PDF", "1.4 MB"}, Removable: true,
		RemoveAttrs: templ.Attributes{"data-on:click": "@delete('/files/7')"},
	})
}
<p>The earlier numbers are in @component.AttachmentRemoved("Budget draft.pdf (removed)").</p>
```

| Type | Field | Meaning |
|---|---|---|
| `AttachmentListProps` | `Label` | `aria-label` on `ul.attachment-list[role=list]` |
| | `Stacked` | Adds `attachment-list--stacked` (full-width cards) |
| | `Class`, `Attrs` | Extra classes and attributes on the `ul` |
| `AttachmentCardProps` | `Name` | File name. Shown in full in the DOM (CSS truncates) and repeated in `title`, and in `download` when linked |
| | `Href` | Download URL for a posted card. With no `Href`, the name renders as a span |
| | `Meta` | One `<span>` per part. CSS draws the separator |
| | `State` | `""` (posted), `queued`, `uploading`, `ready` or `failed`. Constants: `AttachmentPosted`, `AttachmentQueued`, `AttachmentUploading`, `AttachmentReady`, `AttachmentFailed`. **Unknown values render as posted.** |
| | `Progress` | Torque loader progress for queued and uploading. Clamped to 0–1, and NaN becomes 0 |
| | `Icon` | Sprite symbol name. Defaults to `file` |
| | `SpriteHref` | Sprite URL without a fragment. Defaults to `/icons/phosphor-bold.svg`, the same default as `form.IconPicker` |
| | `Removable` | Renders the Remove button |
| | `Retryable` | Renders Retry before Remove. Only in the `failed` state |
| | `RemoveLabel`, `RetryLabel` | Replace the default `aria-label` values `Remove <Name>` and `<RetryText> <Name>`. Keep the visible text in any custom label |
| | `RetryText` | Retry's visible text. Defaults to `Retry` |
| | `RemoveAttrs`, `RetryAttrs` | Spread on each button after the component's attributes |
| | `Actions` | Replaces the generated buttons inside `.attachment-card-actions` |
| | `Class`, `Attrs` | Extra classes and attributes on the `li` |
| `AttachmentRemovedProps` | `Text`, `Class`, `Attrs` | `span.markdown-file-removed`. Plain text, not a link |

Convenience wrappers: `AttachmentList(label)` with children,
`AttachmentCard(name, href, icon, meta)` for a posted card, and
`AttachmentRemoved(text)`.

`.attachment-card-actions` is emitted only when there is at least one action:
`Actions`, `Removable`, or `Retryable` on a failed card.

## States and who supplies each text

| State | `data-attachment-state` | `aria-busy` | Icon | Name | Typical caller meta |
|---|---|---|---|---|---|
| posted (`""`) | omitted | omitted | sprite `Icon` | `a.attachment-card-link` with `href`, `download` and `title` | `"PDF"`, `"1.4 MB"` |
| `queued` | `queued` | `true` | Torque loader, `--p` from `Progress` | span with `title` | `"Waiting"`, `"48 KB"` |
| `uploading` | `uploading` | `true` | Torque loader, `--p` from `Progress` | span with `title` | `"Uploading 30%"`, `"12.6 MB"` |
| `ready` | `ready` | omitted | sprite `Icon` | span with `title` | `"CSV"`, `"8 bytes"` |
| `failed` | `failed` | omitted | sprite `Icon` | span with `title` | `"Too large"`, `"20 MB max"` |

The caller formats every string: type label, size, progress words, error text
and button labels. The library does no byte or percent formatting, MIME
sniffing or extension-to-icon mapping. The Torque loader is the decorative
`LoaderIconComponent` (`aria-hidden`, `focusable="false"`,
`data-state="pending"`). Its progress is not announced. Put progress in `Meta`
when users need to hear it.

## Icons and sprite

The caller picks `Icon` (for example `file-pdf`, `file-xls`, `file-csv`,
`file-image`) and must serve a sprite that contains it. Remove always uses
the `trash` symbol from the same sprite. The default sprite path matches the
Live Wires Phosphor Bold sprite at `/icons/phosphor-bold.svg`. Set
`SpriteHref` when the application serves it elsewhere.

## Trust rules

- `Href` must be a trusted, server-generated download URL. templ sanitizes it
  and replaces unsafe schemes such as `javascript:` with
  `about:invalid#TemplFailedSanitizationURL`. Sanitizing is a backstop, not
  validation.
- `Name`, `Meta`, labels and `AttachmentRemoved` text may be user data. templ
  escapes them as text and attribute values.
- `Attrs`, `RemoveAttrs` and `RetryAttrs` are spread directly into HTML. Never
  populate them from untrusted input. Use developer-controlled `data-*`,
  `aria-*` and Datastar attributes only.
- Button attribute maps follow the two-map rule: they render after the
  component's attributes, so on a collision the component's value wins (HTML
  first occurrence). Do not pass `type`, `class` or `aria-label` through them.
  Use `RemoveLabel` or `RetryLabel` for labels.

## Layout

The components emit no layout primitives. The reference wraps the stacked list
in `section.box.bg-subtle.stack`. That wrapper belongs to the caller.

## Known producer gaps (Live Wires v2.30.0)

- Retry uses `button--small`, which sets `--touch-target-min: 0`. Measured
  Retry size is 40×25 to 54×33 CSS px. That meets WCAG 2.5.8 (24px) but not
  the 44px minimum `attachments.css` applies to the other buttons. Remove
  measures 44×44.
- Failed meta text is `--color-error` at `text-xs` on the card background.
  Measured contrast is 4.17:1 in light and 3.0:1 in dark, below the 4.5:1
  WCAG 1.4.3 AA minimum.
- The meta separator uses `content: "·" / ","`. Chromium's accessibility tree
  exposes it as a comma (`PDF,1.4 MB`). Whether a screen reader pauses there
  has not been tested.

## Gallery

`/examples/file-cards` in the maintained gallery demonstrates every state,
long and escaped names, wrapping and stacked lists, the removed placeholder,
and inherited, light and dark schemes. The data, hrefs, message block, boxes
and scheme wrappers in `examples/gallery/file_cards.templ` are demonstration
only. Nothing uploads, and Remove and Retry do nothing.
