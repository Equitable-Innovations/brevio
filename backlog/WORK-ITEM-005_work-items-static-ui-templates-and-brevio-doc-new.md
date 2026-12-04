# WORK-ITEM-005: Work Items Static UI Templates and `brevio doc new`

| Metadata | Value |
| :--- | :--- |
| **Work Item ID** | `WORK-ITEM-005` |
| **Status** | `READY` |
| **Priority** | `P1 - High` |
| **Domain / Component** | `Static UI` |
| **Autonomy Tier** | `propose` |
| **Author** | @samsassin |
| **Assignee** | Unassigned |
| **Target Milestone** | `v0.1.0` |
| **Related Topic(s)** | [`TOPIC-010`](../topics/TOPIC-010_brevio-doc-new-and-work-items-template-sections.md) |
| **Target Build-Doc(s)** | [`build-docs/build-order.md`](../build-docs/build-order.md) (Phase 3b), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md), [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md) |
| **Runtime Directory** | — |
| **Created Date** | 2026-12-04 |
| **Active Date** | 2026-12-04 |
| **Last Updated** | 2026-12-04 |

> A work item is the parent of all intent-driven SDLC documents. This file holds the intent. The runtime intent
> package (`00_intent_spec.html` through `07_review_findings.html`, sub-intents, and intent units) gets its initial
> content from this file.

---

## 1. Declared Intent

- **Desired outcome**: Every Work Items XHTML document renders in a browser as a styled Material Design 3 page and keeps the structure that agents query with XPath. Each of the 15 Work Items XHTML document types has one embedded template: the documents that `brevio` writes render through it, and `brevio doc new --type <doc-type> --file <path>` writes an empty, valid skeleton from it, so an agent starts each document it writes from the right sections and components.
- **Affected users and systems**: Developers and reviewers who read the intent package in a browser. LLM agents that write unit specifications, sub-intent specifications, summaries, and review findings. The writers of [`WORK-ITEM-004`](WORK-ITEM-004_intent-ledger-engine-and-brevio-work-item-commands.md) (`wts start`, `unit verify`, `sub-intent verify`, the intent summary, and the project-level documents), which switch from the bare base shell to the templates. Phase 4, whose MCP server can expose the same skeletons.
- **Motivation**: Phase 3 of the build order includes the Work Items Static UI templates. `WORK-ITEM-004` left them out to stay buildable. Without templates, the seeded documents have no M3 structure for a person to read, and agents invent the structure of the documents they write, so the XPath patterns of the specifications do not match.

---

## 2. Context & Background

### 2.1 Problem Description
`internal/xhtml/` holds only the universal base shell. No document type has a template with its sections and M3 components. The Static UI specification describes templates A to F for 12 Work Items documents, but not for `03_intent_verification.html`, `04_intent_summary.html`, and `05_intent_conversation_summary.html`. No command gives an agent a skeleton of a document type. The specification also requires offline viewing, XSD conformance, and views of JSON files (the ledger tree, the conversation transcript, and the telemetry dashboard) that a browser cannot load over `file://`.

### 2.2 Background & Motivation
- [`build-docs/build-order.md`](../build-docs/build-order.md) Phase 3 lists the Work Items M3 Static UI templates. This work item is Phase 3b.
- [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md) defines the base shell, the component catalog, templates A to G, and the rules.
- The Work Items document specifications in [`build-docs/docs/work-items/`](../build-docs/docs/work-items/README.md) define the section ids, the metadata tags, and the XPath patterns of each document. [`TOPIC-009`](../topics/TOPIC-009_intent-ledger-population-gates-and-mvp-cut.md) added the row formats of `sub-intent-table` and `unit-manifest-table`.
- [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) built the base shell, the baseline `<meta>` writer, and the read-only `brevio doc` commands.

---

## 3. System Invariants

Conditions that must stay true before, during, and after convergence. If an invariant is true, its command exits with code `0`.

