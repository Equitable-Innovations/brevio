# TOPIC-010: `brevio doc new` and Work Items Template Sections

| Metadata | Value |
| :--- | :--- |
| **Topic ID** | `TOPIC-010` |
| **Status** | `GRADUATED` |
| **Facilitator** | @samsassin |
| **Participants** | @samsassin |
| **Created Date** | 2026-12-04 |
| **Last Updated** | 2026-12-04 |
| **Target Build-Docs** | `build-docs/cli/README.md`, `build-docs/commands.md`, `build-docs/static-ui/README.md`, `build-docs/docs/work-items/intent-verification.md`, `build-docs/docs/work-items/intent-summary.md`, `build-docs/docs/work-items/intent-conversation-summary.md`, `build-docs/docs/work-items/sub-intent-specification.md`, `build-docs/docs/work-items/sub-intent-verification.md`, `build-docs/docs/work-items/sub-intent-summary.md`, `build-docs/docs/work-items/unit-summary.md` |
| **Impacted Domains** | `CLI` \| `Static UI` \| `Work Items` |

---

## 1. Problem Statement & Context

### 1.1 Problem Description
[`WORK-ITEM-005`](../backlog/WORK-ITEM-005_work-items-static-ui-templates-and-brevio-doc-new.md) builds one M3 template for each of the 15 Work Items XHTML document types and the command `brevio doc new --type <doc-type> --file <path>`, which writes an empty skeleton of a type. The specifications leave these items open:

1. What `doc new` does when the target file exists.
2. Whether `doc new` needs a workspace, and what it does when the parent directory is missing.
3. Which values the skeleton writes into the seven baseline `<meta>` tags. `doc-id` must not be empty, and no rule names a default.
4. What the skeleton writes for the domain `<meta>` tags of a type (for example `intent-id`, `unit-id`, `parent-doc-id`).
5. How much content the skeleton holds inside each section.
6. The section ids of seven document specifications. `03_intent_verification.html`, `04_intent_summary.html`, `05_intent_conversation_summary.html`, `sub_intent_spec.html`, `sub_intent_verification.html`, `sub_intent_summary.html`, and `summary.html` (unit) list their sections by heading only. Their XPath patterns name a few ids, but most sections have none. The Static UI specification also has no template entry for the first three.
7. Which types `doc new` accepts.
8. What `doc new` prints.

### 1.2 Context & Trigger
`WORK-ITEM-005` is `PLANNED`. It cannot move to `READY` until this topic graduates. The owner already decided during the planning of `WORK-ITEM-005` that the command is `brevio doc new` and that it writes a file. The CLI specification describes the `doc` group as commands that "read and query documents, and make sure that documents are valid", and CI checks that the `doc` commands change no file. Both change with this topic.

---

## 2. Goals & Non-Goals

### Goals
- [ ] Goal 1: Define the flags, the exit codes, and the write rules of `brevio doc new`.
- [ ] Goal 2: Define the baseline and domain `<meta>` values of a skeleton.
- [ ] Goal 3: Define the content of a skeleton section.
- [ ] Goal 4: Define a section id for every section of the seven document specifications that name none, and the Static UI template entries of `03`, `04`, and `05`.
- [ ] Goal 5: Update the scope of the `doc` group in the CLI specification.

### Non-Goals
- Templates for the Project Manager, Wiki, and OpenAPI domains (Phases 5 to 7).
- The MCP tool for `doc new` (Phase 4).
- XSD files.
- The JSON views (ledger tree, transcript, telemetry) and offline viewing (Phase 8).

---

## 3. Token Optimization & Performance Impact

- **Context Window & Token Economics**: An agent gets the structure of a document from `doc new` and does not read the document specification. Fixed section ids let `brevio doc query` return one section. A skeleton without placeholder text keeps every later read small.
- **Speed & Latency**: `doc new` renders one embedded template and writes one file. No network, no workspace scan.

---

## 4. Proposed Options & Trade-Off Analysis

### Item 1: Existing target file

#### Option 1A: Refuse
- **Summary**: If the file exists, `doc new` exits with code `2` and changes nothing.
- **Pros**: An agent can never destroy a document it already wrote. Matches CLI rule 3.
- **Cons**: To start over, the caller deletes the file first.
- **Complexity**: Low.

#### Option 1B: Refuse unless `--force`
- **Summary**: As 1A, but `--force` replaces the file.
- **Pros**: One call to start over.
- **Cons**: An agent can pass `--force` and lose work. One more flag to test.
- **Complexity**: Low.

### Item 2: Workspace and parent directory

