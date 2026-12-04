# WORK-ITEM-004: Intent Ledger Engine and `brevio work-item` Commands

| Metadata | Value |
| :--- | :--- |
| **Work Item ID** | `WORK-ITEM-004` |
| **Status** | `READY` |
| **Priority** | `P1 - High` |
| **Domain / Component** | `Work Items` |
| **Autonomy Tier** | `propose` |
| **Author** | @samsassin |
| **Assignee** | Unassigned |
| **Target Milestone** | `v0.1.0` |
| **Related Topic(s)** | [`TOPIC-009`](../topics/TOPIC-009_intent-ledger-population-gates-and-mvp-cut.md) |
| **Target Build-Doc(s)** | [`build-docs/build-order.md`](../build-docs/build-order.md) (Phase 3), [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md), [`build-docs/docs/work-items/intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md) |
| **Runtime Directory** | — |
| **Created Date** | 2026-12-04 |
| **Active Date** | 2026-12-04 |
| **Last Updated** | 2026-12-04 |

> A work item is the parent of all intent-driven SDLC documents. This file holds the intent. The runtime intent
> package (`00_intent_spec.html` through `07_review_findings.html`, sub-intents, and intent units) gets its initial
> content from this file.

---

## 1. Declared Intent

- **Desired outcome**: `brevio` runs an intent-driven workflow from a `READY` work item to `verified` units. `brevio wts start` turns a work item into a runtime intent package under `.brevio/work_items/`. The intent ledger (`03_intent_ledger.json`) holds the state of the intent, its sub-intents, and its units. Only `brevio` commands change the ledger. The commands apply the convergence state machine, the guards, the holds, the retry budget, and the separation of duties. Every ledger write is atomic, takes the ledger lock, and checks `ledgerVersion`, so that a failed or concurrent command leaves every file unchanged. `brevio work-item hooks install` gives the project the `build-gate` hooks that block edits to protected paths and locked test files.
- **Affected users and systems**: Developers and LLM agents that run intent-driven work with `brevio`. Worker agents, which read a unit slice and report results through `brevio work-item`. Human approvers, who record the planning gates. Phase 4 (the MCP Work Item tools and `brevio_wts_start`), which reuses the service code. The follow-up Static UI work item, which renders the documents that this work item writes.
- **Motivation**: This is Phase 3 of the build order. It is the core of the self-hosting MVP. WTS can track work items, but nothing can run one. Without the ledger and the `work-item` commands, an agent has no controlled way to claim, verify, and complete a unit, and Phase 4 has no service to expose over MCP.

---

## 2. Context & Background

### 2.1 Problem Description
A work item in `.brevio/wts/` has no runtime package. `brevio wts start` is specified but not built. No code reads or writes `03_intent_ledger.json`. The `brevio work-item` commands do not exist. The specifications also have a gap: no command adds sub-intents and units to the ledger, and no command records the planning gates (`intent-acceptance`, `strategy-acceptance`, `plan-review`, `plan-acceptance`, `feasibility`). Without these commands the intent never leaves `declared` or `formulating`, and `unit start` can never succeed. The ledger specification (917 lines) is also larger than the MVP needs (see the `2026-09-06` entry in [`thought-stream.md`](../topics/thought-stream.md)).

### 2.2 Background & Motivation
- [`build-docs/build-order.md`](../build-docs/build-order.md) Phase 3 lists the seeding, the ledger state machine, the `work-item` commands, `hooks install`, and the Static UI templates. This work item covers all of Phase 3 except the Static UI templates.
- [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md) defines the hierarchy, the directory layout, the light path, the convergence states, the autonomy tiers, the separation of duties, and the `build-gate` hooks.
- [`build-docs/docs/work-items/intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md) defines the ledger schema, the transition guards, the holds, the retry budget, the slice, the ledger lock, and `ledgerVersion`.
- [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) defines how `brevio wts start` maps the work item sections into the intent package.
- [`build-docs/cli/README.md`](../build-docs/cli/README.md) defines the `brevio work-item` commands and the exit codes.
- [`WORK-ITEM-003`](WORK-ITEM-003_work-tracking-system-and-brevio-wts-commands.md) built the atomic multi-file write, the lock pattern, the `sh -c` gate runner, and the WTS service that this work item reuses.

