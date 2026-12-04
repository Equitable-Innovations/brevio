# TOPIC-009: Intent Ledger Population, Gate Recording, and MVP Cut

| Metadata | Value |
| :--- | :--- |
| **Topic ID** | `TOPIC-009` |
| **Status** | `GRADUATED` |
| **Facilitator** | @samsassin |
| **Participants** | @samsassin |
| **Created Date** | 2026-12-04 |
| **Last Updated** | 2026-12-04 |
| **Target Build-Docs** | `build-docs/docs/work-items/intent-ledger.md`, `build-docs/docs/work-items/README.md`, `build-docs/docs/work-items/intent-decomposition.md`, `build-docs/docs/work-items/sub-intent-specification.md`, `build-docs/cli/README.md`, `build-docs/commands.md`, `build-docs/mcp/README.md`, `build-docs/project-mgr/wts/README.md` |
| **Impacted Domains** | `Work Items` \| `CLI` \| `MCP` |

---

## 1. Problem Statement & Context

### 1.1 Problem Description
[`WORK-ITEM-004`](../backlog/WORK-ITEM-004_intent-ledger-engine-and-brevio-work-item-commands.md) builds the intent ledger and the `brevio work-item` commands. The specifications have gaps that block the build:

1. No command adds sub-intents and units to `03_intent_ledger.json`. The ledger specification says that the decomposition is "ingested to build the DAG", but no command does the ingestion. A worker agent must never edit the ledger directly, so the ledger has no way to get units.
2. No command records a gate verdict. The intent moves `declared` → `formulating` → `converging` only through the `intent-acceptance`, `strategy-acceptance`, `plan-review`, `plan-acceptance`, and `feasibility` gates. It moves to `settled` only through `release-authorization`. Without a gate command, the intent never leaves `declared`, and `brevio work-item unit start` can never succeed.
3. The `--unit-id` flag does not find a ledger. A unit ID such as `unit_003_password_hasher` is unique only inside one work item.
4. The source of the `writer` and `approver` identities is not defined. The separation of duties check compares them.
5. The runtime directory name is not consistent. The naming rule says `{YYYYMMDDTHHMMSSZ}_{kebab-case-slug}`, but the examples and the `intentId` pattern (`^[0-9]{8}T[0-9]{6}Z_[a-z0-9_]+$`) use underscores.
6. The retry policy and the stale rule of `.ledger.lock` are not defined. The WTS lock has both (`TOPIC-008`).
7. The ledger specification (917 lines) is larger than the MVP needs. It specifies parallel waves, git worktrees, synthetic dependencies, agent assignment, cost accounting, and a metrics rollup. The `2026-09-06` entry in [`thought-stream.md`](thought-stream.md) asks for a review.

### 1.2 Context & Trigger
`WORK-ITEM-004` is `PLANNED`. It cannot move to `READY` until this topic graduates, because its evidence `EV-003` (an end-to-end unit run) needs the commands of items 1 and 2. Phase 4 (MCP) exposes the same commands as tools, so the names and the parameters decided here also become the MCP surface.

---

## 2. Goals & Non-Goals

### Goals
- [ ] Goal 1: Define how sub-intents and units enter the ledger.
- [ ] Goal 2: Define the command that records a gate verdict, and which gates `brevio` decides by itself.
- [ ] Goal 3: Define how a `work-item` command finds the ledger of a unit.
- [ ] Goal 4: Define the source of the `writer` and `approver` identities.
- [ ] Goal 5: Fix the runtime directory name and the `intentId` pattern.
- [ ] Goal 6: Define the retry policy and the stale rule of `.ledger.lock`.
- [ ] Goal 7: Cut the ledger schema and rules to the MVP that `WORK-ITEM-004` builds, and mark the rest as later work.

### Non-Goals
- The Static UI templates of the Work Items documents.
- The MCP tool definitions. Phase 4 maps the commands decided here to tools.
- Agent dispatch, model routing, and conversation capture.
- The propagation of holds to the WTS `BLOCKED` status (Phase 5).

---

## 3. Token Optimization & Performance Impact