#### Option 2A: No workspace, parent must exist
- **Summary**: `doc new` needs no `.brevio/`, as the other `doc` commands. If the parent directory of `--file` is missing, it exits with code `2`.
- **Pros**: Works anywhere, for example in a test fixture directory. No hidden directory creation.
- **Cons**: The caller creates unit and sub-intent directories first.
- **Complexity**: Low.

#### Option 2B: No workspace, create parent directories
- **Summary**: As 2A, but `doc new` creates the missing parent directories.
- **Pros**: One call for a new unit directory.
- **Cons**: A typo in the path creates a stray directory tree.
- **Complexity**: Low.

#### Option 2C: Workspace required, path inside `.brevio/`
- **Summary**: `doc new` needs a workspace and refuses a path outside `.brevio/`.
- **Pros**: Documents land only where `brevio` expects them.
- **Cons**: Breaks use in fixtures and tests outside a workspace. The other `doc` commands need no workspace.
- **Complexity**: Low.

### Item 3: Baseline `<meta>` values

#### Option 3A: Defaults plus a required `--doc-id`
- **Summary**: `doc-type` is the type key, `schema-version` comes from the schema registry, `domain` is `work-items`, `status` is `pending`, and `created-at` and `updated-at` are the current UTC time. `--doc-id <id>` is required.
- **Pros**: Every skeleton passes `brevio doc validate`. The ID is a deliberate choice of the caller.
- **Cons**: The caller must know the ID convention of the type.
- **Complexity**: Low.

#### Option 3B: Defaults plus a generated `doc-id`
- **Summary**: As 3A, but `doc-id` defaults to `{doc-type}:{YYYYMMDDTHHMMSSZ}`. `--doc-id` overrides it.
- **Pros**: The shortest call works.
- **Cons**: A generated ID does not follow the ID patterns of the document specifications (for example `WI-20260830T170936Z:00:SPEC`), so the caller usually replaces it.
- **Complexity**: Low.

### Item 4: Domain `<meta>` tags

#### Option 4A: Empty tags plus `--meta name=value`
- **Summary**: The skeleton writes every domain tag of its type with `content=""`. The repeatable flag `--meta name=value` fills a tag. An unknown tag name exits with code `2`.
- **Pros**: The skeleton shows every tag the type needs. One flag for all types.
- **Cons**: Empty tags stay in the file until the caller fills them.
- **Complexity**: Low.

#### Option 4B: Leave domain tags out
- **Summary**: The skeleton holds only the baseline tags. The caller adds domain tags by hand.
- **Pros**: Smaller skeleton.
- **Cons**: The caller must read the specification to learn the tags, which defeats the purpose of the skeleton.
- **Complexity**: Low.

### Item 5: Section content

#### Option 5A: Headings and empty structures
- **Summary**: Each section holds its `id`, its heading, and its empty structure: a table with its `id` and header row, an empty `md-list`, or an empty card. No placeholder text, no comments.
- **Pros**: An agent fills known slots. No placeholder text to forget or to read back.
- **Cons**: The skeleton does not explain what goes in a section. The specification does.
- **Complexity**: Low.

#### Option 5B: Placeholder text
- **Summary**: As 5A, plus a one-line instruction in each section, for example `[State the milestone outcome.]`.
- **Pros**: The skeleton explains itself.
- **Cons**: An agent can leave placeholders in a finished document. Each placeholder costs tokens on every read.
- **Complexity**: Low.

### Item 6: Section ids of the seven specifications