---

## 3. System Invariants

Conditions that must stay true before, during, and after convergence. If an invariant is true, its command exits with code `0`.

| ID | Class | Description | Command | Enforcement |
| :--- | :--- | :--- | :--- | :--- |
| `INV-001` | `must-preserve` | The Go code builds and passes `go vet`. | `go build ./... && go vet ./...` | `ci-gate` |
| `INV-002` | `security-boundary` | The CLI makes no network call. No Go file in the repository imports `net/http`, dials a socket, or calls `LoadURL`. | `! grep -r -e "net/http" -e "net\.Dial" -e "LoadURL" --include=*.go .` | `ci-gate` |
| `INV-003` | `must-preserve` | `brevio init`, the `brevio doc` commands, and the existing `brevio wts` commands keep their behavior. Their tests pass, and `wts add`, `edit`, and `generate` still write only inside `.brevio/wts/`. | `go test ./internal/initcmd/... ./internal/doc/... ./internal/xhtml/... ./internal/schema/... ./internal/workspace/... ./internal/storage/... ./internal/wts/... && B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && echo keep > keep.txt && h() { find . -type f -not -path './.brevio/wts/*' -exec sha256sum {} + \| sort; } && h > ../before.txt && "$B" wts add --title "Scope Probe" --domain CLI && "$B" wts edit --id 1 --priority P1 && "$B" wts generate && h \| diff - ../before.txt` | `ci-gate` |
| `INV-004` | `security-boundary` | `brevio wts start` writes only inside `.brevio/wts/` and `.brevio/work_items/`. All other files in the workspace keep their content. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && echo keep > keep.txt && "$B" wts add --title "Start Probe" --domain CLI && sed -i s/TBD/true/ .brevio/wts/WORK-ITEM-001_start-probe.md && "$B" wts edit --id 1 --status PLANNED && "$B" wts edit --id 1 --status READY && h() { find . -type f -not -path './.brevio/wts/*' -not -path './.brevio/work_items/*' -exec sha256sum {} + \| sort; } && h > ../before.txt && "$B" wts start --id 1 && h \| diff - ../before.txt` | `ci-gate` |
| `INV-005` | `do-not-touch` | This work item changes no file in `topics/` other than `TOPIC-009`, its row in `topic-registry.md`, and the ledger entry in `thought-stream.md`. It does not change the bootstrap script `backlog/scripts/`. | `git diff --quiet main -- topics backlog/scripts ':(exclude)topics/TOPIC-009_*.md' ':(exclude)topics/topic-registry.md' ':(exclude)topics/thought-stream.md'` | `human-gate` |

<!-- Class: must-preserve | do-not-touch | performance-budget | security-boundary -->
<!-- Enforcement: advisory | build-gate | ci-gate | human-gate -->

---

## 4. Boundary Envelope

### In Scope
- [x] `TOPIC-009` graduated into `build-docs/`.
- [ ] The ledger store `03_intent_ledger.json` with the schema of the ledger specification, without `originRef`, `externalRef`, and `invariantsHash`. Every write is atomic, takes `.brevio/work_items/{id}/.ledger.lock` (the WTS lock policy), and increments `ledgerVersion`. A version mismatch or a held lock exits with code `6` after the retries.
- [ ] Every `brevio work-item` command takes `--work-item <N>` and finds the ledger through the `Runtime Directory` row.
- [ ] The runtime directory `{YYYYMMDDTHHMMSSZ}_{slug}`, with the hyphens of the WTS slug turned into underscores.
- [ ] `brevio work-item ledger sync`. It adds the sub-intents from `02_intent_decomposition.html` and the units from the `unit-manifest-table` of each `sub_intent_spec.html` (light layout: from `02_intent_decomposition.html`). It runs only while the intent is `formulating`. After `plan-acceptance` passes, it exits with code `4`. A malformed row fails the sync and names the row.
- [ ] `brevio work-item gate record` for the six gates (`intent-acceptance`, `strategy-acceptance`, `plan-review`, `plan-acceptance`, `feasibility`, `release-authorization`), with the approver and the timestamp. A `human` gate needs `--human-approve`, which the MCP path never sets. `brevio` computes the `feasibility` verdict itself (acyclic `dependsOn` graph, every `EV-###` has a unit, every unit has a `targetScope`).
- [ ] Parallel execution: `executionMode`, `executionWave`, and the disjoint scope rule with synthetic dependencies. `unit start` allows concurrent units only when their `targetScope` values do not overlap.
- [ ] `brevio work-item sub-intent verify`. It runs the integration commands of the sub-intent with `sh -c`, writes `sub_intent_verification.html`, and moves the sub-intent to `verified` on a pass with every unit `verified`. The intent moves to `verified` automatically when every sub-intent is `verified`, and to `settled` only through `release-authorization`.
- [ ] The stored `metricsRollup`, `costUsd`, and `assignedAgent`.
- [ ] The generation of `04_intent_summary.html` when every unit and sub-intent is `verified`.
- [ ] `brevio wts start --id <N>`. The work item must be `READY`. In one atomic write, the command seeds the runtime intent package, sets the `Runtime Directory` row, and moves the work item to `IN_PROGRESS`. It maps the work item sections as the WTS specification defines (`00_intent_spec.html`, `01_solution_strategy.html`, `02_intent_decomposition.html`, and the ledger). One milestone in Section 7 selects the light layout. A second `start` on the same work item exits with code `4` and changes nothing.
- [ ] The project-level `review_policy.html` and `lessons.html` in `.brevio/work_items/`. `brevio wts start` creates them from embedded templates if they do not exist. It never overwrites them.
- [ ] Every XHTML document that this work item writes passes `brevio doc validate`.
- [ ] The convergence state machine for the intent, the sub-intents, and the units, with the transition guards of the ledger specification. A failed guard exits with code `4` and changes nothing.
- [ ] The holds (`upstream_failed`, `retry_budget_exceeded`, `gate_failed`, `manual`) and the retry budget (default 3).
- [ ] Separation of duties. `unit start --writer <id>` records the writer and `unit complete --approver <id>` records the approver. If they are the same, the transition to `verified` fails with exit code `4`.
- [ ] `brevio work-item unit start`. It moves a unit to `converging` only if every `dependsOn` unit is `verified` and no hold is present.
- [ ] `brevio work-item unit verify`. It reads the verification command from `intent_unit_spec.html`, runs it with `sh -c` from the workspace root (the runner of the WTS `DONE` gate), and writes the literal output, the exit code, and the verdict into `verification.html`.
- [ ] `brevio work-item unit complete`. It records the verdict and the metrics. A `fail` verdict returns the unit to remediation and raises `retries`. A diff path outside `targetScope` moves the unit to `drift_detected`.
- [ ] `brevio work-item ledger slice`. It prints the context slice of one unit and not the full ledger.
- [ ] `brevio work-item hooks install`. It merges the Claude Code `build-gate` hook entries (protected paths, locked test files) into `.claude/settings.json` and keeps every other key. A second run gives the same bytes. This is the only command of this work item that writes outside `.brevio/`.
- [ ] A work item service package that the CLI calls, so that the Phase 4 MCP server can call the same code.
- [ ] Go unit tests for each item, with fixtures under `testdata/`.

