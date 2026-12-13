# Build a searchable Fixture

[Page and fragments](page.templ) · [HTTP handlers](main.go) · [Browser checks](check.mjs) · [Consumer audit](../../docs/fixture-readiness.md)

The meeting example accepts GET filters and validates a POST without saving anything. It uses sample members and a sample quorum range. Use your own handler for membership, authorization, CSRF, validation, request limits and persistence.

## Run locally

From the repository root with Docker and the two sibling checkouts, run the following command. Keep the port on loopback. The example reads the host's licensed bundle at runtime. Never copy it into this repository or publish the demo server.

~~~sh
docker compose run --rm -p 127.0.0.1:8088:8080 \
  -v "$PWD/../livewires/public/dist/main.css:/assets/main.css:ro" \
  -v "$PWD/../assembly-baseplate/public/vendor/datastar.js:/assets/datastar.js:ro" \
  dev go run ./examples/fixtures
~~~

Open [Meeting review](http://127.0.0.1:8088/). Omit the JavaScript mount for native-only use. To check the host theme, substitute /../assembly-baseplate/public/dist/main.css for /../livewires/public/dist/main.css after $PWD. In another terminal, run the suite with the bundle mounted.

~~~sh
npm ci --prefix examples/gallery
(cd examples/gallery && npx playwright install chromium webkit)
node examples/fixtures/check.mjs http://127.0.0.1:8088/
~~~

## Choose the smallest control

- Use `form.Search` for a complete field. Use `form.SearchControl` if a filter bar needs the input as a direct child. It emits the label, input and optional feedback as siblings. Keep the visible label unless other visible text makes the purpose clear.
- Use `form.Select` for a short list. For searchable single selection use [Combobox](../../README.md#forms) with its native select and the matching Live Wires adapter. Keep the selected option across remote result changes. For multiple people use [PeoplePicker](../gallery/people_picker.templ) and actual named checkboxes. Restrict both suggestions and submitted IDs on the server.
- Use links for page navigation. `TabsProps.Label` names the inner navigation. Use `PaginationProps.BaseURL` with validated filters and a fragment. The pager replaces page and preserves repeated query values. Set `PreviousLabel`, `NextLabel` and the landmark `Label` together when translating. Cursor links take explicit URLs.
- Put related buttons in `ButtonGroupComponent` with a label. For mixed actions, put a wrapping Live Wires `cluster` in the page. Keep logical source order, allow long text to wrap and check at 320 CSS pixels.
- Use `KeyValueListComponent` for term/value metadata. Keep result rows as native lists or tables when they already communicate structure. Use `EmptyStateComponent` for a valid empty result. For unavailable data keep the last good results clearly identified and offer retry.

## Keep filters and focus intact

~~~templ
@form.SearchControl(form.SearchProps{
    ID: "decision-search", Name: "q", Label: "Search decisions",
    InputClass: "input--small min-w-0", Value: query,
    Attrs: templ.Attributes{"aria-controls": "decisions", "maxlength": "120"},
})
~~~

Use distinct IDs when forms share `q`. Pass raw IDs once. For a link to a Search, Field, Select or Textarea use `form.ControlID` on its explicit ID or, if absent, its name. Reserve the derived hint, error and summary title IDs. Supply trusted attribute names and static Datastar expressions. Never interpolate member text into executable attributes or duplicate generated attributes. Wrapped checkboxes, switches and file inputs take `InputAttrs` on the input.

The [form](page.templ) submits only successful controls. A fresh search omits page. The [handler](main.go) varies on Datastar-Request and returns two matching roots, the status and the results. The search field stays mounted, preserving focus and selection. A separate status outside the busy region reports pending or failure. The count includes filter context so switching between two sets of three meetings still changes the announcement.

The example enhances explicit submit only. Page links remain native, including modified clicks, and target the results heading. An enhanced search leaves the address bar unchanged until navigation. For shareable live filters the host must supply a validated canonical URL, handle history and test Back. For search while typing, debounce input, respect IME composition and cancel superseded requests before accepting newer results. Keep Governance's stale-response, focus and scroll guards when replacing a whole region. Restore only lost focus that was inside, prefer a surviving control, clamp the caret, then fall back to a named heading. Never pull focus back from another control.

See the Datastar [actions](https://data-star.dev/reference/actions) and [attributes](https://data-star.dev/reference/attributes). The example uses form submission, indicator, fetch events, text and attribute binding available in Baseplate's pinned bundle. Pro's replace-url can apply host-approved URLs. It cannot decide which URL is correct.

## Report outcomes truthfully

The POST example keeps the entered value, renders a 422 page with a focused `ErrorSummaryComponent` and links the error to a described field. Empty messages disappear. Use one summary per failed form and autofocus only on the submitted page. For a partial failure focus the new summary after the patch if appropriate. Avoid announcing the same error in an extra live alert.

Use `SaveStatusComponent` for one persistent draft status. Use `AlertComponent` for durable outcomes. For partial success give counts, identify the failed items and retry only those items, for example “3 invitations sent. Lee’s invitation failed. Retry Lee’s invitation.” Reserve urgent alerts for immediate problems. Keep success visible without relying on color or motion.

For destructive actions use `ConfirmationDialogComponent` outside other forms. Supply the POST action and hidden content through `FormContent`. Keep a server confirmation route for native navigation. The host opens the dialog, restores the trigger on cancel and chooses a surviving target after deletion.