#### Option 6A: Define every id now
- **Summary**: Give each `###` section of the seven specifications a section id. Keep every id that the XPath patterns already use. Add a `Section id:` line to each section, as the other Work Items specifications do. Add Static UI template entries for `03`, `04`, and `05`. Proposed ids (the table ids that the XPath patterns use stay inside their sections):

  | Document | Section ids |
  | :--- | :--- |
  | `03_intent_verification.html` | `verification-strategy`, `evidence-matrix` (`evidence-matrix-table`), `test-suites` (`e2e-command-suite`), `quality-gates` (`quality-gates-table`, `invariant-monitors-table`), `edge-case-verification`, `rollup-audit`, `manual-verification` (`manual-checks-table`), `remediation-verdict` |
  | `04_intent_summary.html` | `completion-verdict`, `evidence-traceability` (`evidence-traceability-table`), `sub-intent-rollup` (`sub-intent-rollup-table`), `deliverables`, `verification-audit`, `post-mortem`, `telemetry`, `pr-handoff-guide` (`pr-description-markdown`) |
  | `05_intent_conversation_summary.html` | `dialogue-synthesis` (`decisions-table`), `planning-telemetry`, `trajectory-analysis`, `conversational-friction`, `ai-component-improvements`, `execution-handoff` |
  | `sub_intent_spec.html` | `sub-intent-objective`, `sub-intent-constraints`, `referenced-patterns`, `unit-manifest` (`unit-manifest-table`), `hazard-matrix`, `sub-intent-verification-gate` |
  | `sub_intent_verification.html` | `verification-verdict`, `unit-rollup` (`unit-rollup-table`), `integration-commands`, `boundary-audit`, `edge-case-verification`, `remediation-log` |
  | `sub_intent_summary.html` | `milestone-outcome`, `unit-scorecard` (`unit-scorecard-table`), `file-touchpoints` (`sub-intent-file-touchpoints-table`), `gate-rollup`, `boundary-audit`, `hazard-review`, `telemetry` |
  | `summary.html` (unit) | `execution-outcome`, `file-manifest` (`file-diff-table`), `git-state`, `verification-rollup`, `boundary-compliance`, `edge-case-audit`, `telemetry` |

- **Pros**: Every template has a fixed, queryable structure. The specifications and the templates agree.
- **Cons**: Seven specifications change.
- **Complexity**: Medium.

#### Option 6B: Templates for the other eight types only
- **Summary**: `WORK-ITEM-005` builds templates only for the eight types whose specifications name every section id. The other seven wait for a later topic.
- **Pros**: No specification change now.
- **Cons**: `04_intent_summary.html`, `sub_intent_verification.html`, and `summary.html` are written by `brevio` or by agents in the MVP, so they stay without structure.
- **Complexity**: Low.

### Item 7: Accepted types

#### Option 7A: Work Items XHTML types only
- **Summary**: `--type` accepts the 15 Work Items XHTML types. Any other registered type (a JSON, JSONL, or diff type, or a type of another domain) exits with code `2` and names the accepted types. Phases 5 to 7 add their types.
- **Pros**: Only types with a template are accepted.
- **Cons**: None known.
- **Complexity**: Low.

### Item 8: Output

#### Option 8A: The written path and type
- **Summary**: With `--format json`, `doc new` prints `{"file": "<path>", "type": "<doc-type>", "doc_id": "<id>"}`. With `--format text`, it prints the path. `--quiet` prints nothing.
- **Pros**: Matches the output rules of the CLI.
- **Cons**: None known.
- **Complexity**: Low.

---

## 5. Open Questions & Spikes

- [x] **Q1**: Item 1: refuse (1A) or refuse unless `--force` (1B)? *(Owner: @samsassin)* Option 1B.
- [x] **Q2**: Item 2: parent must exist (2A), create parents (2B), or workspace required (2C)? *(Owner: @samsassin)* Option 2A.
- [x] **Q3**: Item 3: required `--doc-id` (3A) or a generated `doc-id` (3B)? *(Owner: @samsassin)* Option 3A.
- [x] **Q4**: Item 4: empty domain tags plus `--meta` (4A) or no domain tags (4B)? *(Owner: @samsassin)* Option 4A.
- [x] **Q5**: Item 5: empty structures (5A) or placeholder text (5B)? *(Owner: @samsassin)* Option 5A.
- [x] **Q6**: Item 6: define all ids now (6A) or defer seven types (6B)? If 6A, are the proposed ids right? *(Owner: @samsassin)* Option 6A with the proposed ids.
- [x] **Q7**: Items 7 and 8: accept the Work Items XHTML types only (7A), and print the path and type (8A)? *(Owner: @samsassin)* Options 7A and 8A.
- [x] **Q8**: May the Phase 4 MCP tool for `doc new` set `--force`? *(Owner: @samsassin)* Yes. The MCP tool takes a `force` input.

---

## 6. Discussion Log & Meeting Notes

