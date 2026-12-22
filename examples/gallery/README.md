# Component gallery

The gallery renders this checkout's generated Go/Templ components. It is local
development tooling. Live Wires supplies the CSS and JavaScript; the Go component
package still contains neither. Demo requests and reorders are simulated.
Nothing is saved. Native sortable moves carry their order in the URL, so the
base example URL resets the page.

## Start and review

Run these commands from the repository root on NED as `ned`, using rootless
Docker. Go, Templ generation, compilation and serving stay inside Docker.
Python 3.12+, Docker Compose, Git and an installed Workflow Kernel are required.
Local browser review also needs Node.js and npm.

```sh
examples/gallery/run.sh start
examples/gallery/run.sh status
```

Startup acquires and verifies the locked assets, freezes the current worktree
inputs, generates and builds in Docker, then publishes an unused Docker-assigned
port on `127.0.0.1`. Read the actual `url` from status; no fixed port is reserved
or taken over. The index is `/`; example URLs are `/examples/relative-time`,
`/examples/copy`, `/examples/loading`, `/examples/toast`, `/examples/sortable`,
`/examples/inline-edit`, `/examples/combobox`, `/examples/save-status` and
`/examples/page-header`, `/examples/comments`, `/examples/loaders`,
`/examples/widgets`, `/examples/people-picker`, `/examples/cards`, `/examples/mention-suggestions`, `/examples/icon-picker`, `/examples/file-cards` and `/examples/zone-times`.

The runner uses the host-selected user installation from Claude's
`installed_plugins.json`, checks its plugin identity/version, and invokes the
documented Workflow Kernel launcher. The launcher resolves the compatible
runtime. Other hosts set `WORKFLOW_KERNEL` to their host-selected bundle's
`skills/workflow-kernel/references/workflow-kernel-launcher.sh`. Do not glob a
cache, select by modification time, or paste a versioned cache path into code.
Kernel is used only for Docker ownership and cleanup; startup reads no review
approval, findings or coverage state.

```sh
npm ci --prefix examples/gallery
(cd examples/gallery && npx playwright install chromium)
GALLERY_URL="$(examples/gallery/run.sh status | jq -r .url)" \
  npm test --prefix examples/gallery
```

Playwright runs locally in the gallery's network environment. T3 reachability,
a domain, tunnel or shared preview is unnecessary. The committed package lock
pins the test dependency and its browser installer. If Linux browser libraries
are missing, install them through the host's existing operations procedure;
do not run a development agent with system privileges.

Tests capture each example at 1440px desktop and 390px mobile widths, reject
page/network errors, verify served asset checksums, and exercise representative
enhanced and native behavior. Results, screenshots, traces on failure and
`source.json` files land under ignored `examples/gallery/test-results/`.
Set `GALLERY_EVIDENCE` to a fresh absolute evidence directory to preserve a run.
Screenshot names carry the example, device, source commit and content
fingerprint; the rendered footer records the same source and dirty state.
DOM assertions and synthetic keyboard events do not prove real IME or
screen-reader behavior. Record those manual checks separately.

## Rebuild and stop

```sh
examples/gallery/run.sh rebuild
examples/gallery/run.sh status
examples/gallery/run.sh verify
examples/gallery/run.sh stop
```

Rebuild stops only this instance's recorded Docker resources and serves a new
snapshot from this worktree. The assigned port can change; refresh `GALLERY_URL`.
Status compares the current checkout with the compiled receipt. A
`source-mismatch` means the running output needs a rebuild. `/healthz` reports
the immutable compiled source and asset lock, independently of runtime labels.

`verify` runs the Python runner regression checks, all Go tests and vet inside
the isolated Docker builder, then checks the complete generated-file inventory
and contents against the checkout, including newly generated files. It does not restart
a running gallery. Stale generated files are a failure; run `make generate`
inside the repository's Docker development service and commit the generated
files before retrying.

Each worktree has its own ignored `.gallery/instance.json`, randomly named
Compose project, external cache/build/evidence root and Kernel resource
registry. Two worktrees can run at once. Do not copy `.gallery` or
`.workflow-kernel` state into another checkout. Stop uses freshly inspected,
creation-recorded exact IDs through Kernel's cleanup commands. It never runs
Compose down against another project or executes the stale-resource sweep.
Restart with `start`; retained assets and caches make this cheap.