- **Context Window & Token Economics**: A smaller ledger makes a smaller slice and a smaller full read for a human or an orchestrator. A command that derives the ledger from the decomposition documents lets the agent write each fact once, in XHTML, and not again as JSON flags.
- **Speed & Latency**: All options read and write local files under one lock. A derived ledger costs one XHTML parse per sub-intent document on each sync.

---

## 4. Proposed Options & Trade-Off Analysis

### Item 1: How sub-intents and units enter the ledger

#### Option 1A: `brevio work-item ledger sync` from the documents
- **Summary**: The agent writes `02_intent_decomposition.html` (section `sub-intent-breakdown`) and each `sub_intent_spec.html` (table `unit-manifest-table`, one `tr[@data-unit-id]` per unit). `ledger sync` reads them and adds the sub-intents and units to the ledger. In the light layout, it reads the unit manifest from `02_intent_decomposition.html`. Sync is allowed only while the intent is `formulating`. After the `plan-acceptance` gate passes, the plan is frozen and sync exits with code `4`.
- **Pros**:
  - The documents stay the single source of truth for the plan (DRY). The ledger holds only state.
  - The agent writes the plan once.
  - It matches the ledger specification ("ingested to build the DAG").
- **Cons**:
  - The unit manifest table must carry every required ledger field (`targetScope`, `implementsReq`, `dependsOn`) in a fixed, parseable form.
  - A malformed document fails the sync. The error must name the row.
- **Token / Latency Overhead**: Low. One parse per document.
- **Complexity**: Medium.

#### Option 1B: Explicit `sub-intent add` and `unit add` commands
- **Summary**: `brevio work-item sub-intent add --title ...` and `brevio work-item unit add --sub-intent ... --title ... --target-scope ... --implements ... --depends-on ...` add entries to the ledger and write skeleton spec documents.
- **Pros**:
  - Each flag is validated at the boundary. No XHTML parsing of the plan.
  - Easy to test.
- **Cons**:
  - The plan exists twice, in the documents and in the flags. The two can drift.
  - Many flags per call. An agent spends tokens on long command lines.
- **Token / Latency Overhead**: Medium. One call per unit.
- **Complexity**: Medium.

#### Option 1C: Section 7 seeds sub-intents, `unit add` adds units
- **Summary**: `brevio wts start` writes the sub-intents from Section 7 of the work item into the ledger. Units are added with `unit add` (as in 1B).
- **Pros**:
  - Sub-intents exist from the start.
- **Cons**:
  - Section 7 holds only candidate sub-intents. The decomposition can change them, so the ledger and the plan can differ.
  - Two mechanisms for one concern.
- **Complexity**: Medium.

### Item 2: Gate recording

#### Option 2A: One `gate record` command, with `brevio` deciding the deterministic gates
- **Summary**: `brevio work-item gate record --gate <name> --verdict <pass|fail> --approver <id>`. A `human` gate also needs `--human-approve`, which the MCP path never sets (the rule of `TOPIC-008`). The `feasibility` gate is `deterministic`: `brevio work-item gate record --gate feasibility` runs the checks itself (the `dependsOn` graph is acyclic, every `EV-###` has at least one unit, every unit has a `targetScope`) and records the verdict. A `pass` moves the intent state when the guards allow it. A `fail` places a `gate_failed` hold.
- **Pros**:
  - One command and one MCP tool for every gate.
  - `brevio` decides the gates it can check, so an agent cannot record a false `feasibility` pass.
- **Cons**:
  - `--verdict` is ignored for the deterministic gate, which is a special case.
- **Complexity**: Low.

#### Option 2B: One command per gate
- **Summary**: `intent accept`, `strategy accept`, `plan review`, `plan accept`, `feasibility check`, `release authorize`.
- **Pros**:
  - Each command has only the flags that its gate needs.
- **Cons**:
  - Six commands and six MCP tools for one concern.
- **Complexity**: Medium.

#### Option 2C: Fewer planning gates for the MVP
- **Summary**: Merge `strategy-acceptance`, `plan-review`, and `plan-acceptance` into one `plan-acceptance` gate for the MVP. Keep `intent-acceptance`, `feasibility`, and `release-authorization`. Combine with 2A or 2B.
- **Pros**:
  - Fewer human steps for a solo developer.