| ID | Class | Description | Command | Enforcement |
| :--- | :--- | :--- | :--- | :--- |
| `INV-001` | `must-preserve` | The Go code builds and passes `go vet`. | `go build ./... && go vet ./...` | `ci-gate` |
| `INV-002` | `security-boundary` | The CLI makes no network call. No Go file in the repository imports `net/http`, dials a socket, or calls `LoadURL`. The CDN URLs in the templates are text that only a browser loads. | `! grep -r -e "net/http" -e "net\.Dial" -e "LoadURL" --include=*.go .` | `ci-gate` |
| `INV-003` | `must-preserve` | `brevio doc validate`, `query`, and `schema` still change no file. | `go build -o bin/brevio ./cmd/brevio && ./bin/brevio doc validate --file internal/doc/testdata/valid.html && ./bin/brevio doc query --file internal/doc/testdata/valid.html --xpath "//title" && ./bin/brevio doc schema --type intent-spec > /dev/null && git diff --quiet && test -z "$(git status --porcelain --untracked-files=all -- internal)"` | `ci-gate` |
| `INV-004` | `security-boundary` | `brevio doc new` writes only the file that `--file` names. All other files keep their content. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && echo keep > keep.txt && h() { find . -type f -not -name new.html -exec sha256sum {} + \| sort; } && h > ../before.txt && "$B" doc new --type intent-unit-spec --file new.html --doc-id probe && test -f new.html && h \| diff - ../before.txt` | `ci-gate` |
| `INV-005` | `do-not-touch` | This work item changes no file in `topics/` other than `TOPIC-010` and its row in `topic-registry.md`. It does not change the bootstrap script `backlog/scripts/`. | `git diff --quiet main -- topics backlog/scripts ':(exclude)topics/TOPIC-010_*.md' ':(exclude)topics/topic-registry.md'` | `human-gate` |

<!-- Class: must-preserve | do-not-touch | performance-budget | security-boundary -->
<!-- Enforcement: advisory | build-gate | ci-gate | human-gate -->

---

## 4. Boundary Envelope

### In Scope
- [x] `TOPIC-010` graduated into `build-docs/`. It specifies `brevio doc new` and the section ids of seven Work Items specifications.
- [ ] One embedded template for each of the 15 Work Items XHTML document types, built on the base shell of `internal/xhtml/`. Each template holds the section ids, the `<meta>` tags, the table ids, the `data-*` attributes, and the M3 components of its document specification and of the Static UI specification (templates A to F).
- [ ] A Go rendering API that fills a template from typed data, so that a writer never builds XHTML by string concatenation. Every rendered document is well-formed and escapes its text.
- [ ] The writers of `WORK-ITEM-004` render through the templates: `00_intent_spec.html`, `01_solution_strategy.html`, `02_intent_decomposition.html`, `verification.html`, `sub_intent_verification.html`, `04_intent_summary.html`, `review_policy.html`, and `lessons.html`.
- [ ] `brevio doc new --type <doc-type> --file <path> --doc-id <id> [--meta <name>=<value>]... [--force]`, as `TOPIC-010` decided. It writes an empty skeleton of a Work Items XHTML type: the baseline `<meta>` tags with their defaults and `--doc-id`, every domain tag of the type (empty unless `--meta` fills it), and every section with its id, heading, and empty structure. The skeleton passes `brevio doc validate`. It needs no workspace. An unknown or non-XHTML type, a missing parent directory, an unknown `--meta` name, or an existing file without `--force` exits with code `2` and writes nothing.
- [ ] The CI check of the `doc` commands changes: `doc validate`, `query`, and `schema` still change no file, and a new check proves that `doc new` writes only its target file.
- [ ] Go tests for each template: the skeleton is well-formed, passes the baseline rules, and holds every required section id and table id of its document specification.

### Out of Scope
- Offline viewing. The templates load Material Web and the fonts from the CDNs of the base shell. Phase 8 makes the UI work offline over `file://`.
- The ledger tree view, the conversation transcript viewer, and the telemetry dashboard (template G and the ledger view of template C). They read JSON, which a browser cannot load over `file://`. Phase 8 adds them.
- XSD files and XSD validation (Static UI rule 4). The Go tests check the structure.
- Templates for the Project Manager, Wiki, and OpenAPI domains. Phases 5 to 7 add them.
- Single-pane navigation across documents, themes, and interactive dialogs (Phase 8).
- The MCP tool for `doc new` (Phase 4).
- A change to the ledger, the WTS commands, or the work item commands other than the switch of their writers to the templates.

### Constraints
- Follow the [programming guidelines](../build-docs/guidelines/README.md).
- Follow the [CLI specification](../build-docs/cli/README.md) and the decisions of `TOPIC-010` for `brevio doc new`. A command that fails leaves every file unchanged.
- Follow the [Static UI specification](../build-docs/static-ui/README.md) for the base shell and the components, and the Work Items document specifications for the section ids and the XPath patterns.
- Every rendered document is strict XHTML and passes `brevio doc validate`.
- Embed the templates in the binary with `embed`. Build on `internal/xhtml/` and `internal/schema/`.
- The CLI makes no network call.

---

## 5. Evidence Requirements

> [!NOTE]
> Each requirement is an observable outcome with a command that returns pass or fail. If every requirement passes, the intent settles. Otherwise, it does not settle.

