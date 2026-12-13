# Fixture reuse and v1 readiness

**Recommendation — ship the additions in the next pre-1.0 minor after consumer checks.** Keep v1 open until the proposed public surface has been tried in real host layouts and with assistive technology. [Run the meeting example](../examples/fixtures/README.md).

## Evidence

The inventory counts literal occurrences in tracked .templ source, including examples. These are discovery counts, not rendered instances or migration targets. Aliases, wrappers, Go renderers and generated files are outside the counts. The first four consumers pinned v0.30.0. Jig illustrates host behavior without a direct module requirement.

| Checkout at audit | Templates | Native form tags | Search inputs | Pagination calls | Status roles | Description lists |
|---|---:|---:|---:|---:|---:|---:|
| [Baseplate](https://github.com/Design-Machines-Studio/assembly-baseplate/tree/7cb2e5673722c1388e4941fd7c88abf50b54db1c) | 170 | 136 | 3 | 1 | 109 | 32 |
| [Governance](https://github.com/Design-Machines-Studio/assembly-governance/tree/c19d0304e82abe4532e9dee4b3e6e29859982dc9) | 30 | 41 | 4 | 3 | 43 | 3 |
| [Atlas](https://github.com/Design-Machines-Studio/assembly-atlas/tree/00e8f209cfaaa424bc6de4aca9d2a98e5f6f1a90) | 20 | 7 | 0 | 2 | 38 | 5 |
| [Chat](https://github.com/Design-Machines-Studio/assembly-chat/tree/a76112e2a323236ffb3ddf11b654971d3b94e23d) | 17 | 22 | 2 | 1 | 16 | 0 |
| [Fixture Jig](https://github.com/Design-Machines-Studio/assembly-fixture-jig/tree/5886fe00b7f412e6f535805b89230f32752f6ae8) | 1 | 2 | 0 | 0 | 10 | 0 |

[Live Wires](https://github.com/Design-Machines-Studio/livewires/tree/70e50ceadc3ab4b5fd477346ccd5eb9951c1b87a) was on a grid feature branch. Its forms reference uses native labelled search. The pagination reference shows direct links but the component stylesheet supports a wrapping ordered list. Keep the established Templ list structure. This checkout differs from the [gallery pin](../examples/gallery/assets.lock.json). Verify the actual CSS and optional adapters before adopting other components.

## Migration order

1. **Governance** — In pages/workspace/meetings/list.templ and proposals/log/page.templ, use SearchControl with the existing field name, ID, small input classes and hidden label. Check selectors that assume the toggle immediately precedes the input. Name the meetings navigation with TabsProps.Label. Preserve the canonical URL, scroll and caret logic from proposals/list_async.go. The log shares the meeting phases. The withdrawn list has separate pending and cancellation branches. Exercise each before deleting any dispatch code.
2. **Baseplate** — internal/pagefilters/page_filters.templ owns local signals, the search toggle, tab order and the default submitter. Keep those behaviors. Trial SearchControl only where the extra label fits. In admin storage and membership settings, replace repeated focus targets and linked validation lists with ErrorSummaryComponent. Keep rich application advice as Alert children. Preserve the block Checkbox outside rich task paragraphs in internal/markdown/tasks.go.
3. **Chat** — Keep conversation list GET defaults, date/circle filters and pin mutations separate. In conversations/thread.templ and create.templ preserve form association, maximum length, value preservation and result IDs when adopting SearchControl. In spaces/page.templ keep the fixed table and horizontal-scroll opt-out. The focus and narrow-width truncation overrides in assets/css/fixture.css need a joint peer CSS and zoom check before removal.
4. **Atlas** — Keep the roster refresh timer, visibility checks, clearing of inaccessible data and request feedback in pages/workspace/network/roster.templ. Reuse Pagination with labelled directions for roster and network links. Verify filter retention and interrupted refresh. Use KeyValueList for simple metadata only where its grouping matches.
5. **Fixture Jig** — pages/pages.templ already models native POST fallback, a saved status and an unavailable action. Keep the native status paragraph. A generic notification controller would add state without improving that case.

## Boundaries and compatibility

- The archive and withdrawal forms in Governance proposals/shared.templ repeat a named summary with form-wide and field-specific errors. Supply ordered FieldError values. Keep the reason requirement, receipts and permissions in the handler. ErrorSummary uses an existing Alert and heading, without an implicit second live alert.
- In Governance pages/settings/proposal_types.templ the confirmed switch determines whether the quorum form exists. Preserve the stable empty slot. Percentage, floor, eligibility and whether a change took effect are application rules. [Meeting notes](https://github.com/Design-Machines-Studio/assembly-governance/blob/87ecdbdd1b2421dba6220246474c72a253624a7d/pages/workspace/meetings/notes.templ) also distinguishes an unknown sharing outcome. Request completion alone cannot establish success.
- Baseplate vendors Datastar Pro 1.0.2 (bundle SHA-256 `9e8596bdb3dbdf180c4471022f86649a137c35b3761a5a669636d0cc2536a422`) and datastar-go 1.2.2. The sample requires no new runtime or custom browser controller. Keep routing, retries, cross-request arbitration, session expiry and history in the host. Keep typed values and user copy out of executable expressions.
- SearchSimple and keyed props retain defaults. Unkeyed literals for SearchProps, TabsProps and PaginationProps need conversion. An ID containing underscores or punctuation can change during sanitization. Compare the rendered ID with any existing selector before migration. SearchControl adds a real label. Do not pass duplicate class or ID attributes. Legacy Search retains its wrapper spacing.
- Keep FilterOption and SelectOption aliases for callers. A search input, native select, searchable combobox and checkbox picker solve different selection needs. No safe public deletion was established. Prefer a native status over a wrapper for one line. Use SaveStatus for draft transitions and a durable Alert for partial success.

## Verification and open work

Run `make all` and `make check`. The Docker generator is pinned to v0.3.977 while the module uses v0.3.1001. Generation is reproducible here. Evaluate upgrading together separately. The search and tabs tests now check labels, links and feedback instead of only nonempty rendering. Retain pagination tests for unusual queries, escaping, callback ownership and bounded page windows.

Run `docker compose run --rm dev go test ./component -run '^$' -bench BenchmarkPaginationFiltered -benchmem -count 5`. With 50 pages, current page 25, repeated filters and a fragment, allocations per render fell from 335 to 255 and from 433 to 335 with callback attributes. Five-run median times were 15.59 to 10.96 µs and 38.18 to 15.29 µs respectively. Callback baseline timing varied. These are component renders, not application latency.

The local example passed Chromium and WebKit at 320 and 1280 CSS pixels, JavaScript on and off, with reduced motion, against each checkout's Live Wires and Baseplate styles separately. Checks cover keyboard submission, pending and failed GETs, retries, equal-count results, preserved selection, native pagination, long escaped text, 422 feedback, summary focus and correction. The demo validates a sample range only. Before v1, check real signed-in flows, full consumer builds, screen-reader speech, browser zoom in the Chat picker and host-specific history and cancellation under overlapping requests. No installation was changed.