- **Cons**:
  - The adversarial `plan-review` gate disappears.
- **Complexity**: Low.

### Item 3: How `--unit-id` finds the ledger

#### Option 3A: A required `--work-item <N>` flag
- **Summary**: Every `work-item` command takes `--work-item <N>`. `brevio` reads the `Runtime Directory` row of that work item.
- **Pros**: Explicit. No search.
- **Cons**: One more flag on every call.
- **Complexity**: Low.

#### Option 3B: Search all active packages
- **Summary**: `brevio` searches every ledger under `.brevio/work_items/` whose intent is not `settled` or `closed`. If more than one matches, the command exits with code `2` and asks for `--work-item`.
- **Pros**: Short command lines when one work item is active.
- **Cons**: Behavior depends on what else is active. Reads several ledgers.
- **Complexity**: Low.

#### Option 3C: Globally unique unit IDs
- **Summary**: The unit ID carries the work item number, for example `wi004_unit_003_password_hasher`.
- **Pros**: No flag and no search.
- **Cons**: Changes the unit ID pattern, the directory names, and every example in the Work Items specifications.
- **Complexity**: Medium.

### Item 4: Source of the `writer` and `approver` identities

#### Option 4A: Flags
- **Summary**: `unit start --writer <id>` records the writer. `unit complete --approver <id>` records the approver. If the two are equal, the transition to `verified` exits with code `4`.
- **Pros**: Works the same for a person, an agent, and CI.
- **Cons**: The values are not proven. An agent can pass any string.
- **Complexity**: Low.

#### Option 4B: Environment and git
- **Summary**: The writer comes from `BREVIO_AGENT_ID`. The approver comes from `git config user.name`.
- **Pros**: No flags.
- **Cons**: Hidden inputs. A solo developer who runs both roles always fails the check.
- **Complexity**: Low.

### Item 5: Runtime directory name

#### Option 5A: Underscores
- **Summary**: `{YYYYMMDDTHHMMSSZ}_{slug_with_underscores}`. `brevio` converts the hyphens of the WTS slug to underscores. This matches the `intentId` pattern and the examples.
- **Pros**: Only the naming rule sentence changes.
- **Cons**: The work item slug and the directory slug differ.
- **Complexity**: Low.

#### Option 5B: Kebab-case
- **Summary**: `{YYYYMMDDTHHMMSSZ}_{kebab-case-slug}`, the same slug as the WTS file. The `intentId` pattern allows hyphens.
- **Pros**: One slug everywhere.
- **Cons**: Changes the `intentId` pattern and the examples.
- **Complexity**: Low.

### Item 6: `.ledger.lock` policy

#### Option 6A: Reuse the WTS lock policy
- **Summary**: Exclusive create, three retries with exponential backoff from 100 ms, exit code `6` after the last retry. A lock older than 10 minutes is stale, and a person deletes it. The `ledgerVersion` check stays as a second guard.
- **Pros**: One lock implementation in `internal/storage/`.
- **Cons**: None known.
- **Complexity**: Low.

### Item 7: Ledger MVP cut

#### Option 7A: Cut to the fields and rules that `WORK-ITEM-004` builds
- **Summary**: Keep `schemaVersion`, `ledgerVersion`, `intentId`, `state`, `autonomyTier`, `riskClass`, `layout`, `timestamps`, `gates`, and `subIntents`. For a sub-intent, keep `subIntentId`, `index`, `title`, `state`, `dependsOn`, `hold`, `gate`, `paths`, and `units`. For a unit, keep `unitId`, `index`, `title`, `state`, `dependsOn`, `implementsReq`, `invariants`, `targetScope`, `retries`, `hold`, `identities`, `validationVerdict`, `paths`, and `metrics` (`durationMs`, `tokens`, `exitCode`). Units run one at a time in index order. Move these to a "Later" section of the specification: `executionMode` and parallel execution, `executionWave`, git worktrees, the synthetic dependencies of the disjoint scope rule, `assignedAgent`, `costUsd`, `metricsRollup` (computed when read, not stored), `originRef`, `externalRef`, `invariantsHash`, and the generation of `04_intent_summary.html`.
- **Pros**:
  - A smaller schema, a smaller slice, and fewer rules to test.
  - Sequential execution makes the disjoint scope rule unnecessary for the MVP.