- **2026-12-04** (@samsassin): Topic created during the planning of `WORK-ITEM-005`. The command name `brevio doc new` and the decision that it writes a file were made in that planning.
- **2026-12-04** (@samsassin): Decided all items: refuse an existing file unless `--force` (also over MCP), no workspace and an existing parent directory, a required `--doc-id`, empty domain tags with `--meta`, empty section structures, section ids for the seven specifications as proposed, Work Items XHTML types only, and output of the path, type, and ID. Status set to `DECIDED`.
- **2026-12-04** (@samsassin): Graduated into [`cli/README.md`](../build-docs/cli/README.md) (0.7.0), [`commands.md`](../build-docs/commands.md) (0.3.0), [`static-ui/README.md`](../build-docs/static-ui/README.md) (0.8.0), [`intent-verification.md`](../build-docs/docs/work-items/intent-verification.md) (1.3.0), [`intent-summary.md`](../build-docs/docs/work-items/intent-summary.md) (0.4.0), [`intent-conversation-summary.md`](../build-docs/docs/work-items/intent-conversation-summary.md) (1.3.0), [`sub-intent-specification.md`](../build-docs/docs/work-items/sub-intent-specification.md) (0.5.0), [`sub-intent-verification.md`](../build-docs/docs/work-items/sub-intent-verification.md) (0.3.0), [`sub-intent-summary.md`](../build-docs/docs/work-items/sub-intent-summary.md) (0.3.0), and [`unit-summary.md`](../build-docs/docs/work-items/unit-summary.md) (0.4.0). The MCP `force` input is recorded in the CLI specification until Phase 4 defines the tool. Status set to `GRADUATED`.

---

## 7. Decision & Rationale
*(When you change the status to `DECIDED`, complete this section.)*

- **Decision**:
  - Command: `brevio doc new --type <doc-type> --file <path> --doc-id <id> [--meta <name>=<value>]... [--force]`.
  - Item 1 is Option 1B. If the file exists, `doc new` exits with code `2` and changes nothing, unless the caller sets `--force`, which replaces the file. The Phase 4 MCP tool takes a `force` input.
  - Item 2 is Option 2A. `doc new` needs no workspace. If the parent directory of `--file` is missing, it exits with code `2`. The write is atomic.
  - Item 3 is Option 3A. `--doc-id` is required. `doc-type` is the type key, `schema-version` comes from the schema registry, `domain` is `work-items`, `status` is `pending`, and `created-at` and `updated-at` are the current UTC time.
  - Item 4 is Option 4A. The skeleton writes every domain tag of its type with `content=""`. The repeatable `--meta <name>=<value>` fills a tag. A name that is not a domain tag of the type exits with code `2`.
  - Item 5 is Option 5A. Each section holds its `id`, its heading, and its empty structure (a table with its `id` and header row, an empty `md-list`, or an empty card). No placeholder text and no comments.
  - Item 6 is Option 6A with the section ids of the Item 6 table. The seven specifications get `Section id:` lines. The Static UI specification gets template entries for `03_intent_verification.html`, `04_intent_summary.html`, and `05_intent_conversation_summary.html`.
  - Item 7 is Option 7A. `--type` accepts the 15 Work Items XHTML types. Any other type exits with code `2` and names the accepted types.
  - Item 8 is Option 8A. `--format json` prints `{"file": ..., "type": ..., "doc_id": ...}`. `--format text` prints the path. `--quiet` prints nothing.
  - The `doc` group of the CLI specification covers commands that read, query, and validate documents, and `doc new`, which writes a skeleton.
- **Core Rationale**: Every skeleton passes `brevio doc validate` and shows every section and tag of its type, so an agent does not read the specification to start a document. Fixed section ids keep the templates, the specifications, and the XPath patterns in agreement. The command works outside a workspace, so tests and fixtures use it. An existing file is safe by default.
- **Accepted Trade-offs**: An agent can pass `--force`, also over MCP, and replace a document. The caller creates parent directories and chooses each `doc-id`. Empty domain tags stay in a file until the caller fills them. Seven specifications change.
- **Decision Date**: 2026-12-04
- **Sign-off**: @samsassin

---

## 8. Build-Docs Conversion Plan
*(Complete this section during the transition from `DECIDED` to `GRADUATED`.)*

### 8.1 Target Build-Docs Destinations
- [x] Destination: `build-docs/cli/README.md` (scope of the `doc` group, `doc new`, revisions)
- [x] Destination: `build-docs/commands.md` (command index)
- [x] Destination: `build-docs/static-ui/README.md` (template entries for `03`, `04`, and `05`, skeleton rules)
- [x] Destination: the seven Work Items document specifications (section ids)

### 8.2 Specification Authoring Checklist
- [x] Drafted normative, prescriptive technical specifications.
- [x] Made sure that the content follows the rules in [`build-docs/README.md`](../build-docs/README.md):
  - [x] Content shows the current state of the design.
  - [x] Content contains no references to past decisions, debate, or rejected alternatives (those stay here in this topic).
- [x] Added an entry to the `## Revisions` table in the target build-doc. The entry references this `TOPIC-###`.
- [x] Updated status in this topic to `GRADUATED`.
- [x] Updated Topic Registry table in [`topic-registry.md`](topic-registry.md).
