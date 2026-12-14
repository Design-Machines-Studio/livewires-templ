# Fixture reuse and v1 readiness

**[v0.31.0 is published](https://github.com/Design-Machines-Studio/livewires-templ/releases/tag/v0.31.0).** Keep v1 open until the proposed public surface has been tried in real host layouts and with assistive technology. [Run the meeting example](../examples/fixtures/README.md).

## Evidence

The inventory counts literal occurrences in tracked .templ source, including examples. These are discovery counts, not rendered instances or migration targets. Aliases, wrappers, Go renderers and generated files are outside the counts. The first four consumers pinned v0.30.0. At the audited revision Jig illustrated host behavior without a direct module requirement.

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

## Practices to carry forward

These patterns recurred in source. The counts above do not establish how often users experienced a defect.

| What to look for and why it recurs | Preferred practice and owner | Proportionate verification |
|---|---|---|
| Handwritten search inputs in [meetings](https://github.com/Design-Machines-Studio/assembly-governance/blob/c19d0304e82abe4532e9dee4b3e6e29859982dc9/pages/workspace/meetings/list.templ#L168) and [Chat](https://github.com/Design-Machines-Studio/assembly-chat/blob/a76112e2a323236ffb3ddf11b654971d3b94e23d/pages/workspace/conversations/thread.templ#L401) need distinct labels and targets. The previous Search tied the ID to the submitted name and fixed the label. | **Live Wires Templ and Assembly development** — Keep query names stable. Give each instance a label and unique ID through [Search or SearchControl](../form/search.templ). Check where the input sits before replacing raw markup. | **Yes.** [Render tests](../form/search_test.go) check repeated names, description targets and retained attributes. Avoid a blanket ban on native inputs. |
| [Archive and withdrawal](https://github.com/Design-Machines-Studio/assembly-governance/blob/c19d0304e82abe4532e9dee4b3e6e29859982dc9/pages/workspace/proposals/shared.templ#L636-L694) each build a focus target and error heading. Separate code for field IDs and links can drift when names are escaped. | **Live Wires Templ and repository docs** — Use the [shared summary](../component/error_summary.templ) for ordered errors. Derive links from the rendered control ID. The submitting page decides when to focus. | **Yes.** [Render empty, general and linked errors](../component/error_summary_test.go). The [keyboard example](../examples/fixtures/check.mjs#L72-L83) follows the link to the failed field. |
| [Governance](https://github.com/Design-Machines-Studio/assembly-governance/blob/c19d0304e82abe4532e9dee4b3e6e29859982dc9/pages/workspace/proposals/list_async.go) saves focus and caret around updates. A [later Jig example](https://github.com/Design-Machines-Studio/assembly-fixture-jig/blob/fac515adc1a00521e7afac88e3547d3250fe2644/pages/examples/records/list/page.templ#L28-L57) separates filters from results. Replacing the entire form makes the caller reconstruct editing state. | **Fixture Jig and Assembly development** — Start with a GET form outside the [patched results](../examples/fixtures/page.templ#L60). Preserve filter URLs in page links. Keep response ordering and history with the host. | **Yes.** [Existing browser cases](../examples/fixtures/check.mjs#L29-L70) hold a request open, verify caret and retry, then follow a filtered link. A source grep cannot prove focus behavior. |

**Specific regression for DM Review.** In the meeting example, switching between two facilitators returned three rows each. A count alone left the status unchanged. [Include the applied filters](../examples/fixtures/page.templ#L61-L71) and [check the new text](../examples/fixtures/check.mjs#L48-L52) when rows change without a count change. This demonstrates a failure in the example only. Actual speech still needs a screen reader.

**Possible shared SDK work.** Consider sharing request cancellation only if multiple Fixtures need identical ordering, failure and history behavior. The current evidence supports a shared example. A new controller or CI gate would be premature.

## Boundaries and compatibility

- In Governance pages/settings/proposal_types.templ the confirmed switch determines whether the quorum form exists. Preserve the stable empty slot. Percentage, floor, eligibility and whether a change took effect are application rules. [Meeting notes](https://github.com/Design-Machines-Studio/assembly-governance/blob/87ecdbdd1b2421dba6220246474c72a253624a7d/pages/workspace/meetings/notes.templ) also distinguishes an unknown sharing outcome. Request completion alone cannot establish success.
- Baseplate vendors Datastar Pro 1.0.2 (bundle SHA-256 `9e8596bdb3dbdf180c4471022f86649a137c35b3761a5a669636d0cc2536a422`) and datastar-go 1.2.2. The sample requires no new runtime or custom browser controller. Keep routing, retries, cross-request arbitration, session expiry and history in the host. Keep typed values and user copy out of executable expressions.
- SearchSimple and keyed props retain defaults. Unkeyed literals for SearchProps, TabsProps and PaginationProps need conversion. An ID containing underscores or punctuation can change during sanitization. Compare the rendered ID with any existing selector before migration. SearchControl adds a real label. Do not pass duplicate class or ID attributes. Legacy Search retains its wrapper spacing.
- Keep FilterOption and SelectOption aliases for callers. A search input, native select, searchable combobox and checkbox picker solve different selection needs. No safe public deletion was established. Prefer a native status over a wrapper for one line. Use SaveStatus for draft transitions and a durable Alert for partial success.

## Verification and open work

Run `make all` and `make check`. The Docker generator is pinned to v0.3.977 while the module uses v0.3.1001. Generation is reproducible here. Evaluate upgrading together separately. The old [search](../form/search_test.go) and [tabs](../component/tabs_test.go) smoke tests accepted any nonempty output. DM Review should look for assertions on the actual label, target or current link when these controls change. Retain pagination tests for unusual queries, escaping, callback ownership and bounded page windows.

Run `docker compose run --rm dev go test ./component -run '^$' -bench BenchmarkPaginationFiltered -benchmem -count 5`. With 50 pages, current page 25, repeated filters and a fragment, allocations per render fell from 335 to 255 and from 433 to 335 with callback attributes. Five-run median times were 15.59 to 10.96 µs and 38.18 to 15.29 µs respectively. Callback baseline timing varied. These are component renders, not application latency.

The local example passed Chromium and WebKit at 320 and 1280 CSS pixels, JavaScript on and off, with reduced motion, against each checkout's Live Wires and Baseplate styles separately. Checks cover keyboard submission, pending and failed GETs, retries, equal-count results, preserved selection, native pagination, long escaped text, 422 feedback, summary focus and correction. The demo validates a sample range only. Before v1, check real signed-in flows, full consumer builds, screen-reader speech, browser zoom in the Chat picker and host-specific history and cancellation under overlapping requests. No installation was changed.