- **Cons**:
  - Parallel convergence waits for a later work item.
  - Phase 5 and the Static UI must not depend on the deferred fields.
- **Complexity**: Low.

#### Option 7B: Build the specification as written
- **Summary**: No cut.
- **Pros**: No specification change.
- **Cons**: `WORK-ITEM-004` grows by parallel scheduling, worktrees, cost accounting, and rollups.
- **Complexity**: High.

---

## 5. Open Questions & Spikes

- [x] **Q1**: Item 1: sync from the documents (1A), explicit add commands (1B), or Section 7 plus `unit add` (1C)? *(Owner: @samsassin)* Option 1A.
- [x] **Q2**: If 1A: which columns and attributes of `unit-manifest-table` carry `targetScope`, `implementsReq`, `invariants`, and `dependsOn`? Does the change to the sub-intent specification belong in this topic? *(Owner: @samsassin)* Each field is one cell `<td data-field="...">` (`depends-on`, `target-scope`, `implements`, `invariants`). The values are comma-separated `<code>` items. The row keeps `data-unit-id`. The change to the sub-intent specification belongs in this topic.
- [x] **Q3**: Item 2: one `gate record` command (2A) or one command per gate (2B)? Merge the planning gates for the MVP (2C)? *(Owner: @samsassin)* Option 2A. All six gates stay.
- [x] **Q4**: Item 3: `--work-item` flag (3A), search (3B), or globally unique IDs (3C)? *(Owner: @samsassin)* Option 3A.
- [x] **Q5**: Item 4: flags (4A) or environment and git (4B)? How does a solo developer approve their own unit? *(Owner: @samsassin)* Option 4A. No exception for a solo developer: the agent is the writer and the developer is the approver.
- [x] **Q6**: Item 5: underscores (5A) or kebab-case (5B)? *(Owner: @samsassin)* Option 5A.
- [x] **Q7**: Item 6: reuse the WTS lock policy (6A)? *(Owner: @samsassin)* Option 6A. `ledgerVersion` stays.
- [x] **Q8**: Item 7: which fields and rules stay in the MVP? *(Owner: @samsassin)* Everything except `originRef`, `externalRef`, and `invariantsHash`. Parallel execution, the stored `metricsRollup`, `costUsd`, `assignedAgent`, and `04_intent_summary.html` stay.
- [x] **Q9**: Which `brevio work-item` command, if any, moves a `verified` sub-intent and the intent forward, or does `brevio` roll the state up after each `unit complete`? *(Owner: @samsassin)* A new `sub-intent verify` command moves a sub-intent. The intent rolls up automatically. `settled` needs the `release-authorization` gate.
- [x] **Q10**: Does `brevio` create and merge git worktrees for parallel units? *(Owner: @samsassin)* No. `brevio` keeps only the ledger side. The orchestrator manages worktrees.
- [x] **Q11**: Where is the unit `approver` recorded? *(Owner: @samsassin)* On `unit complete --approver <id>`.
- [x] **Q12**: Which elements of section `sub-intent-breakdown` carry the sub-intent ID, `dependsOn`, and `executionMode`? *(Owner: @samsassin)* The unit pattern: table `sub-intent-table` with `data-execution-mode` for the intent, `data-sub-intent-id` on each row, and `data-field` cells for `index`, `title`, `depends-on`, and `execution-mode`. The light layout has an implicit sub-intent `sub_intent_01_{intent_slug}`.
- [x] **Q13**: The graduated unit row format had no cells for the required ledger fields `index`, `title`, and `category`. *(Owner: @samsassin)* Added `data-field` cells for `index`, `title`, `category`, and the optional `assigned-agent`.

---

## 6. Discussion Log & Meeting Notes