| ID | Observable Outcome | Verification Command |
| :--- | :--- | :--- |
| `EV-001` | `brevio doc new` writes a skeleton for each of the 15 Work Items XHTML types. Each skeleton passes `brevio doc validate` and carries its own `doc-type`. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && for t in intent-spec solution-strategy intent-decomposition intent-verification intent-summary intent-conversation-summary review-findings sub-intent-spec sub-intent-verification sub-intent-summary intent-unit-spec unit-verification unit-summary review-policy lessons-log; do "$B" doc new --type $t --file "$T/$t.html" --doc-id "probe-$t" && "$B" doc validate --file "$T/$t.html" && "$B" doc query --file "$T/$t.html" --xpath "string(//meta[@name='doc-type']/@content)" --format text \| grep -qx -- "$t" \|\| exit 1; done` |
| `EV-002` | `brevio doc new` exits with code `2` and writes nothing for an unknown type, a non-XHTML type, a missing parent directory, and an unknown `--meta` name. It refuses an existing file with exit code `2` and replaces it only with `--force`. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && { "$B" doc new --type no-such-type --file "$T/a.html" --doc-id x; test $? -eq 2; } && test ! -e "$T/a.html" && { "$B" doc new --type intent-ledger --file "$T/b.html" --doc-id x; test $? -eq 2; } && test ! -e "$T/b.html" && { "$B" doc new --type intent-spec --file "$T/no/dir/d.html" --doc-id x; test $? -eq 2; } && test ! -e "$T/no" && { "$B" doc new --type intent-spec --file "$T/e.html" --doc-id x --meta no-such-tag=1; test $? -eq 2; } && test ! -e "$T/e.html" && echo keep > "$T/c.html" && { "$B" doc new --type intent-spec --file "$T/c.html" --doc-id x; test $? -eq 2; } && grep -qx keep "$T/c.html" && "$B" doc new --type intent-spec --file "$T/c.html" --doc-id x --force && "$B" doc validate --file "$T/c.html"` |
| `EV-003` | The documents that `brevio wts start` seeds have the same section ids as the skeleton of their type. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Ui Probe" --domain CLI && sed -i s/TBD/true/ .brevio/wts/WORK-ITEM-001_ui-probe.md && "$B" wts edit --id 1 --status PLANNED && "$B" wts edit --id 1 --status READY && "$B" wts start --id 1 && D=$(ls -d .brevio/work_items/*_ui_probe) && for p in 00_intent_spec:intent-spec 01_solution_strategy:solution-strategy 02_intent_decomposition:intent-decomposition; do n=${p%%:*}; t=${p##*:}; "$B" doc new --type $t --file ../$t.html --doc-id probe && "$B" doc query --file "$D/$n.html" --xpath "//section/@id" --format text > ../seeded.txt && "$B" doc query --file ../$t.html --xpath "//section/@id" --format text > ../skeleton.txt && diff ../seeded.txt ../skeleton.txt \|\| exit 1; done` |
| `EV-004` | All Go tests pass. The tests cover each template (well-formed, baseline rules, required section ids and table ids), text escaping in the rendering API, `--meta`, and the `doc new` exit codes. | `go test ./...` |

---

## 6. Technical Approach & Design References

### 6.1 Architecture & References
- **Specifications**:
  - [`static-ui/README.md`](../build-docs/static-ui/README.md): base shell, components, templates A to F.
  - The 15 Work Items XHTML document specifications in [`docs/work-items/`](../build-docs/docs/work-items/README.md): section ids, `<meta>` tags, row formats, XPath patterns.
  - [`cli/README.md`](../build-docs/cli/README.md): the `doc` commands and the exit codes.
- **Affected Packages / Files**:
  - `internal/xhtml/`: the base shell, shared by every template.
  - A new templates package under `internal/` with the embedded Work Items templates and the rendering API, with `testdata/`.
  - `internal/workitem/` (from `WORK-ITEM-004`): its writers call the rendering API.
  - `internal/cli/doc.go`: `doc new`.
  - `internal/schema/`: the registry of the Work Items types, used to resolve `--type`.
  - `.github/workflows/ci.yml`: the changed `doc` check and the new `doc new` check.
- **Data Models / Schemas**: The section ids, table ids, and `data-*` attributes of each Work Items document. The baseline and Work Items `<meta>` tags.

### 6.2 Token Optimization & Performance
An agent starts a document from `brevio doc new` and does not read a specification to learn its structure. Every template uses the section ids and the `data-*` attributes of the XPath patterns, so an agent reads one section with `brevio doc query` and not the whole document.

---

## 7. Candidate Sub-Intents

Verifiable milestones that give the initial content of `02_intent_decomposition.html`. List the dependencies between them.

