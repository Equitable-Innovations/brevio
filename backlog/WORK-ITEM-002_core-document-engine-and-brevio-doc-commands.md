# WORK-ITEM-002: Core Document Engine and `brevio doc` Commands

| Metadata | Value |
| :--- | :--- |
| **Work Item ID** | `WORK-ITEM-002` |
| **Status** | `DONE` |
| **Priority** | `P1 - High` |
| **Domain / Component** | `Core` |
| **Autonomy Tier** | `propose` |
| **Author** | @samsassin |
| **Assignee** | Unassigned |
| **Target Milestone** | `v0.1.0` |
| **Related Topic(s)** | None |
| **Target Build-Doc(s)** | [`build-docs/build-order.md`](../build-docs/build-order.md) (Phase 1), [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/docs/README.md`](../build-docs/docs/README.md), [`build-docs/document-types.md`](../build-docs/document-types.md), [`build-docs/metadata-elements.md`](../build-docs/metadata-elements.md), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md) |
| **Runtime Directory** | None |
| **Created Date** | 2026-12-03 |
| **Active Date** | 2026-12-03 |
| **Last Updated** | 2026-12-03 |

> A work item is the parent of all intent-driven SDLC documents. This file holds the intent. The runtime intent
> package (`00_intent_spec.html` through `07_review_findings.html`, sub-intents, and intent units) gets its initial
> content from this file.

---

## 1. Declared Intent

- **Desired outcome**: `brevio` can read any strict XHTML document and make sure that the document is well-formed and carries the seven baseline `<meta>` tags with valid values. An agent or a person can run `brevio doc query` to read only one fragment of an XHTML, JSON, or JSONL document. `brevio doc schema` prints the schema of each of the 46 document types. `brevio` can render the zero-build M3 base shell, and the result passes `brevio doc validate`. `brevio` can find its workspace root and load `.brevio/brevio.config.json`.
- **Affected users and systems**: Developers and LLM agents that read `brevio` documents. Every later domain (WTS, Work Items, MCP, Project Manager, Wiki, OpenAPI), because each one uses this engine.
- **Motivation**: This is Phase 1 of the build order. Every domain command reads, validates, or generates XHTML. The shared engine must exist before any domain writer exists, so that each domain uses one parser and one set of validation rules.

---

## 2. Context & Background

### 2.1 Problem Description
The binary has only `brevio init`. No code parses XHTML, reads the baseline metadata, or runs an XPath or jq query. No registry of document types exists. No code finds the workspace root from a subdirectory. Because of this, no domain command can start.

### 2.2 Background & Motivation
- [`build-docs/build-order.md`](../build-docs/build-order.md) Phase 1 lists the engine, the storage primitives, and the `brevio doc` commands. This work item covers Phase 1 except the atomic writes and the locks. No Phase 1 command writes a document, so those primitives go to a later work item.
- [`build-docs/cli/README.md`](../build-docs/cli/README.md) defines `brevio doc query`, `brevio doc validate`, `brevio doc schema`, the `--root` default (the nearest parent directory that holds `.brevio/`), and the exit codes.
- [`build-docs/docs/README.md`](../build-docs/docs/README.md) defines the seven universal baseline tags and the Universal Base Shell.
- [`build-docs/document-types.md`](../build-docs/document-types.md) lists the 46 document types.
- [`build-docs/metadata-elements.md`](../build-docs/metadata-elements.md) lists the tags and the enumerated values. Its section "Open Inconsistencies" lists seven conflicts that need a topic decision. For this reason, this work item validates only the baseline tags.

---

## 3. System Invariants

Conditions that must stay true before, during, and after convergence. If an invariant is true, its command exits with code `0`.

| ID | Class | Description | Command | Enforcement |
| :--- | :--- | :--- | :--- | :--- |
| `INV-001` | `must-preserve` | The Go code builds and passes `go vet`. | `go build ./... && go vet ./...` | `ci-gate` |
| `INV-002` | `security-boundary` | The CLI makes no network call. No Go file in the repository imports `net/http`, dials a socket, or calls `LoadURL`. | `! grep -r -e "net/http" -e "net\.Dial" -e "LoadURL" --include=*.go .` | `ci-gate` |
| `INV-003` | `must-preserve` | `brevio init` keeps its behavior and its tests pass. | `go test ./internal/initcmd/... ./internal/cli/...` | `ci-gate` |
| `INV-004` | `security-boundary` | The `brevio doc` commands only read. They write, change, or delete no file. | `go build -o bin/brevio ./cmd/brevio && ./bin/brevio doc validate --file internal/doc/testdata/valid.html && ./bin/brevio doc query --file internal/doc/testdata/valid.html --xpath "//title" && git diff --quiet && test -z "$(git status --porcelain --untracked-files=all -- internal)"` | `ci-gate` |
| `INV-005` | `do-not-touch` | This work item changes no file in `topics/`. | `git diff --quiet main -- topics` | `human-gate` |

<!-- Class: must-preserve | do-not-touch | performance-budget | security-boundary -->
<!-- Enforcement: advisory | build-gate | ci-gate | human-gate -->

---

## 4. Boundary Envelope

### In Scope
- [ ] Workspace root discovery. If `--root` is not given, `brevio` uses the nearest parent directory that holds `.brevio/`. If no such directory exists, a command that needs the workspace exits with code `2` and tells the user to run `brevio init`.
- [ ] A loader for `.brevio/brevio.config.json`. The loader accepts any JSON object and ignores unknown keys. A missing file, or a file that is not a JSON object, exits with code `3`.
- [ ] A strict XHTML parser and serializer. The parser rejects a document that is not well-formed XML or that does not use the namespace `http://www.w3.org/1999/xhtml`.
- [ ] A reader and a writer for the seven baseline `<meta>` tags that `docs/README.md` defines.
- [ ] A schema registry that holds the 46 document types from `document-types.md`. Each XHTML type carries the baseline rules: required tags, the `domain` values, the `status` enum, SemVer for `schema-version`, and ISO-8601 for `created-at` and `updated-at`.
- [ ] `brevio doc validate --file <path>`. It exits with code `0` for a valid document and with code `3` for an invalid document. The output names each problem.
- [ ] `brevio doc query --file <path> --xpath <expression>` for XHTML, and `brevio doc query --file <path> --jq <expression>` for JSON and JSONL.
- [ ] `brevio doc schema --type <doc-type>`. An unknown type exits with code `2`. The key of a type is its `doc-type` value. The 14 types with no `doc-type` use the kebab-case form of the type name as the key, for example `intent-ledger`.
- [ ] Two steps in `.github/workflows/ci.yml` that run the commands of `INV-002` and `INV-004`.
- [ ] The zero-build M3 Universal Base Shell as an embedded Go template. A rendered shell with the baseline tags passes `brevio doc validate`.
- [ ] The shell starts with `<!DOCTYPE html>` and has no XML declaration. It keeps the remote font and `@material/web` URLs from the specification.
- [ ] Go unit tests for each item, with fixtures under `testdata/`.

### Out of Scope
- A `doc-type` for the Traceability Matrix (type 40). Until a topic gives it one, `brevio doc validate` treats `traceability.html` as a document of an unregistered type.
- Atomic multi-file writes, file locks, and optimistic concurrency (exit code `6`). A later work item adds them with the first command that writes documents.
- Per-type tag rules beyond the baseline. They wait for a topic that resolves the "Open Inconsistencies" in `metadata-elements.md`.
- Domain-specific Static UI templates (Work Items, Project Manager, Wiki, OpenAPI).
- MCP tools (`brevio_query_doc`, `brevio_get_schema`, `brevio_validate_doc`). Phase 4 adds them.
- Any command that creates or changes a document.

### Constraints
- Follow the [programming guidelines](../build-docs/guidelines/README.md).
- Follow the [CLI specification](../build-docs/cli/README.md) for names, flags, output formats, and exit codes.
- Use `github.com/antchfx/xmlquery` for XPath 1.0 and `github.com/itchyny/gojq` for jq. Both are pure Go.
- The CLI works on local files only. No code path loads a URL. Only the browser loads the remote URLs in the base shell.
- An XPath name with no prefix matches the local name of an element in any namespace. For example, `/html/head` matches the XHTML elements.
- The `brevio doc` commands do not need a workspace. They work on any file that `--file` names.
- Keep the engine in internal service packages that the CLI calls, so that the MCP server in Phase 4 can call the same code.

---

## 5. Evidence Requirements

> [!NOTE]
> Each requirement is an observable outcome with a command that returns pass or fail. If every requirement passes, the intent settles. Otherwise, it does not settle.

| ID | Observable Outcome | Verification Command |
| :--- | :--- | :--- |
| `EV-001` | `brevio doc validate` exits with code `0` for a valid XHTML document. It exits with code `3` for a document with a missing baseline tag. It also exits with code `3` for a malformed document and for a bad `status` value. | `go build -o bin/brevio ./cmd/brevio && ./bin/brevio doc validate --file internal/doc/testdata/valid.html && for f in missing-doc-id malformed bad-status; do ./bin/brevio doc validate --file internal/doc/testdata/$f.html; test $? -eq 3 \|\| exit 1; done` |
| `EV-002` | `brevio doc query` prints only the requested fragment. An XPath query reads one `<meta>` value from an XHTML file. A jq query reads one field from each line of a JSONL file. | `./bin/brevio doc query --file internal/doc/testdata/valid.html --xpath "/html/head/meta[@name='status']/@content" --format text \| grep -qx completed && ./bin/brevio doc query --file backlog/backlog.jsonl --jq '.id' \| grep -q WORK-ITEM-001` |
| `EV-003` | `brevio doc schema` prints the schema of a known type as JSON, with the seven baseline tags. An unknown type exits with code `2`. | `./bin/brevio doc schema --type intent-spec --format json \| grep -q '"doc-id"' && { ./bin/brevio doc schema --type no-such-type; test $? -eq 2; }` |
| `EV-004` | All Go tests pass. The tests cover workspace discovery and the configuration loader. They also cover the meta tag round trip and the validation of a rendered base shell. | `go test ./...` |

---

## 6. Technical Approach & Design References

### 6.1 Architecture & References
- **Specifications**:
  - [`cli/README.md`](../build-docs/cli/README.md): document commands, global flags, and exit codes.
  - [`docs/README.md`](../build-docs/docs/README.md): baseline tags, Universal Base Shell, and XPath patterns.
  - [`document-types.md`](../build-docs/document-types.md): the 46 document types.
  - [`metadata-elements.md`](../build-docs/metadata-elements.md): enums and identifier patterns.
  - [`static-ui/README.md`](../build-docs/static-ui/README.md): the base shell.
- **Affected Packages / Files**:
  - `internal/workspace/`: root discovery and the configuration loader.
  - `internal/xhtml/`: parser, serializer, baseline meta tags, and the base shell template.
  - `internal/schema/`: the document type registry.
  - `internal/doc/`: the validate, query, and schema services, with `testdata/`.
  - `internal/cli/`: the `doc` command group.
  - `go.mod` and `go.sum`.
  - `.github/workflows/ci.yml`: the steps for `INV-002` and `INV-004`.
- **Data Models / Schemas**: The seven baseline `<meta>` tags, the 46 document types, the `status` and `domain` enums, the `brevio doc` command output in text and JSON, and `.brevio/brevio.config.json`.

### 6.2 Token Optimization & Performance
`brevio doc query` is the main token saver. An agent reads one subtree or one attribute and not the full document. `brevio doc validate` prints only the list of problems. `brevio doc schema` prints one type and not the full registry.

---

## 7. Candidate Sub-Intents

Verifiable milestones that give the initial content of `02_intent_decomposition.html`. List the dependencies between them.

- [ ] **SI-1**: Workspace root discovery and the configuration loader
  - Depends on: none
- [ ] **SI-2**: Strict XHTML parser, serializer, and baseline meta tag reader and writer
  - Depends on: none
- [ ] **SI-3**: Schema registry with the 46 document types and the baseline rules
  - Depends on: SI-2
- [ ] **SI-4**: `brevio doc validate` and `brevio doc schema`
  - Depends on: SI-3
- [ ] **SI-5**: `brevio doc query` with `--xpath` and `--jq`
  - Depends on: SI-2
- [ ] **SI-6**: M3 Universal Base Shell template, with a test that the rendered shell passes validation
  - Depends on: SI-2, SI-4

---

## 8. Definition of Done (DoD)

- [x] Every invariant holds (`INV-001` to `INV-005`).
- [x] Every evidence requirement passes (`EV-001` to `EV-004`).
- [x] Documentation is updated for the changes (`CLAUDE.md` lists the new packages and commands).
- [x] Pull request is reviewed, approved, and merged.
- [x] Status in this file is `DONE` and reflected in [`backlog.md`](backlog.md).

---

## 9. Dependencies & Blockers

- **Prerequisites**: [`WORK-ITEM-001`](WORK-ITEM-001_go-project-skeleton-and-brevio-init-command.md) (`DONE`).
- **Enables**: Phase 2 (`brevio wts`) and Phase 3 (`brevio work-item`). It also enables the Phase 4 MCP document tools and the work item for atomic writes and locks.
- **External Dependencies**: `github.com/antchfx/xmlquery`, `github.com/itchyny/gojq`, and the `cobra` library.

---

## 10. Open Questions

| Question | Status | Owner | Resolution |
| :--- | :--- | :--- | :--- |
| XHTML elements are in the default namespace `http://www.w3.org/1999/xhtml`. Must an XPath expression without a prefix, such as `/html/head`, match them? The specification examples use no prefix. | `resolved` | @samsassin | Yes. An unprefixed name matches the local name in any namespace. |
| The `static-ui/README.md` shell asks for a strict XML declaration, but the sample in `docs/README.md` starts with `<!DOCTYPE html>` and has no `<?xml ...?>` line. Which prolog does the base shell write? | `resolved` | @samsassin | `<!DOCTYPE html>` only. A later topic corrects the wording in `static-ui/README.md`. |
| The base shell loads fonts and `@material/web` from remote URLs in the browser. Phase 8 asks for offline use through `file://`. Does the shell keep the remote URLs for now? | `resolved` | @samsassin | Yes. Offline assets wait for Phase 8. |
| `github.com/antchfx/xmlquery` imports `net/http` for its `LoadURL` function. `INV-002` scans only the code of this repository. Is that enough, or must the binary contain no `net/http` code? | `resolved` | @samsassin | The repository scan is enough. If repository code calls `LoadURL`, `INV-002` also fails. |
| No command in this work item uses workspace discovery or the configuration loader, because the `doc` commands take `--file`. Does guideline 2 (YAGNI) mean that they move to the WTS work item, which is their first consumer? | `resolved` | @samsassin | No. They stay in this work item, as Phase 1 of the build order lists them. |
| In a pipe, the default format is `json`. The XPath part of `EV-002` then prints `{"match":"completed"}`, and `grep -qx completed` fails. How does `EV-002` get the plain value? | `resolved` | @samsassin | `EV-002` adds `--format text` to the XPath command. The JSON output stays as the CLI specification requires. |
| `brevio doc schema --type` takes a `doc-type`, but 14 of the 46 types have none. The Traceability Matrix is XHTML and has no `doc-type`. What key do these types use? | `resolved` | @samsassin | The kebab-case form of the type name, for example `intent-ledger`. A later topic gives the Traceability Matrix a `doc-type`. |
| `INV-002` and `INV-004` use `ci-gate`, but the CI workflow runs only build, vet, and test. Does this work item change `ci.yml`? | `resolved` | @samsassin | Yes. Two steps run the commands of `INV-002` and `INV-004`. |

---

## 11. Activity Log & Notes

- **2026-12-03** (@samsassin): Work item created and placed into `PLANNED`.
- **2026-12-03** (@samsassin): Scope set: Phase 1 without the atomic writes and locks. Baseline-only schema rules. XPath with `antchfx/xmlquery` and jq with `itchyny/gojq`. The M3 base shell is in scope.
- **2026-12-03** (@samsassin): Resolved the five open questions. XPath matches unprefixed local names. The shell writes `<!DOCTYPE html>` only and keeps the remote URLs. `INV-002` also bans `LoadURL`. Workspace discovery and the configuration loader stay in scope.
- **2026-12-03** (@samsassin): PLANNED -> READY. All invariants and evidence requirements have commands. All open questions are resolved.
- **2026-12-03** (@samsassin): Accepted the three concerns of the [implementation plan](../build-work/WORK-ITEM-002_implementation-plan.md). `EV-002` uses `--format text` for the XPath query. Types with no `doc-type` use kebab-case keys. The CI workflow runs `INV-002` and `INV-004`.
- **2026-12-03** (@samsassin): READY -> DONE. Override confirmed: skipped standard progression (`IN_PROGRESS` and `IN_REVIEW`). All five invariants and all four evidence requirements pass. `INV-005` was run on the merge commit `ec5b2d2`. PR #15 is merged, but it has no recorded GitHub review.