- **2026-12-04** (@samsassin): Topic created during the planning of `WORK-ITEM-004`. It covers the ledger population and gate recording gap and the review of the ledger specification requested in [`thought-stream.md`](thought-stream.md) (`2026-09-06`).
- **2026-12-04** (@samsassin): Decided Items 1 to 6: `ledger sync` from the documents, one `gate record` command with all six gates and a computed `feasibility` gate, a required `--work-item` flag, identities from flags, underscores in the directory name, and the WTS lock policy for `.ledger.lock`.
- **2026-12-04** (@samsassin): Decided the format of the unit manifest: one `data-field` cell per ledger field, comma-separated `<code>` values.
- **2026-12-04** (@samsassin): Decided Item 7 against the proposed cut. Parallel execution, the stored `metricsRollup`, `costUsd`, `assignedAgent`, and `04_intent_summary.html` stay in the MVP. Only `originRef`, `externalRef`, and `invariantsHash` are deferred. The owner confirmed that the scope of `WORK-ITEM-004` grows.
- **2026-12-04** (@samsassin): Decided that `brevio` does not manage git worktrees, that `sub-intent verify` moves a sub-intent, that the intent rolls up automatically, and that `unit complete` records the approver. Status set to `DECIDED`.
- **2026-12-04** (@samsassin): Graduated into [`intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md) (1.3.0), [`work-items/README.md`](../build-docs/docs/work-items/README.md) (0.5.2), [`sub-intent-specification.md`](../build-docs/docs/work-items/sub-intent-specification.md) (0.4.0), [`cli/README.md`](../build-docs/cli/README.md) (0.6.0), [`commands.md`](../build-docs/commands.md) (0.2.0), [`mcp/README.md`](../build-docs/mcp/README.md) (0.4.0), and [`project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) (0.4.1). The MCP work item tools gained a `work_item` input to match the required `--work-item` flag. Two sync rules follow from the decision: a malformed row exits with code `3` (invalid document), and sync keeps existing entries and removes entries that the plan no longer lists. Status set to `GRADUATED`.
- **2026-12-04** (@samsassin): Amended during the planning of `WORK-ITEM-004`. Decided the sub-intent row format (Q12) and added the missing required unit fields to the unit row format (Q13). Graduated into [`intent-decomposition.md`](../build-docs/docs/work-items/intent-decomposition.md) (0.4.0), [`sub-intent-specification.md`](../build-docs/docs/work-items/sub-intent-specification.md) (0.4.1), and [`intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md) (1.3.1).

---

## 7. Decision & Rationale
*(When you change the status to `DECIDED`, complete this section.)*

- **Decision**:
  - Item 1 is Option 1A. `brevio work-item ledger sync --work-item <N>` reads the sub-intents from section `sub-intent-breakdown` of `02_intent_decomposition.html` and the units from table `unit-manifest-table` of each `sub_intent_spec.html` (in the light layout, from `02_intent_decomposition.html`). Each unit row has `data-unit-id` and one cell `<td data-field="...">` for each of `depends-on`, `target-scope`, `implements`, and `invariants`, with comma-separated `<code>` values. Sync runs only while the intent is `formulating`. After `plan-acceptance` passes, sync exits with code `4`. A malformed row fails the sync and names the row.
  - Item 2 is Option 2A, with all six gates: `intent-acceptance`, `strategy-acceptance`, `plan-review` (adversarial), `plan-acceptance`, `feasibility`, and `release-authorization`. `brevio work-item gate record --work-item <N> --gate <name> --verdict <pass|fail> --approver <id>` records a gate. A `human` gate also needs `--human-approve`, which the MCP path never sets. `brevio` computes the `feasibility` verdict itself: the `dependsOn` graph is acyclic, every `EV-###` has at least one unit, and every unit has a `targetScope`. A `fail` places a `gate_failed` hold.
  - Item 3 is Option 3A. Every `brevio work-item` command takes `--work-item <N>` and reads the `Runtime Directory` row of that work item.
  - Item 4 is Option 4A. `unit start --writer <id>` records the writer. `unit complete --approver <id>` records the approver. If they are equal, the transition to `verified` exits with code `4`. A solo developer runs the agent as the writer and approves as themselves.
  - Item 5 is Option 5A. The runtime directory is `{YYYYMMDDTHHMMSSZ}_{slug}`, with the hyphens of the WTS slug turned into underscores.
  - Item 6 is Option 6A. `.ledger.lock` uses an exclusive create, three retries with exponential backoff from 100 ms, and exit code `6` after the last retry. A lock older than 10 minutes is stale, and a person deletes it. `ledgerVersion` stays as a second guard.
  - Item 7: the MVP keeps the ledger specification except `originRef`, `externalRef`, and `invariantsHash`, which move to a "Later" section. Parallel execution (`executionMode`, `executionWave`, the disjoint scope rule with synthetic dependencies), the stored `metricsRollup`, `costUsd`, `assignedAgent`, and the generation of `04_intent_summary.html` stay. `brevio` computes the waves and enforces the disjoint scope rule. The orchestrator creates and merges the git worktrees.
  - Plan row format (amendment): `sub-intent-table` in section `sub-intent-breakdown`, with `data-execution-mode` on the table, `data-sub-intent-id` on each row, and `data-field` cells for `index`, `title`, `depends-on`, and `execution-mode`. Unit rows also carry `data-field` cells for `index`, `title`, `category`, and the optional `assigned-agent`. In the light layout, sync creates one sub-intent `sub_intent_01_{intent_slug}` with `executionMode` `sequential`.
  - Rollup: `brevio work-item sub-intent verify --work-item <N> --sub-intent <id>` runs the integration commands of the sub-intent with `sh -c` and writes `sub_intent_verification.html`. On a pass, with every unit `verified`, the sub-intent moves to `verified`. In the light layout, the intent verification is the sub-intent gate. The intent moves to `verified` automatically when every sub-intent is `verified`. It moves to `settled` only through the `release-authorization` gate.
- **Core Rationale**: The documents hold the plan once, and the ledger holds only state (DRY). One gate command gives one CLI and one MCP surface. `brevio` computes every verdict that it can check, so an agent cannot record a false pass. Explicit flags make every input visible and testable. The lock policy reuses the WTS code. The owner keeps parallel execution and the metrics in the MVP.
- **Accepted Trade-offs**: `WORK-ITEM-004` builds almost the full ledger specification, so it is large. The identities are recorded, not proven. An agent that runs the CLI in a shell can pass `--human-approve` or any `--approver` value. Every `work-item` command needs `--work-item`. The directory slug differs from the WTS slug.
- **Decision Date**: 2026-12-04
- **Sign-off**: @samsassin

---

## 8. Build-Docs Conversion Plan
*(Complete this section during the transition from `DECIDED` to `GRADUATED`.)*

### 8.1 Target Build-Docs Destinations
- [x] Destination: `build-docs/docs/work-items/intent-ledger.md` (schema, MVP cut, lock policy, population, gates)
- [x] Destination: `build-docs/docs/work-items/README.md` (naming convention, ledger summary)
- [x] Destination: `build-docs/cli/README.md` (Work Item commands)
- [x] Destination: `build-docs/commands.md` (command index)
- [x] Destination: `build-docs/project-mgr/wts/README.md` (`wts start` directory name)
- [x] Destination: `build-docs/docs/work-items/sub-intent-specification.md` (unit manifest columns)
- [x] Destination: `build-docs/mcp/README.md` (`work_item` input of the work item tools)
- [x] Destination: `build-docs/docs/work-items/intent-decomposition.md` (sub-intent row format, amendment)

### 8.2 Specification Authoring Checklist
- [x] Drafted normative, prescriptive technical specifications.
- [x] Made sure that the content follows the rules in [`build-docs/README.md`](../build-docs/README.md):
  - [x] Content shows the current state of the design.
  - [x] Content contains no references to past decisions, debate, or rejected alternatives (those stay here in this topic).
- [x] Added an entry to the `## Revisions` table in the target build-doc. The entry references this `TOPIC-###`.
- [x] Updated status in this topic to `GRADUATED`.
- [x] Updated Topic Registry table in [`topic-registry.md`](topic-registry.md).