### Out of Scope
- The Work Items M3 Static UI templates (intent, strategy, decomposition, sub-intent, unit, review findings, and lessons). [`WORK-ITEM-005`](WORK-ITEM-005_work-items-static-ui-templates-and-brevio-doc-new.md) adds them. The ledger, conversation, and metrics views wait for Phase 8. The documents of this work item use the existing M3 base shell from `internal/xhtml/`.
- The MCP Work Item tools, `brevio_wts_start`, and `brevio assets install`. Phase 4 adds them.
- The propagation of ledger holds to the WTS `BLOCKED` status and to the milestone Convergence gates. Phase 5 adds it.
- The migration of this repository from `backlog/` to `.brevio/wts/`.
- Agent dispatch, model routing, conversation capture (`conversation.jsonl`), and the creation and merge of git worktrees. The orchestrator does these. The commands record only the metrics and the agent fields that they receive.
- `originRef`, `externalRef`, and `invariantsHash` in the ledger.
- A change to `brevio init` or to the existing `brevio doc` and `brevio wts` commands, other than the new `start` command.

### Constraints
- Follow the [programming guidelines](../build-docs/guidelines/README.md).
- Follow the [CLI specification](../build-docs/cli/README.md) for names, flags, output formats, and exit codes. A command that fails leaves every file unchanged.
- Follow the ledger and Work Items specifications as `TOPIC-009` leaves them.
- Reuse `internal/storage/` for atomic writes and locks, `internal/xhtml/` for the documents, `internal/workspace/` for the workspace root, and the `sh -c` runner of `internal/wts/`.
- A worker agent never edits `03_intent_ledger.json` directly. Every change goes through a `brevio` command.
- No command lets an agent approve a `human` gate.
- The CLI makes no network call.