- [ ] **SI-1**: `TOPIC-010`: `brevio doc new` and the template sections of `03`, `04`, and `05`, graduated into `build-docs/`
  - Depends on: none
- [ ] **SI-2**: Template package and rendering API on the base shell, with the template tests
  - Depends on: none
- [ ] **SI-3**: Templates for the 15 Work Items XHTML types
  - Depends on: SI-1, SI-2
- [ ] **SI-4**: `brevio doc new` and the CI checks
  - Depends on: SI-1, SI-3
- [ ] **SI-5**: The `WORK-ITEM-004` writers render through the templates
  - Depends on: SI-3

---

## 8. Definition of Done (DoD)

- [ ] Every invariant holds (`INV-001` to `INV-005`).
- [ ] Every evidence requirement passes (`EV-001` to `EV-004`).
- [ ] Documentation is updated for the changes (`CLAUDE.md` lists the new package and `brevio doc new`).
- [ ] Pull request is reviewed, approved, and merged.
- [ ] Status in this file is `DONE` and reflected in [`backlog.md`](backlog.md).

---

## 9. Dependencies & Blockers

- **Prerequisites**: [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) (`DONE`). [`WORK-ITEM-004`](WORK-ITEM-004_intent-ledger-engine-and-brevio-work-item-commands.md) for SI-5 and `EV-003`. `TOPIC-010` must graduate before `READY`.
- **Enables**: Phase 4 (an MCP tool for skeletons), Phase 8 (offline viewing, the JSON views, and single-pane navigation).
- **External Dependencies**: Material Web (`@material/web`) and the Google Fonts, loaded by the browser from the CDNs. No Go dependency.

---

## 10. Open Questions

| Question | Status | Owner | Resolution |
| :--- | :--- | :--- | :--- |
| Does the UI work offline over `file://` in this work item? | `resolved` | @samsassin | No. The templates keep the CDN importmap. Phase 8 adds offline viewing. |
| How do the views of JSON files (ledger tree, transcript, telemetry) work? | `resolved` | @samsassin | They wait for Phase 8. |
| What is a template: the renderer of `brevio`'s own writers, or a skeleton for agents? | `resolved` | @samsassin | Both. The writers render through the templates, and `brevio doc new` writes a skeleton. |
| Does this work item add XSDs? | `resolved` | @samsassin | No. Go tests check the structure of each template. |
| Does the skeleton command print or write a file? | `resolved` | @samsassin | It writes a file: `brevio doc new --type <doc-type> --file <path>`. The `doc` group is then no longer read-only, and the CI check changes. |
| Does `doc new` refuse an existing file, and with which exit code? Does it need a workspace? | `resolved` | @samsassin | It refuses with exit code `2` unless `--force` is set, also over MCP. It needs no workspace, and the parent directory must exist (`TOPIC-010`). |
| What sections do the templates of `03_intent_verification.html`, `04_intent_summary.html`, and `05_intent_conversation_summary.html` hold? The Static UI specification has no template for them. Four more specifications (`sub_intent_spec.html`, `sub_intent_verification.html`, `sub_intent_summary.html`, unit `summary.html`) also name no section ids. | `resolved` | @samsassin | `TOPIC-010` Item 6 defines the section ids of all seven, and the Static UI specification gets entries for `03`, `04`, and `05`. |
| Does `doc query --format text` print one attribute value per line, as `EV-001` and `EV-003` assume? | `resolved` | @samsassin | Yes. Checked on 2026-12-04: `string(...)` prints the value, and `//meta/@name` prints one value per line. |

---

## 11. Activity Log & Notes

- **2026-12-04** (@samsassin): Work item created and placed into `PLANNED`. Split out of Phase 3 (`WORK-ITEM-004`). Offline viewing and the JSON views wait for Phase 8. No XSDs. `brevio doc new` writes skeletons. `TOPIC-010` specifies the command and the three missing templates.
- **2026-12-04** (@samsassin): Created [`TOPIC-010`](../topics/TOPIC-010_brevio-doc-new-and-work-items-template-sections.md) (`PROPOSED`). Found four more specifications without section ids.
- **2026-12-04** (@samsassin): `TOPIC-010` is `DECIDED`. Added `--doc-id` to every `doc new` call in `INV-004`, `EV-001`, and `EV-003`. `EV-002` now checks exit code `2` for each refusal and the `--force` replace.
- **2026-12-04** (@samsassin): `TOPIC-010` graduated into ten build-docs. Every invariant and evidence requirement has a command, and no question is open.
- **2026-12-04** (@samsassin): PLANNED -> READY. All five invariants and all four evidence requirements have commands. All open questions are resolved. SI-5 and `EV-003` need `WORK-ITEM-004`.