Stop retains the verified asset cache, compiled build, cache and lifecycle
receipts at the `run` path reported by status. Docker networks/containers are
released. Build images remain as Docker's reusable build cache. Keep evidence
until review is complete. For final disposal, stop first, then use Workflow
Kernel's `owned-run-finish --run-root <exact run path> --outcome succeeded`.
Remove only this worktree's `.gallery/instance.json` after successful disposal.
Do not prune shared Docker resources or delete another worktree's state.

## Locked assets

`assets.lock.json` records exact Live Wires revision
`76125e21aeddc83e32a5d5f89b18b8892397c554` (v2.31.0), source URLs, SHA-256 hashes, sizes
and license provenance. Required files are fetched from that revision into the
instance's external development cache, never from a mutable producer checkout,
Vite server or floating CDN. The save-status example uses the producer's exact
source stylesheet because it is not yet a separate distribution file. No CSS
or producer runtime is committed here. The server verifies the files again
before listening. Recheck all maintained examples whenever a shared asset
changes.

`run.sh assets` acquires/verifies without starting the server. A missing or
unreachable source fails startup; no substitute or older cached revision is
used. A corrupt cached file fails closed. Remove only the named corrupt cache
file and retry `assets`. A checksum mismatch from the source requires checking
the producer commit and updating the lock deliberately; never accept new
bytes by suppressing verification. Keep the producer license with cached files.

## Add an example

1. Add a stable name to `examples` in `main.go` and a rendering branch in
   `page.templ`. Call actual Props components or a shared example template.
2. Add application-owned setup and teardown to `demo.js` using the producer's
   public APIs. Keep simulated transport/outcomes here, outside component code.
   Preserve visible content and native forms without JavaScript.
3. Add required asset entries at one compatible exact producer revision,
   including checksums, sizes and license notice. Fetch dependencies locally.
4. Add a rendering/route check and the representative browser case to
   `tests/gallery.spec.mjs`. Generate in Docker, commit `_templ.go`, run `verify`,
   rebuild and capture evidence from the resulting source.

Inline editing uses the actual wrappers merged in PR #18 at trusted main
66cf4fbb61c585943eb388ee9e2b7dbac8d2ce1b. Its application adapter uses matching
context/edit/request IDs, simulated confirmation/rejection/unknown results,
and late-result cancellation. It does not modify the producer or save text.

The combobox example uses the optional single-select assets from the exact
producer revision in the lock. It shows an optional timezone override, a
required select associated with the form from outside it, native reset and GET
submission, and application-simulated local/remote search. The remote response
control includes deterministic delay, out-of-order, error and empty-result
modes. No search endpoint is called and nothing is saved. The example is based
on Baseplate's `interface_timezone` field; an empty value means organization
default, and Baseplate's saved non-curated values remain application-owned.

The comments example uses the shared article API for ordinary proposal comments and Chat replies. Its pinned Live Wires v2.25.0 CSS includes the shared comment contract. It covers linked/unlinked authors and avatars, semantic time/permalinks, rich content, edited metadata, footer actions and multiple unique anchors. Comments browser checks add 320px/375px, desktop, 640px reflow, 200% CSS zoom, light/dark/inherited schemes, keyboard order and no-JavaScript links. These are not actual screen-reader or native browser zoom results. See [the API contract](../../docs/comments.md).

The loaders example uses Live Wires v2.25.0 and demonstrates Ratchet, Driver Line (Phillips and mixed), Torque progress, busy buttons, saving and optional loading-region indicators. The overlay preview keeps the outer status wrapper mounted, focuses its hidden label, makes background content inert and restores focus on Escape or timeout. It stays hidden without JavaScript. Production applications own these policies and request state.

The `/examples/loading` request simulation now uses Driver Line inside LoadingRegion. Choose Delayed to see the centered hardware appear after the controller delay and disappear when the request settles; the separate status announcement and unrelated editing remain intact.

The people-picker example uses the actual `form.PeoplePicker*` components and
Live Wires v2.25.0 at the pinned producer commit in `assets.lock.json`. Its
group-selection, exclusion, organizer and Clear state is simulated in the
gallery only. Reload resets it, nothing is saved, and group/Clear buttons stay
disabled without JavaScript. Selection, organizer and role controls remain
native inputs. See [`docs/people-picker.md`](../../docs/people-picker.md) for
the API and server-side locked-value caveat.