---

## 5. Evidence Requirements

> [!NOTE]
> Each requirement is an observable outcome with a command that returns pass or fail. If every requirement passes, the intent settles. Otherwise, it does not settle.

| ID | Observable Outcome | Verification Command |
| :--- | :--- | :--- |
| `EV-001` | `brevio wts start` on a `READY` work item seeds a package whose XHTML documents pass `brevio doc validate`, writes the ledger and both project-level documents, and moves the work item to `IN_PROGRESS`. `brevio wts check` then finds no drift. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Seed Probe" --domain CLI && sed -i s/TBD/true/ .brevio/wts/WORK-ITEM-001_seed-probe.md && "$B" wts edit --id 1 --status PLANNED && "$B" wts edit --id 1 --status READY && "$B" wts start --id 1 && D=$(ls -d .brevio/work_items/*seed*) && for f in 00_intent_spec 01_solution_strategy 02_intent_decomposition; do "$B" doc validate --file "$D/$f.html" \|\| exit 1; done && test -f "$D/03_intent_ledger.json" && test -f .brevio/work_items/review_policy.html && test -f .brevio/work_items/lessons.html && "$B" wts list --id 1 \| grep -q '"status":"IN_PROGRESS"' && "$B" wts check` |
| `EV-002` | A second `brevio wts start` on the same work item exits with code `4` and changes no file. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Twice Probe" --domain CLI && sed -i s/TBD/true/ .brevio/wts/WORK-ITEM-001_twice-probe.md && "$B" wts edit --id 1 --status PLANNED && "$B" wts edit --id 1 --status READY && "$B" wts start --id 1 && find .brevio -type f -exec sha256sum {} + \| sort > ../before.txt && { "$B" wts start --id 1; test $? -eq 4; } && find .brevio -type f -exec sha256sum {} + \| sort \| diff - ../before.txt` |
| `EV-003` | An end-to-end run works: after `gate record` for the planning gates and `ledger sync`, `unit start`, `unit verify`, and `unit complete --verdict pass` move a unit to `verified`, `sub-intent verify` moves the sub-intent, and the intent rolls up to `verified`. A `unit start` on a unit with an unverified dependency exits with code `4`. | `B=$PWD/bin/brevio && X=$PWD/internal/workitem/testdata/e2e && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Flow Probe" --domain CLI && sed -i s/TBD/true/ .brevio/wts/WORK-ITEM-001_flow-probe.md && "$B" wts edit --id 1 --status PLANNED && "$B" wts edit --id 1 --status READY && "$B" wts start --id 1 && D=$(ls -d .brevio/work_items/*_flow_probe) && G() { "$B" work-item gate record --work-item 1 "$@"; } && U() { "$B" work-item unit "$@" --work-item 1; } && G --gate intent-acceptance --verdict pass --approver po --human-approve && G --gate strategy-acceptance --verdict pass --approver po --human-approve && cp -r "$X"/. "$D"/ && "$B" work-item ledger sync --work-item 1 && G --gate plan-review --verdict pass --approver reviewer && G --gate plan-acceptance --verdict pass --approver eng --human-approve && G --gate feasibility && { U start --unit-id unit_002_second --writer agent:w; test $? -eq 4; } && for u in unit_001_first unit_002_second; do U start --unit-id $u --writer agent:w && U verify --unit-id $u && U complete --unit-id $u --verdict pass --approver eng --exit-code 0 --tokens 1 --duration-ms 1 \|\| exit 1; done && "$B" work-item sub-intent verify --work-item 1 --sub-intent sub_intent_01_flow && "$B" doc query --file "$D/03_intent_ledger.json" --jq .state \| grep -qw verified` |
| `EV-004` | `brevio work-item hooks install` adds the hook entries to `.claude/settings.json`, keeps the other keys, and a second run gives the same bytes. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && mkdir .claude && echo '{"model":"keep"}' > .claude/settings.json && "$B" work-item hooks install && grep -q '"model"' .claude/settings.json && grep -q '"hooks"' .claude/settings.json && cp .claude/settings.json ../first.json && "$B" work-item hooks install && cmp ../first.json .claude/settings.json` |
| `EV-005` | All Go tests pass. The tests cover each transition guard, the holds, the retry budget and `retry_budget_exceeded`, the writer and approver check, the `human` gate flag, the ledger lock conflict and the `ledgerVersion` mismatch with exit code `6`, the light layout, the `targetScope` drift check, the computed `feasibility` gate, a malformed manifest row in `ledger sync`, the execution waves, the disjoint scope rule, and the `metricsRollup`. | `go test ./...` |

---

## 6. Technical Approach & Design References

### 6.1 Architecture & References
- **Specifications**:
  - [`docs/work-items/README.md`](../build-docs/docs/work-items/README.md): hierarchy, layout, light path, states, autonomy tiers, separation of duties, hooks.
  - [`docs/work-items/intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md): schema, guards, holds, slice, lock, `ledgerVersion`.
  - [`project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md): the `wts start` section mapping.
  - [`cli/README.md`](../build-docs/cli/README.md): the `work-item` commands and the exit codes.
  - The Tier 1, Tier 2, and Tier 3 document specifications in [`docs/work-items/`](../build-docs/docs/work-items/README.md) for the seeded documents.
- **Affected Packages / Files**:
  - A new work item service package `internal/workitem/` for the ledger, the state machine, the seeding, and the slice, with `testdata/` (including the `EV-003` fixture `testdata/e2e/`).
  - `internal/wts/`: the `start` service, which calls the seeding code and updates the record and the work item file.
  - `internal/cli/`: the `work-item` command group and `wts start`.
  - `internal/schema/`: the Work Items document types, if the seeded documents need changes to their entries.
  - `.github/workflows/ci.yml`: a scope check for `brevio wts start`.
- **Data Models / Schemas**: `03_intent_ledger.json` as `TOPIC-009` leaves it. The baseline and Work Items `<meta>` tags of the seeded XHTML documents. The unit context slice. The Claude Code hook entries in `.claude/settings.json`.

### 6.2 Token Optimization & Performance
A worker agent reads one unit through `brevio work-item ledger slice` and never the full ledger. The seeded XHTML documents carry the baseline and domain `<meta>` tags, so an agent reads a section with `brevio doc query --xpath` and not the full document. The `work-item` commands print only the changed state.

---

## 7. Candidate Sub-Intents

Verifiable milestones that give the initial content of `02_intent_decomposition.html`. List the dependencies between them.

- [ ] **SI-1**: `TOPIC-009`: ledger spec review, the commands that add sub-intents and units, gate recording, and graduation into `build-docs/`
  - Depends on: none
- [ ] **SI-2**: Ledger store with the trimmed schema, the ledger lock, `ledgerVersion`, and atomic writes
  - Depends on: SI-1
- [ ] **SI-3**: `brevio wts start` seeding, the light layout, and the project-level documents
  - Depends on: SI-2
- [ ] **SI-4**: State machine, guards, gate recording, holds, retry budget, and separation of duties
  - Depends on: SI-2
- [ ] **SI-5**: `ledger sync`, the `brevio work-item` unit commands, and `ledger slice`
  - Depends on: SI-3, SI-4
- [ ] **SI-6**: `brevio work-item hooks install`
  - Depends on: SI-1
- [ ] **SI-7**: Parallel execution waves and the disjoint scope rule
  - Depends on: SI-5
- [ ] **SI-8**: `sub-intent verify`, the intent rollup, the stored `metricsRollup`, and `04_intent_summary.html`
  - Depends on: SI-5

---

## 8. Definition of Done (DoD)

- [ ] Every invariant holds (`INV-001` to `INV-005`).
- [ ] Every evidence requirement passes (`EV-001` to `EV-005`).
- [ ] Documentation is updated for the changes (`CLAUDE.md` lists the new packages and commands, and `build-order.md` shows the Static UI split).
- [ ] Pull request is reviewed, approved, and merged.
- [ ] Status in this file is `DONE` and reflected in [`backlog.md`](backlog.md).

---

## 9. Dependencies & Blockers

- **Prerequisites**: [`WORK-ITEM-001`](WORK-ITEM-001_go-project-skeleton-and-brevio-init-command.md) (`DONE`), [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) (`DONE`), [`WORK-ITEM-003`](WORK-ITEM-003_work-tracking-system-and-brevio-wts-commands.md). `TOPIC-009` must graduate before `READY`.
- **Enables**: [`WORK-ITEM-005`](WORK-ITEM-005_work-items-static-ui-templates-and-brevio-doc-new.md) (Work Items Static UI templates). Phase 4 (the MCP Work Item tools, `brevio_wts_start`, and the MVP launch cut). Phase 5 (hold propagation to WTS and the milestone gates).
- **External Dependencies**: The `cobra` library. A POSIX `sh` on the `PATH` for `unit verify`. Claude Code, which reads the hooks in `.claude/settings.json`.

---

## 10. Open Questions

| Question | Status | Owner | Resolution |
| :--- | :--- | :--- | :--- |
| Does this work item include the Static UI templates of Phase 3? | `resolved` | @samsassin | No. A separate work item adds them after this one. |
| How do sub-intents and units get into the ledger, and how are the planning gates recorded? | `resolved` | @samsassin | `TOPIC-009` specifies the commands. It graduates before `READY`. |
| Does this work item build the ledger specification as written? | `resolved` | @samsassin | No. `TOPIC-009` reviews it and cuts it to the MVP. |
| Where does `hooks install` write? | `resolved` | @samsassin | It merges the entries into `.claude/settings.json` and keeps the other keys. |
| What does `wts start` require, and what does it do to the status? | `resolved` | @samsassin | It needs `READY` and moves the work item to `IN_PROGRESS` in the same atomic write. A second start exits with code `4`. |
| Which command does `unit verify` run? | `resolved` | @samsassin | The verification command from `intent_unit_spec.html`, with `sh -c` from the workspace root. |
| Does `wts start` create `review_policy.html` and `lessons.html`? | `resolved` | @samsassin | Yes, if they do not exist. It never overwrites them. |
| A unit ID such as `unit_003_password_hasher` is unique only inside one work item. How does `--unit-id` find the ledger: a `--work-item` flag, a search of all packages, or a globally unique ID? | `resolved` | @samsassin | A required `--work-item <N>` flag (`TOPIC-009`). |
| Where do the writer and approver identities come from: flags, the git user, or the configuration? | `resolved` | @samsassin | Flags: `unit start --writer`, `unit complete --approver` (`TOPIC-009`). |
| The runtime directory name is `{YYYYMMDDTHHMMSSZ}_{slug}`. The naming rule says kebab-case, but the examples use underscores. Which is right? | `resolved` | @samsassin | Underscores (`TOPIC-009`). |
| Does the ledger lock use the WTS retry policy (three retries, first wait 100 ms) and the same stale lock rule? | `resolved` | @samsassin | Yes, and `ledgerVersion` stays (`TOPIC-009`). |
| Does this work item generate `04_intent_summary.html` when every unit is `verified`, or does that wait? | `resolved` | @samsassin | It generates it. Parallel execution, the stored `metricsRollup`, `costUsd`, and `assignedAgent` also stay in scope (`TOPIC-009`). |
| What is the verification command of `EV-003`? | `resolved` | @samsassin | An end-to-end shell run over the fixture `internal/workitem/testdata/e2e/`. The fixture holds `02_intent_decomposition.html` with a `sub-intent-table` of one sub-intent `sub_intent_01_flow`, its `sub_intent_spec.html` with two units (`unit_002_second` depends on `unit_001_first`, they implement `EV-001` and `EV-002`), and the two `intent_unit_spec.html` files. Every verification and integration command in the fixture is `true`. SI-5 builds the fixture. |
| `TOPIC-009` defines the unit row format of `unit-manifest-table`, but not the row format of the sub-intents in section `sub-intent-breakdown` of `02_intent_decomposition.html`. Which elements carry the sub-intent ID, `dependsOn`, and `executionMode`? | `resolved` | @samsassin | Table `sub-intent-table` with `data-sub-intent-id` rows and `data-field` cells (`TOPIC-009` amendment, [`intent-decomposition.md`](../build-docs/docs/work-items/intent-decomposition.md#37-sub-intent-dag--milestone-roadmap)). |

---

## 11. Activity Log & Notes

- **2026-12-04** (@samsassin): Work item created and placed into `PLANNED`.
- **2026-12-04** (@samsassin): Scope set: Phase 3 without the Static UI templates. `TOPIC-009` closes the ledger population and gate recording gap and cuts the ledger spec to the MVP. `wts start` needs `READY` and moves the item to `IN_PROGRESS`. `hooks install` merges into `.claude/settings.json`.
- **2026-12-04** (@samsassin): Created [`TOPIC-009`](../topics/TOPIC-009_intent-ledger-population-gates-and-mvp-cut.md) (`PROPOSED`).
- **2026-12-04** (@samsassin): `TOPIC-009` is `DECIDED`. Scope grew: `ledger sync`, `gate record`, `sub-intent verify`, parallel waves and the disjoint scope rule, the stored `metricsRollup`, `costUsd`, `assignedAgent`, and `04_intent_summary.html`. Added SI-7 and SI-8. `EV-003` waits for graduation.
- **2026-12-04** (@samsassin): `TOPIC-009` graduated into seven build-docs. Only `EV-003` (`TBD`) stands between this work item and `READY`.
- **2026-12-04** (@samsassin): Wrote the `EV-003` command over the fixture `internal/workitem/testdata/e2e/`. Opened a question on the sub-intent row format of `sub-intent-breakdown`.
- **2026-12-04** (@samsassin): `TOPIC-009` amended with the sub-intent row format and the missing unit fields. All open questions are resolved.
- **2026-12-04** (@samsassin): PLANNED -> READY. All five invariants and all five evidence requirements have commands. All open questions are resolved.
- **2026-12-04** (@samsassin): Linked the Static UI templates to [`WORK-ITEM-005`](WORK-ITEM-005_work-items-static-ui-templates-and-brevio-doc-new.md).
