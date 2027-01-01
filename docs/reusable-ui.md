# Reusable UI components

[Build a searchable Fixture](../examples/fixtures/README.md) · [Consumer audit and adoption priorities](../docs/fixture-readiness.md)

Use Live Wires v2.32.0 for dialog headings, compact stack actions, and the new
table presentation options. The Templ package emits markup. The application
owns state, validation and requests.

| Component | Options |
| --- | --- |
| `DialogComponent` | Set `ID`, `TitleID`, and `DescriptionID` to identify the dialog and name its title and description. Render the description with the matching ID. An explicit dialog ID enables a native close form. `NativeClose` enables the form without an ID. Set `FormlessClose` if the application handles dismissal itself. Use `NonModalFallback` when opening with `show()` rather than `showModal()`. `CloseIcon` replaces the default close glyph. |
| `ButtonComponent` | Use `Href` for navigation, `Size` for small or large styling, and `Icon` and `IconEnd` for decorative icons. While busy, the loader takes the leading slot. Disabled links omit their destination. |
| `EmptyStateComponent` | Set `HeadingLevel` to 2, 3, or 4 to render the primary message as a heading. |
| `Pagination` | Set `PreviousURL`, `NextURL`, or `Status` for cursor navigation. Missing URLs omit their links. `Label` names the landmark. `StaticLinkAttrs` supplies shared attributes, and the existing `LinkAttrs` callback can override them. The callback receives page 0 for cursor links. Set `PreviousLabel` and `NextLabel` for translated directions in either mode. |
| `Tabs` | `Label` names the inner navigation landmark. `Attrs` applies to the outer container. `TabProps.Icon` puts a decorative icon before a label. `End` holds one small control at the end of the row. |
| `Table` | `Caption` names the table. `CaptionHidden` keeps it accessible while visually hiding it. `Hover` and `Fixed` select table variants. `ScrollWrapper` adds a keyboard-focusable horizontal scroll region and preserves table layout on narrow screens. |
| `AvatarComponent` | Set `Srcset`, `Sizes`, `Width`, `Height`, and `Loading` for responsive images. `Decorative` hides the avatar itself from assistive technology. A visible name can still be rendered with `ShowName`. |
| `ToastComponent` | Set `MessageAttrs` on the message paragraph and `Silent` to omit the standalone live role. A managed region owns its own announcements. |
| `StatusIndicatorComponent` | Provide text or markup as children when `Label` is empty. A bare dot is decorative. |
| `SortableHandleComponent` and `SortableMoveComponent` | `Icon` overrides the decorative glyph. A move can submit an existing form with `FormID` when `Action` is empty. `Name` and `Value` supply the submitter data. |

## New components

- `AlertComponent` and `Alert` render a message with a Live Wires color scheme.
  Set `Role` or `Live` when the application needs an announcement.
- `DisclosureComponent` and `Disclosure` render native details and summary.
  Supply a named summary even when visually hiding its text.
- `KeyValueListComponent` and `KeyValueList` render a description list.
  Use `grid` or `detail-grid` for responsive columns. `FullWidth` spans the grid.
- `SectionPanelComponent` and `SectionPanel` render a boxed section.
  Supply `HeadingID` to use its heading as the accessible section name.
- `ConfirmationDialogComponent` and `ConfirmationDialog` render a native
  destructive confirmation. The application opens the dialog and provides the
  POST action and any hidden authorization or request fields. Cancel receives
  initial focus and dismisses without submitting the action.

## Form feedback

Use `Search` for a labelled field or `SearchControl` for a filter bar that needs
the input as a direct child. Both accept `ID`, `Label`, `LabelHidden`, `Hint`
and `Error`. Use `InputClass` and `Attrs` on the input. Only `Search` has a
wrapper for `Class`. [See the working GET form](../examples/fixtures/page.templ#L22-L42).

For `ErrorSummaryComponent`, give the summary a unique ID and supply
`FieldError` values in reading order. Omit the field ID for a general error.
For Search, Field, Select and Textarea, set the link target with
`form.ControlID` using the explicit ID or, if absent, the name. Pass the raw
value to the control itself so it is escaped only once.

`Field`, `Textarea`, `Select`, `Radio` and `FileUpload` support an explicit
`ID`, a visually hidden label and a rich `HintContent` component. Enhanced
radio options derive IDs from their group name and value when no explicit ID
is supplied. Enhanced file uploads derive their ID from the input name.

Use `Error` for a server-rendered validation message. If the application loads
Datastar, set `ErrorSignal` to a developer-controlled signal name containing the
validation message. An empty signal clears the live error. Keep the signal name
and all attribute keys under application control.

`Select` supports native `OptionGroups` after ungrouped options and an
`Inline` layout that wraps when space is tight. Set `InputAttrs` on a standalone
`RadioProps` or a `RadioOption` to put attributes on the input itself.