The `/examples/widgets` example renders the public frame, standalone/grouped
metrics and quiet messages using the v2.25.0 lock. It includes long
headings/actions, optional slots, zero and denied/unavailable observations,
short/default/long metric values, independent value typography, inherited
schemes, lists, Timeline, StatusIndicator, thin ProgressBar and complete chart
fallback tables. See [the API and consumer mapping](../../docs/widgets.md).
Widgets Playwright checks use the exact producer HTML retained in
`component/testdata/livewires/widgets-reference.html`; the comparison injects
the same locked CSS and disables producer site scripts/includes.

The `/examples/cards` example renders the actual `component.Card*` footer and summary components
using Live Wires v2.26.0 (the lock moved from v2.25.0, whose other asset files are byte-identical;
only `main.css` changed). It shows the existing basic, link, media and header cards unchanged,
footers on any card including a header directly followed by a footer, summary grids for people
and counts, author with a sentence date, author with members, a New/Updated badge and a clock
date, the 3- and 4-line limits (with a custom-property override through `Attrs`), and the
producer caveat that initial avatars blend into `--color-subtle`. All names, counts, dates and
copy are placeholder data. The page passes the canonical cluster classes and Phosphor Bold
icons itself because the component package emits no layout or icons. Its Playwright spec
(`tests/cards.spec.mjs`) runs at 375px and 1280px in light and dark: it checks equal heights and
aligned footers, line limits, the focus ring inside the clamp, header-rule rules, no horizontal
scroll and computed-style parity with the retained producer reference. Set `PRODUCER_MANUAL` to a
saved copy of the producer manual page to also capture it. See
[`docs/card-summary.md`](../../docs/card-summary.md).


The `/examples/mention-suggestions` route uses Live Wires v2.27.0, including
its optional `combobox.css`. It renders static states and independent LTR/RTL
editors with fictional fixture data. `mention-demo.js` adapts the producer's
page-only demonstration; state/row fragments come from `/demo/mentions` using
the public Templ components. Nothing is saved and no directory exists. No
controller is imported by the library. See [the API and editor contract](../../docs/mention-suggestions.md).

The `/examples/icon-picker` route uses Live Wires v2.29.1: `main.css`, the
optional `icon-picker.js` enhancer, and the Phosphor Bold sprite, catalog and
license served under `/icons/` (MIT, Phosphor Icons). It shows bordered and
ghost pickers, with and without a value, in enhanced and unenhanced sections,
plus inherited, light and dark schemes in 16rem columns. Each form submits by
GET. The handler echoes valid names and rejects names outside each picker's
rendered subset. Nothing is stored. `icon_picker_subset.go` is a static
48-icon subset generated from the pinned catalog. `tests/icon-picker.spec.mjs`
also runs under `--browser=firefox` and `--browser=webkit`. Forced colors are
emulated in Chromium only. See [the API and hosting contract](../../docs/icon-picker.md).

Moving the lock from v2.27.0 to v2.29.0 changed only `main.css` and
`sortable-list.css`; the other pinned files are byte-identical. The shared
focus ring changed from a 2px accent outline to a 1px muted ring, so every
route's focused rendering differs. At rest only `/examples/widgets` changed,
because metric cells now set `container-type: inline-size`. The cards spec now
expects the clamped-link ring offset to be the negative ring width.

Moving the lock from v2.29.0 to v2.29.1 changed only `main.css` and
`icon-picker.js`, which fix livewires#43–#47. The icon-picker spec asserts each
fix: Remove keys, no `aria-haspopup`, Recent buttons, the no-JS Remove focus,
and the forced-colors checked border.

Moving the lock from v2.29.1 to v2.30.0 changed only `main.css`, which adds
the file card styles (livewires#49). The other pinned files are byte-identical.

The `/examples/file-cards` route renders the actual `component.Attachment*`
components with Live Wires v2.31.0 and the pinned Phosphor Bold sprite. It
shows posted cards under a message-like block, every upload state, a long name
and a name that needs escaping, a stacked list in a narrow box, the removed-file
placeholder in running text, and stacked lists in inherited, light and dark
schemes. Nothing uploads, file links save the page itself as a placeholder file, and
Remove and Retry have no behaviour. All names, sizes and progress text are placeholder data
formatted by the page. `tests/file-cards.spec.mjs` covers 320, 375, 768 and
1280px in light and dark, 200% CSS zoom (not native browser zoom), forced
colors and reduced motion, and
captures the producer manual page when `PRODUCER_MANUAL` is set. See
[the API contract](../../docs/file-cards.md).

Moving the lock from v2.30.0 to v2.31.0 changed only `main.css`, which adds
the tooltip styles (livewires#51). The other pinned files are byte-identical.
