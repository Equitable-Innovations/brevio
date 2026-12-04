# Work Item Documents Architecture & Specification

> This is the master specification for the Work Item Documents domain of the Token Optimized Software Harness
> (`brevio`). It defines the intent-driven hierarchy, the convergence state machine, invariant enforcement, autonomy
> tiers, the universal XHTML metadata standards, directory conventions, and targeted query patterns. These rules govern
> feature development from the declaration of an intent to the merge of its pull request.

---

## Table of Contents

1. [Scope & Architectural Role](#scope--architectural-role)
2. [Intent-Driven Hierarchy](#intent-driven-hierarchy)
3. [Intent Convergence State Machine](#intent-convergence-state-machine)
4. [Invariants & Enforcement Levels](#invariants--enforcement-levels)
5. [Autonomy Tiers, Gates & Separation of Duties](#autonomy-tiers-gates--separation-of-duties)
6. [Document Catalog & Tier Breakdown](#document-catalog--tier-breakdown)
    1. [Tier 1: Intent Package Documents](#tier-1-intent-package-documents)
    2. [Tier 2: Sub-Intent Documents](#tier-2-sub-intent-documents)
    3. [Tier 3: Intent Unit Documents](#tier-3-intent-unit-documents)
    4. [Project-Level Documents](#project-level-documents)
7. [Directory & File Organization Standards](#directory--file-organization-standards)
8. [Intent Ledger (`03_intent_ledger.json`)](#intent-ledger-03_intent_ledgerjson)
9. [Unified XHTML Header Metadata Standard](#unified-xhtml-header-metadata-standard)
10. [Document-Specification Metadata Matrix](#document-specification-metadata-matrix)
11. [Token Optimization & XPath Query Patterns](#token-optimization--xpath-query-patterns)
12. [Stage Handoffs, Origin & Lessons Loop](#stage-handoffs-origin--lessons-loop)
13. [Traceability & Bi-Directional Lineage](#traceability--bi-directional-lineage)
14. [Rules & Constraints](#rules--constraints)
15. [Revisions](#revisions)

---

## Scope & Architectural Role

Work item documents are the technical execution core of `brevio`. Project wikis and API references give global context.
Work item documents control the direct, tactical delivery of each software feature, bug fix, and architectural
refactor.

A work item declares an intent. An intent states what the system must achieve, which boundaries the system must
keep (invariants), and which evidence proves that the intent is satisfied. The work item does not prescribe
step-by-step edits. The agent chooses how to reach the desired state, and `brevio` checks the result against the
declared invariants and evidence.

Each work item is self-contained in an isolated directory under `.brevio/work_items/`. The directory holds the intent
declaration, solution strategy, decomposition, sub-intent specifications, unit specifications, verification runs,
review findings, conversation transcripts, and token metrics.

### Dual-Purpose Consumption Model

Each work item document has two functions at the same time:

1. Human Interface (Static UI): Standalone XHTML documents render natively in standard web browsers with Material
   Design 3 Web Components (`@material/web` / M3). Developers read intents, monitor convergence, inspect diffs, and
   review verification results in a single-pane visualizer. The visualizer needs no client-side bundler and no runtime
   server.
2. Agent / Harness Interface (Machine Parseable): The documents comply with strict XHTML 1.0/5. Thus XML parsers (DOM,
   XPath, SAX) can extract granular sub-trees in microseconds, for example invariants, target files, and verification
   commands. The harness gives only these fragments to agentic LLMs.

---

## Intent-Driven Hierarchy

Work items decompose execution into a three-tier hierarchy:

```
┌──────────────────────────────────────────────────────────────────────────┐
│ TIER 1: INTENT PACKAGE                                                   │
│ Intent Spec (00) ──> Solution Strategy (01) ──> Intent Decomposition (02)│
│ Intent Ledger (03) <──> Intent Verification (03) ──> Intent Summary (04) │
│ Review Findings (07)                                                     │
└────────────────────────────────────┬─────────────────────────────────────┘
                                     │
                                     ▼
┌──────────────────────────────────────────────────────────────────────────┐
│ TIER 2: SUB-INTENTS                                                      │
│ Sub-Intent Spec (sub_intent_spec.html)                                   │
│ Sub-Intent Verification (sub_intent_verification.html)                   │
│ Sub-Intent Summary (sub_intent_summary.html)                             │
└────────────────────────────────────┬─────────────────────────────────────┘
                                     │
                                     ▼
┌──────────────────────────────────────────────────────────────────────────┐
│ TIER 3: INTENT UNITS                                                     │
│ Intent Unit Spec (intent_unit_spec.html) ──> Verification (verification) │
│ Intent Diff (intent.diff)                ──> Summary (summary.html)      │
│ Conversation and Metrics (telemetry)                                     │
└──────────────────────────────────────────────────────────────────────────┘
```

- Tier 1 (Intent Package): Holds three accepted planning documents. The intent specification records the intent in
  the originator's words. The solution strategy declares the requirements, invariants, evidence requirements, and design.
  The intent decomposition is the implementation plan. Tier 1 also holds the central ledger, the master verification
  harness, the final summary, the review findings, and the planning conversation telemetry.
- Tier 2 (Sub-Intents): Partitions the intent into verifiable milestones (for example an authentication schema or a
  token service). Each sub-intent defines prerequisites, invariant constraints, a manifest of intent units, and a
  verification gate. An intent with one milestone uses the light path and writes no Tier 2 documents. See
  [Light Path](#light-path).
- Tier 3 (Intent Units): The atomic unit of agent execution. Each unit declares a goal, a required target scope,
  invariants, reference anchors, and a verification contract. The agent produces a git diff that satisfies the unit.

---

## Intent Convergence State Machine

Every intent, sub-intent, and unit goes through a deterministic lifecycle. `03_intent_ledger.json` and the
`convergence-status` metadata tag record the state.

```mermaid
flowchart TD
    Declared([Declared]) --> Acceptance{Intent Acceptance}
    Acceptance -->|Turned Down| Closed([Closed])
    Acceptance -->|Accepted| Formulating[Strategy and Plan Formulation]
    Formulating --> Feasibility{Intent Feasibility Gate}
    Feasibility -->|Infeasible or Ambiguous| Formulating
    Feasibility -->|Feasible| Converging[Autonomous Convergence Loop]

    subgraph ConvergenceLoop [Unit Convergence Loop]
        LoadSpec[Load Unit Spec and Invariants] --> Synthesis[Agent Solution Synthesis]
        Synthesis --> GenDiff[Generate Code Diff]
        GenDiff --> VerifCheck{Verification and Invariant Gate}
        VerifCheck -->|Fail or Broken Invariant| Remediation[Targeted Remediation]
        Remediation --> Synthesis
        VerifCheck -->|Pass| UnitVerified[Unit Verified and Committed]
    end

    Converging --> MacroVerif{Intent Verification}
    MacroVerif -->|Invariant Drift| Converging
    MacroVerif -->|All Invariants and Evidence Satisfied| Settled([Settled and Ready for PR])
```

### State Definitions

| State            | Applies To             | Meaning                                                                                                   |
|:-----------------|:-----------------------|:----------------------------------------------------------------------------------------------------------|
| `declared`       | Intent, sub-intent, unit | The intent is registered with raw objectives and desired outcomes.                                      |
| `closed`         | Intent                 | The product owner turned the intent down. The state is terminal.                                          |
| `formulating`    | Intent                 | The product owner accepted the intent. The agent writes the solution strategy and, after its acceptance, the intent decomposition. |
| `converging`     | Intent, sub-intent, unit | The agent synthesizes solutions, generates diffs, and tests them against invariants.                    |
| `verified`       | Intent, sub-intent, unit | The item passed all deterministic verification and invariant checks.                                    |
| `drift_detected` | Sub-intent, unit       | The output satisfies the tests but violates a declared invariant or boundary, or the diff leaves the target scope. The item returns to `converging` after targeted remediation. |
| `settled`        | Intent                 | The intent is fully realized, verified, and locked. It is ready for the pull request merge.               |

### Execution Gates & State Rules

1. Feasibility Gate: A sub-intent or unit cannot enter `converging` until `03_intent_verification.html` records a
   `validation-verdict` of `pass` for the feasibility check.
   - Strategy Acceptance Gate: The decomposition pass cannot start until `01_solution_strategy.html` is accepted.
     The strategy cannot be accepted while a flagged concern is `open`.
   - Plan Acceptance Gate: No unit can enter `converging` until `02_intent_decomposition.html` is accepted. The
     adversarial plan review must pass first.
2. Sub-Intent Dependency Guard: Sub-intent N+1 is blocked until sub-intent N is `verified` and its
   `sub_intent_verification.html` records `pass`.
3. Unit Dependency Guard: An agent cannot begin a unit until every unit in its `dependsOn` array is `verified`.
4. Failure Isolation: If a unit fails verification, execution halts for that unit branch. The agent enters
   targeted remediation and keeps the artifacts of the other verified units.
5. Scope Drift Guard: If `intent.diff` changes a file outside the unit Target Scope, the unit enters
   `drift_detected` until the unit spec or the diff changes.
6. Parallel Safety: Two units can converge in parallel only under two conditions: their Target Scopes do not overlap,
   and neither unit depends on the other. Units whose Target Scopes overlap run one after another.

---

## Invariants & Enforcement Levels

An invariant is a condition that must hold before, during, and after convergence. Each invariant is a record with an
identifier, a description, a shell command, and an enforcement level. When the invariant holds, the command exits with
code `0`. When the invariant is broken, the command exits with a non-zero code.

| Level        | Mechanism                                                                                        | Example                                              |
|:-------------|:-------------------------------------------------------------------------------------------------|:-----------------------------------------------------|
| `advisory`   | Text in the unit spec that the agent reads. No tool blocks a violation.                          | Follow the existing error-handling pattern.          |
| `build-gate` | A hook that runs fast, file-scoped checks during the build and can block an edit.                | Block edits to protected paths. Run the linter after each edit. |
| `ci-gate`    | A command in the Verification Contract that must exit with code `0` before the item is `verified`. | Run the invariant test suite.                      |
| `human-gate` | The ledger holds the state until a named approver signs.                                         | Changes to regulated or critical code.               |

- `build-gate` commands must stay fast and file-scoped. Heavy checks belong at the `ci-gate` level.
- A non-negotiable `build-gate` hook belongs in the managed settings of the platform owner, where an individual
  engineer cannot switch it off. A team hook belongs in the project settings file under version control.
- A hook that blocks an action must state the reason and the route to approval. The CLI and the MCP server pass this
  text to the agent.
- An `ask` hook pauses the action until a named person approves. It implements the `human-gate` level and does not run
  during the build stage.
- `brevio` ships Claude Code hook templates for `build-gate` invariants (protected paths, read-only test files during a
  fix, and a block message with the approval route). The MCP server exposes the gate state of each unit.
- Changes to the invariant set, hook templates, and verification commands are changes to the agent configuration. The
  eval suite described in [Lessons Loop](#lessons-loop) can gate these changes.

---

## Autonomy Tiers, Gates & Separation of Duties

### Autonomy Tiers

Each intent declares an `autonomy-tier` in `01_solution_strategy.html` and in the ledger. The default tier is `propose`.

| Tier                 | What the agent does                                                                          |
|:---------------------|:---------------------------------------------------------------------------------------------|
| `observe`            | Reads code and logs. Writes only documents.                                                  |
| `propose`            | Writes a diff or a document. A human applies or merges the result.                           |
| `change-with-review` | Changes files on a branch. A human reviews the result before merge.                          |
| `scoped-automation`  | Runs a pre-approved runbook or action inside a declared scope. Hooks and CI enforce the scope. |

The agent can act up to the production gate and cannot pass it. A named human authorizes each production release. The
agent has no direct path to the main branch.

### Risk Class & Approvers

The originator sets a `risk-class` in `00_intent_spec.html`. The value is `routine` or `high`. The solution strategy and
the decomposition copy it. The risk class names the approvers of each planning document:

| Document                       | `routine`     | `high`                              |
|:-------------------------------|:--------------|:------------------------------------|
| `00_intent_spec.html`          | Product owner | Product owner and tech lead         |
| `01_solution_strategy.html`    | Product owner | Product owner and tech lead         |
| `02_intent_decomposition.html` | Engineer      | Tech lead or architect              |

Each accepted document records `accepted-by` and `accepted-at`. The ledger records each acceptance as a `human` gate.

### Separation of Duties

- The agent identity that writes a unit must differ from the identity that approves it. The ledger records both
  identities.
- Each agent identity holds the least permissions that it needs. An incident agent, for example, can write documents
  and read logs but cannot deploy.
- A new automated reviewer starts in shadow mode. It posts findings for a human to approve. The ledger records a
  sampled audit of automated approvals.

### Confidence Gates

A gate sits between stages. A gate is one of two types:

- Deterministic gate: A command with an exit code.
- Adversarial gate: A reviewing agent with a fresh context that tries to find defects in the output.

If a gate fails, the ledger records the gate verdict and names a human approver. The output does not continue to the
next stage until the approver accepts it or the agent corrects it.

---

## Document Catalog & Tier Breakdown

The work item domain defines 20 document types: 17 per-intent documents across three tiers, one per-intent review
document, and two project-level documents.

### Tier 1: Intent Package Documents

| # | Document Name                | Target Filename                       | Format | Purpose & Canonical Specification                                                                                                                                                                                  |
|:--|:-----------------------------|:--------------------------------------|:-------|:-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 1 | **Intent Specification**     | `00_intent_spec.html`                 | XHTML  | Records the intent in the originator's words: problem, proposed outcome, affected users and systems, constraints, and open questions. Frozen at acceptance. <br/>- Detailed Spec: [`intent-specification.md`](intent-specification.md) |
| 2 | **Solution Strategy**        | `01_solution_strategy.html`           | XHTML  | The requirements and design spec: requirements, system invariants, boundary envelope, evidence requirements, autonomy tier, solution hypothesis, contract changes, flagged concerns, and micro-ADRs. <br/>- Detailed Spec: [`solution-strategy.md`](solution-strategy.md) |
| 3 | **Intent Decomposition**     | `02_intent_decomposition.html`        | XHTML  | The implementation plan: plan view, component, schema, and agent tooling changes, sub-intent DAG, protected resource registry, risk catalog, and plan interrogation. <br/>- Detailed Spec: [`intent-decomposition.md`](intent-decomposition.md) |
| 4 | **Intent Ledger**            | `03_intent_ledger.json`               | JSON   | Central convergence state machine, DAG scheduling data, gate verdicts, approver identities, and relational graph of files and artifacts. <br/>- Detailed Spec: [`intent-ledger.md`](intent-ledger.md)                |
| 5 | **Intent Verification**      | `03_intent_verification.html`         | XHTML  | Master verification harness: feasibility check, end-to-end tests, property tests, performance audits, and invariant monitors that certify the whole intent. <br/>- Detailed Spec: [`intent-verification.md`](intent-verification.md) |
| 6 | **Intent Summary**           | `04_intent_summary.html`              | XHTML  | Post-convergence synthesis of intent satisfaction, invariant compliance, diff statistics, and convergence duration. <br/>- Detailed Spec: [`intent-summary.md`](intent-summary.md)                                   |
| 7 | **Intent Conversation Summary** | `05_intent_conversation_summary.html` | XHTML | Distills the agent dialogue during formulation: ambiguities, invariant trade-offs, and strategy choices. <br/>- Detailed Spec: [`intent-conversation-summary.md`](intent-conversation-summary.md)                    |
| 8 | **Intent Conversation Metrics** | `06_intent_conversation_metrics.json` | JSON | Aggregated token consumption, latencies, tool invocations, and cost during formulation. <br/>- Detailed Spec: [`intent-conversation-metrics.md`](intent-conversation-metrics.md)                                    |
| 9 | **Review Findings**          | `07_review_findings.html`             | XHTML  | Findings from each review pass, with a pass name and a severity per finding, and a machine-readable severity count. <br/>- Detailed Spec: [`review-findings.md`](review-findings.md)                                 |

---

### Tier 2: Sub-Intent Documents

| #  | Document Name                | Target Filename                                          | Format | Purpose & Canonical Specification                                                                                                                                                      |
|:---|:-----------------------------|:---------------------------------------------------------|:-------|:---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 10 | **Sub-Intent Specification** | `sub_intents/{sub_intent_id}/sub_intent_spec.html`       | XHTML  | Scopes the milestone, prerequisites, invariant constraints, and unit manifest. <br/>- Detailed Spec: [`sub-intent-specification.md`](sub-intent-specification.md)                       |
| 11 | **Sub-Intent Verification**  | `sub_intents/{sub_intent_id}/sub_intent_verification.html` | XHTML | Multi-unit integration verification, cross-component invariant checks, and the milestone gate verdict. <br/>- Detailed Spec: [`sub-intent-verification.md`](sub-intent-verification.md) |
| 12 | **Sub-Intent Summary**       | `sub_intents/{sub_intent_id}/sub_intent_summary.html`    | XHTML  | Milestone convergence metrics, commit links, and diff roll-up. <br/>- Detailed Spec: [`sub-intent-summary.md`](sub-intent-summary.md)                                                  |

---

### Tier 3: Intent Unit Documents

| #  | Document Name                 | Target Filename                          | Format | Purpose & Canonical Specification                                                                                                                                                        |
|:---|:------------------------------|:-----------------------------------------|:-------|:-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 13 | **Intent Unit Specification** | `units/{unit_id}/intent_unit_spec.html`  | XHTML  | Declares the unit goal, the required target scope, invariants, do-not-touch constraints, reference anchors, and the verification contract. <br/>- Detailed Spec: [`intent-unit-specification.md`](intent-unit-specification.md) |
| 14 | **Unit Verification**         | `units/{unit_id}/verification.html`      | XHTML  | Records the literal command output, exit codes, invariant audit results, the fresh-context verifier result, and the drift report. <br/>- Detailed Spec: [`unit-verification.md`](unit-verification.md) |
| 15 | **Intent Diff**               | `units/{unit_id}/intent.diff`            | Diff   | The authoritative unified git diff that realizes the unit. <br/>- Detailed Spec: [`intent-diff.md`](intent-diff.md)                                                                      |
| 16 | **Unit Summary**              | `units/{unit_id}/summary.html`           | XHTML  | Modified file manifest, diff statistics, commit reference, and technical notes. <br/>- Detailed Spec: [`unit-summary.md`](unit-summary.md)                                                |
| 17 | **Unit Conversation**         | `units/{unit_id}/conversation.jsonl`     | JSONL  | Verbatim or structured agent interaction, reasoning, and tool executions. <br/>- Detailed Spec: [`unit-conversation.md`](unit-conversation.md)                                           |
| 18 | **Unit Conversation Metrics** | `units/{unit_id}/metrics.json`           | JSON   | Exact token counts (prompt, completion, cached), duration, cost (USD), and tool calls. <br/>- Detailed Spec: [`unit-conversation-metrics.md`](unit-conversation-metrics.md)              |

---

### Project-Level Documents

These documents apply to every work item in the project. They sit at the root of `.brevio/work_items/`.

| #  | Document Name     | Target Filename      | Format | Purpose & Canonical Specification                                                                                                                                                                                  |
|:---|:------------------|:---------------------|:-------|:-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 19 | **Review Policy** | `review_policy.html` | XHTML  | Defines the review passes (bugs, security, compliance with spec and decomposition), the meaning of Important and Nit, the nit cap, and the paths to skip. <br/>- Detailed Spec: [`review-policy.md`](review-policy.md) |
| 20 | **Lessons Log**   | `lessons.html`       | XHTML  | Records what happened, the root cause, the fix, and the gotcha for each failure. Agents read it at the start of an investigation. <br/>- Detailed Spec: [`lessons-log.md`](lessons-log.md)                          |

The metadata contract for all documents is in [`intent-document-metadata-definition.md`](intent-document-metadata-definition.md).

---

## Directory & File Organization Standards

Work items follow strict naming conventions under `.brevio/work_items/`:

```
<repo-root>/
└── .brevio/
    └── work_items/
        ├── review_policy.html                      # Project-Level Review Policy
        ├── lessons.html                            # Project-Level Lessons Log
        │
        └── {YYYYMMDDTHHMMSSZ}_{work_item_slug}/
            ├── 00_intent_spec.html                 # Originator's Intent (Frozen at Acceptance)
            ├── 01_solution_strategy.html           # Requirements, Invariants, Evidence & Design
            ├── 02_intent_decomposition.html        # Implementation Plan & Sub-Intent DAG
            ├── 03_intent_ledger.json               # Central State Machine, DAG & Unit Index
            ├── 03_intent_verification.html         # Feasibility Check & Master Verification Harness
            ├── 04_intent_summary.html              # Overall Work Item Convergence Summary
            ├── 05_intent_conversation_summary.html # Distilled LLM Formulation Dialogue
            ├── 06_intent_conversation_metrics.json # Formulation Telemetry & Token Metrics
            ├── 07_review_findings.html             # Review Findings by Pass and Severity
            │
            └── sub_intents/
                ├── sub_intent_01_{slug}/
                │   ├── sub_intent_spec.html        # Sub-Intent Scope & Unit Manifest
                │   ├── sub_intent_verification.html # Sub-Intent Verification & Gate Verdict
                │   ├── sub_intent_summary.html     # Sub-Intent Convergence Summary
                │   │
                │   └── units/
                │       ├── unit_001_{slug}/
                │       │   ├── intent_unit_spec.html   # Unit Goal, Target Scope & Verification Contract
                │       │   ├── verification.html       # Literal Command Output & Verdict
                │       │   ├── intent.diff             # Unit Diff File
                │       │   ├── summary.html            # Unit Changes & Commit Summary
                │       │   ├── conversation.jsonl      # Raw Agent Interaction & Tool Logs
                │       │   └── metrics.json            # Token Consumption & Cost Telemetry
                │       │
                │       └── unit_002_{slug}/
                │           ├── intent_unit_spec.html
                │           ├── verification.html
                │           ├── intent.diff
                │           ├── summary.html
                │           ├── conversation.jsonl
                │           └── metrics.json
                │
                └── sub_intent_02_{slug}/
                    ├── sub_intent_spec.html
                    ├── sub_intent_verification.html
                    ├── sub_intent_summary.html
                    └── units/
                        └── ...
```

### Naming Conventions

- Work Item Directory: `{UTC_TIMESTAMP}_{slug}`, where the slug is the WTS slug with each hyphen turned into an
  underscore (for example `20260830T170936Z_user_auth_service`). The directory name is the ledger `intentId`.
- Sequential Root Prefixes: `00_` through `07_` keep the files in order in file explorers and in CLI sorting.
- Sub-Intent Directories: `sub_intent_{NN}_{kebab-case-slug}` with two-digit zero padding (for example
  `sub_intent_01_auth_schema`).
- Unit Directories: `unit_{NNN}_{kebab-case-slug}` with three-digit zero padding (for example
  `unit_001_password_hashing`).

### Light Path

An intent that delivers one milestone uses the light path. `02_intent_decomposition.html` carries `layout="light"` and
lists the units directly. The work item has no `sub_intents/` directory. The unit directories sit under `units/` at the
work item root:

```
{YYYYMMDDTHHMMSSZ}_{work_item_slug}/
├── 00_intent_spec.html
├── 01_solution_strategy.html
├── 02_intent_decomposition.html
├── 03_intent_ledger.json
├── ...
└── units/
    └── unit_001_{slug}/
        ├── intent_unit_spec.html
        └── ...
```

The ledger keeps one sub-intent entry with no sub-intent document paths. The intent verification serves as the
sub-intent gate.

---

## Intent Ledger (`03_intent_ledger.json`)

The intent ledger holds the operational state of the work item. It is the single source of truth for convergence
state, dependency graphs, file pointers, gate verdicts, approver identities, and rolled-up telemetry. Agents read the
ledger and do not traverse the filesystem.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "intentId": "20260830T170936Z_user_auth_service",
  "state": "converging",
  "autonomyTier": "propose",
  "timestamps": {
    "declaredAt": "2026-08-30T17:09:36Z",
    "updatedAt": "2026-08-30T17:15:00Z",
    "settledAt": null
  },
  "metricsRollup": {
    "totalSubIntents": 2,
    "verifiedSubIntents": 0,
    "totalUnits": 4,
    "verifiedUnits": 1,
    "totalTokensUsed": 48210,
    "totalCostUsd": 0.1446
  },
  "subIntents": [
    {
      "subIntentId": "sub_intent_01_auth_schema",
      "index": 1,
      "title": "Authentication Schema",
      "state": "converging",
      "paths": {
        "spec": "sub_intents/sub_intent_01_auth_schema/sub_intent_spec.html",
        "verification": "sub_intents/sub_intent_01_auth_schema/sub_intent_verification.html",
        "summary": "sub_intents/sub_intent_01_auth_schema/sub_intent_summary.html"
      },
      "units": [
        {
          "unitId": "unit_001_create_tables",
          "index": 1,
          "title": "Create User & Token Tables",
          "category": "database",
          "state": "verified",
          "dependsOn": [],
          "targetScope": ["db/migrations/**", "src/model/user.*"],
          "validationVerdict": "pass",
          "identities": {
            "writer": "agent:unit-builder@v1.4",
            "approver": "human:release-owner"
          },
          "gate": {
            "type": "deterministic",
            "verdict": "pass",
            "approver": null
          },
          "paths": {
            "spec": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/intent_unit_spec.html",
            "verification": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/verification.html",
            "diff": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/intent.diff",
            "summary": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/summary.html",
            "conversation": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/conversation.jsonl",
            "metrics": "sub_intents/sub_intent_01_auth_schema/units/unit_001_create_tables/metrics.json"
          },
          "metrics": {
            "durationMs": 26200,
            "tokens": 12400,
            "costUsd": 0.0372
          }
        },
        {
          "unitId": "unit_002_seed_data",
          "index": 2,
          "title": "Seed Initial RBAC Roles",
          "category": "database",
          "state": "converging",
          "dependsOn": ["unit_001_create_tables"],
          "targetScope": ["db/seeds/**"],
          "validationVerdict": "pending",
          "identities": {
            "writer": "agent:unit-builder@v1.4",
            "approver": null
          },
          "gate": {
            "type": "deterministic",
            "verdict": "pending",
            "approver": null
          },
          "paths": {
            "spec": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/intent_unit_spec.html",
            "verification": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/verification.html",
            "diff": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/intent.diff",
            "summary": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/summary.html",
            "conversation": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/conversation.jsonl",
            "metrics": "sub_intents/sub_intent_01_auth_schema/units/unit_002_seed_data/metrics.json"
          },
          "metrics": {
            "durationMs": 0,
            "tokens": 0,
            "costUsd": 0.0
          }
        }
      ]
    }
  ]
}
```

- `writer` and `approver` must name different identities.
- `state` can also be `closed`. `riskClass` and `layout` copy the values from the planning documents.
- `targetScope` is required for every unit. It lists file paths or globs.
- `brevio work-item ledger sync` fills `subIntents` from the plan documents. `brevio work-item gate record` records the
  gates. Every `brevio work-item` command takes `--work-item <N>`.
- See the complete schema and operational rules in [`intent-ledger.md`](intent-ledger.md).

---

## Unified XHTML Header Metadata Standard

All `.html` documents use the same standard `<head>` `<meta>` tags. These tags give direct entity relationships,
parent-child lineage, and instant indexing for crawlers, CLI commands, and XPath extractors.

```html
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" lang="en">
<head>
    <meta charset="UTF-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
    <title>Unit 001: Create Tables</title>

    <!-- 1. Universal Identity & Graph Lineage -->
    <meta name="doc-id" content="WI-20260830T170936Z:S01:U001:SPEC"/>
    <meta name="doc-type" content="intent-unit-spec"/>
    <meta name="schema-version" content="1.0.0"/>
    <meta name="domain" content="work-items"/>
    <meta name="intent-id" content="20260830T170936Z_user_auth_service"/>
    <meta name="sub-intent-id" content="sub_intent_01_auth_schema"/>
    <meta name="unit-id" content="unit_001_create_tables"/>
    <meta name="parent-doc-id" content="WI-20260830T170936Z:S01:SPEC"/>

    <!-- 2. Execution State & Timing -->
    <meta name="status" content="completed"/> <!-- pending | in-progress | completed | failed | blocked -->
    <meta name="convergence-status" content="verified"/> <!-- declared | formulating | converging | verified | drift_detected | settled -->
    <meta name="created-at" content="2026-08-30T17:10:00Z"/>
    <meta name="updated-at" content="2026-08-30T17:14:22Z"/>
    <meta name="execution-duration-ms" content="26200"/>

    <!-- 3. Intent, Invariants & Evidence -->
    <meta name="invariants-hash" content="sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"/>
    <meta name="evidence-verdict" content="pass"/>
    <meta name="autonomy-tier" content="propose"/>
    <meta name="target-files" content="db/migrations/**,src/model/user.*"/>
    <meta name="protected-files" content="src/generated/**"/>

    <!-- 4. Traceability & Dependencies -->
    <meta name="depends-on" content=""/>
    <meta name="implements-req" content="EV-001,EV-002"/>
    <meta name="validates-artifact" content=""/>
    <meta name="origin-ref" content=""/>
    <meta name="external-ref" content=""/>

    <!-- 5. Agent Attribution, Approval & Model State -->
    <meta name="generated-by" content="agent:unit-builder@v1.4"/>
    <meta name="approved-by" content="human:release-owner"/>
    <meta name="model-version" content="claude-3-7-sonnet"/>
    <meta name="prompt-ref" content="sha256:2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae"/>
    <meta name="policy-versions" content="secure-api-review@1.2.0"/>
    <meta name="fingerprint-hash" content="sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"/>

    <!-- 6. Material Design 3 Web Component Loader -->
    <link href="https://fonts.googleapis.com/css2?family=Roboto:wght@400;500;700&amp;display=swap" rel="stylesheet"/>
    <link href="https://fonts.googleapis.com/css2?family=Material+Symbols+Outlined" rel="stylesheet"/>
    <script type="importmap">
        {
          "imports": {
            "@material/web/": "https://esm.run/@material/web/"
          }
        }
    </script>
    <script type="module">
        import '@material/web/all.js';
        import {styles as typescaleStyles} from '@material/web/typography/md-typescale-styles.js';

        document.adoptedStyleSheets.push(typescaleStyles.styleSheet);
    </script>
</head>
<body>
<main class="brevio-doc-container">
    <!-- Structured Document Body -->
</main>
</body>
</html>
```

- For the full tag definitions and attribute contracts, see
  [`intent-document-metadata-definition.md`](intent-document-metadata-definition.md).

---

## Document-Specification Metadata Matrix

| Document Category           | Target Files                                                                              | Key Custom Metadata Attributes                                                                                                                   | XPath Lookup Utility                                      |
|:----------------------------|:------------------------------------------------------------------------------------------|:-------------------------------------------------------------------------------------------------------------------------------------------------|:----------------------------------------------------------|
| **Intent Core**             | `00_intent_spec.html`<br/>`01_solution_strategy.html`<br/>`02_intent_decomposition.html` | `intent-id`<br/>`risk-class`<br/>`accepted-by`<br/>`accepted-at`<br/>`invariants-hash`<br/>`autonomy-tier`<br/>`prompt-ref`<br/>`origin-ref`<br/>`external-ref`<br/>`layout`<br/>`plan-files` | `/html/head/meta[@name='accepted-by']/@content`           |
| **Sub-Intent Level**        | `sub_intent_spec.html`<br/>`sub_intent_verification.html`<br/>`sub_intent_summary.html`   | `sub-intent-sequence`<br/>`blocking`<br/>`validation-verdict (pass/fail)`<br/>`total-units`<br/>`verified-units`                                 | `/html/head/meta[@name='validation-verdict']/@content`    |
| **Unit Level**              | `intent_unit_spec.html`<br/>`verification.html`<br/>`summary.html`                        | `unit-sequence`<br/>`unit-category (db, api, ui, test)`<br/>`target-files`<br/>`protected-files`<br/>`test-exit-code`<br/>`evidence-verdict`<br/>`pr-link`<br/>`diff-ref` | `/html/head/meta[@name='convergence-status']/@content` |
| **Review**                  | `07_review_findings.html`<br/>`review_policy.html`                                        | `review-pass`<br/>`severity-important-count`<br/>`severity-nit-count`<br/>`approved-by`                                                          | `//meta[@name='severity-important-count']/@content`       |
| **Lessons**                 | `lessons.html`                                                                            | `lesson-outcome (invariant, check, note)`<br/>`source-intent-id`                                                                                 | `//section[@id='lessons']//md-list-item`                  |
| **Unit Code Patches**       | `intent.diff`                                                                             | Unified diff hunks, file headers, line deltas                                                                                                    | Direct patch analysis / `git apply --check`               |
| **LLM Metrics & Telemetry** | `metrics.json`<br/>`conversation.jsonl`                                                   | `total-tokens`<br/>`prompt-tokens`<br/>`completion-tokens`<br/>`total-cost-usd`<br/>`tool-call-count`<br/>`retry-attempts`                      | Direct JSON key / jq queries                              |

---

## Token Optimization & XPath Query Patterns

Agents do not load whole work item documents. They use targeted XPath queries to extract exact sub-trees. A unit spec
declares goals, scope, invariants, and verification commands, so an agent reads a few hundred tokens and not a
procedural walkthrough.

### High-Value Extraction Examples

- **Extracting the Unit Goal:**
  ```xpath2
  //section[@id='unit-goal']//p
  ```

- **Extracting the Invariants of a Unit:**
  ```xpath2
  //section[@id='invariants']//md-list-item
  ```

- **Extracting the Verification Commands of a Unit:**
  ```xpath2
  //section[@id='verification-contract']//code
  ```

- **Retrieving Protected Files and Target Scope:**
  ```xpath2
  //meta[@name='protected-files']/@content
  //meta[@name='target-files']/@content
  ```

- **Discovering All Failing Units across the Work Item:**
  ```xpath2
  //meta[@name='doc-type' and @content='unit-verification']/ancestor::head/meta[@name='evidence-verdict' and @content='fail']/ancestor::html//section[@id='failure-analysis']
  ```

- **Querying Units Ready for Convergence from the Ledger:**
  ```json
  subIntents[*].units[?state=='declared' && length(dependsOn[?state!='verified']) == `0`]
  ```

- **Extracting Architecture Decisions (Micro-ADRs) from the Solution Strategy:**
  ```xpath2
  //section[@id='technical-decisions']//md-outlined-card
  ```

- **Extracting Flagged Concerns from the Solution Strategy:**
  ```xpath2
  //section[@id='flagged-concerns']//md-list-item
  ```

- **Extracting the Plan View from the Intent Decomposition:**
  ```xpath2
  //section[@id='plan-view']
  ```

---

## Stage Handoffs, Origin & Lessons Loop

### Stage Handoffs

When a document is committed and accepted, its stage ends. The accepted document starts the next stage.

| Stage     | Artifact                                                              | Trigger for the next stage                                                       |
|:----------|:----------------------------------------------------------------------|:---------------------------------------------------------------------------------|
| Plan      | `00_intent_spec.html` in state `declared`                             | Acceptance moves the intent to `formulating` and starts the strategy pass. A turned-down intent moves to `closed`. |
| Design    | `01_solution_strategy.html`                                           | Acceptance with zero open concerns starts the decomposition pass.               |
| Build     | `02_intent_decomposition.html`, `intent_unit_spec.html`, `intent.diff` | Acceptance of the decomposition and a feasibility `pass` move the intent to `converging`. |
| Test      | `verification.html`, `03_intent_verification.html`                    | A `pass` verdict moves the item to `verified`.                                   |
| Deploy    | `07_review_findings.html`, release authorization                      | A named human approves the release and moves the intent to `settled`.            |
| Maintain  | A finding or an alert                                                 | The finding becomes a new intent in state `declared` with an `origin-ref` value. |

- A ledger state change is the trigger. When the trigger fires, a non-interactive job can run the next stage.
- A human accepts or rejects each artifact at a gate. The ledger records the approver and a timestamp. The risk class
  names the approver role. See [Risk Class & Approvers](#risk-class--approvers).
- The solution strategy lists flagged concerns, one policy owner per concern. The product owner resolves each concern
  with its owner before the strategy is accepted, so engineering never plans against an open concern.
- `brevio` and the originating system can be separate. `brevio` accepts a finding as a new `declared` intent and does not
  run detection of production metrics.

### Intent Origin

An intent can start from a person, a ticket, or an alert. The originator states the intent in their own words first.
`00_intent_spec.html` holds these parts:

- Author and status.
- Problem.
- Proposed outcome.
- Affected users and systems.
- Constraints.
- Open questions.

The intent holds no design content, and it is frozen at acceptance. During `formulating`, the solution strategy adds the
requirements, the system invariants, the boundary envelope, and the evidence requirements. The strategy also answers each
open question or carries it forward. The MCP server lets a person without git experience declare an intent.

### Source of Truth

The repository owns every `brevio` document. A document can carry an `external-ref` tag that holds the ID of a record in
a legacy tracking system. The legacy record holds the commit SHA of the `brevio` document.

### Review

- `review_policy.html` defines the passes and the meaning of Important and Nit.
- `07_review_findings.html` records each finding with a `review-pass` value and a severity. It also publishes the
  severity counts in `<head>` metadata, so a gate can read them.
- Findings do not approve or block a change alone. A named human approves the change.

### Lessons Loop

When a unit enters `drift_detected` or fails verification for a reason that no invariant or check covers, the agent
proposes one of three outputs:

1. A new invariant.
2. A new verification check.
3. A note for the project instructions.

A human accepts or rejects the proposal. An accepted proposal adds an entry to `lessons.html` and adds one case to the
eval suite. The eval suite runs on a schedule and on any change to the invariant set, hook templates, or verification
commands. A change that lowers the pass rate needs review before it merges.

---

## Traceability & Bi-Directional Lineage

Work item documents keep an unbroken line of custody from the declared intent to the git commits:

```mermaid
graph TD
    INTENT["Intent: Problem and Outcome<br/>(00_intent_spec.html)"] -->|" parent-doc-id "| STRATEGY["Evidence Requirement: EV-001<br/>(01_solution_strategy.html)"]
    STRATEGY -->|" implements-req "| DECOMP["Plan View: Files and Proof<br/>(02_intent_decomposition.html)"]
    DECOMP -->|" implements-req "| SUB["Sub-Intent 1: Auth Schema<br/>(sub_intent_spec.html)"]
    SUB -->|" parent-doc-id "| UNIT["Unit 001: Create Tables<br/>(intent_unit_spec.html)"]
    UNIT -->|" produces patch "| DIFF["Intent Diff: Code Changes<br/>(intent.diff)"]
    DIFF -->|" verified by "| VER["Unit Verification: Command Output<br/>(verification.html)"]
    VER -->|" verdict: pass "| SUM["Unit Summary: Git Commit<br/>(summary.html)"]
    SUM -->|" rolls up to "| SSUM["Sub-Intent Summary<br/>(sub_intent_summary.html)"]
    SSUM -->|" rolls up to "| ISUM["Intent Summary<br/>(04_intent_summary.html)"]
```

- Downward Pointers: The intent ledger (`03_intent_ledger.json`) stores relative file paths to every sub-intent and
  unit document.
- Upward Pointers: Every child document specifies `parent-doc-id` and `intent-id` in its `<head>` metadata. These tags
  give immediate navigation back up the tree.
- Lateral Pointers: Units specify `implements-req` to bind directly to evidence requirement IDs, and `depends-on`
  to enforce sequencing.
- Origin Pointers: `origin-ref` binds an intent to the finding or alert that created it. `external-ref` binds a
  document to a record in a legacy tracking system.

---

## Rules & Constraints

1. Current State Design: This specification and the current-state sections of generated documents describe only the
   active design. They must not contain references to past iterations, rejected alternatives, or deprecated decisions.
   Historical deliberations about this specification are recorded in [`topics/`](../../../topics/README.md). Two
   sections of generated documents are exempt: the micro-ADRs in `01_solution_strategy.html` and the plan interrogation
   in `02_intent_decomposition.html`. Both record the options not chosen.
2. Strict XHTML Conformance: All `.html` files must parse as valid XML (`xmlns="http://www.w3.org/1999/xhtml"`).
   Self-closing tags (`<meta .../>`, `<input .../>`), escaped entities (`&amp;`), and quoted attributes are mandatory.
3. Mandatory Universal Baseline: Every XHTML document must contain the universal baseline metadata tags (`doc-id`,
   `doc-type`, `schema-version`, `domain`, `status`, `created-at`, `updated-at`).
4. Zero Runtime Bundling: Pages must render directly in modern browsers through standard ES module importmaps. They
   must not require Webpack, Vite, or client-side build tools.
5. Atomic Commit Synchronization: State changes in `03_intent_ledger.json` must be committed atomically with the code
   changes. This prevents drift.
6. Declarative Specifications: Intent unit specifications declare goals, scope, invariants, and verification
   commands. They must not contain step-by-step edit instructions.
7. Required Target Scope: Every intent unit specification must list a Target Scope. A unit without a Target Scope
   cannot enter `converging`.
8. Executable Invariants: Every invariant must have a shell command and an enforcement level.
9. Measurable Evidence: Every verification assertion must be a command with a pass or fail result. The
   `verification.html` document must store the literal command output as evidence. An agent summary is not evidence.
10. Separation of Duties: The identity that writes a unit and the identity that approves it must differ.
11. Protected Verification: An agent that fixes code must not edit the tests for that code during the same fix. When the unit declares the constraint, a `build-gate` hook enforces this rule.
12. Production Gate: An agent must not release to production. A named human authorizes each production release.
13. Revision Tracking: Each document tracks its revision history only in the `## Revisions` table at the bottom of
    the document.
14. Frozen Intent: After acceptance, `00_intent_spec.html` does not change. A change needs a new acceptance record.
15. Accepted Planning Documents: Each of `00`, `01`, and `02` records `accepted-by` and `accepted-at`. The approvers
    match the risk class.
16. Plan Matches Units: The `plan-files` list in `02_intent_decomposition.html` equals the union of the unit Target
    Scopes. The merged diff is compared against it.

---

## Revisions

| Date       | Version | Description                                                                                                                                                                                                                                                                     | Source                           |
|:-----------|:--------|:--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|:---------------------------------|
| 2026-12-04 | 0.5.2   | Set the work item directory slug to underscores. Removed `originRef` and `externalRef` from the ledger summary. Named `ledger sync`, `gate record`, and the `--work-item` flag. | TOPIC-009 |
| 2026-11-25 | 0.5.1   | Rewrote the prose in plain English. No change to the design. | User request |
| 2026-11-25 | 0.5.0   | Aligned the planning documents with the intent, spec, and plan artifacts: the intent is the originator's proto-spec and is frozen at acceptance, the solution strategy is the requirements and design spec, and the decomposition is the implementation plan with a plan view and interrogation. Added the `closed` state, risk class approvers, strategy and plan acceptance gates, the light path, and the rule 1 exemption. | TOPIC-007                        |
| 2026-10-31 | 0.4.0   | Rebuilt the domain around declarative intent: intent-driven hierarchy, convergence state machine, invariant enforcement levels, autonomy tiers, confidence gates, review and lessons documents, intent ledger schema, metadata tags, and renamed document catalog (20 types). | TOPIC-005                        |
| 2026-09-06 | 0.3.0   | Integrated Task Diff (`task.diff` / `task-diff.md`) into Tier 3 catalog, ledger paths, metadata matrix, and traceability graph.                                                                                                                                                 | Work Item Architecture Alignment |
| 2026-09-05 | 0.2.0   | Established comprehensive architectural specification: 3-tier hierarchy, lifecycle state machine, full 16-document catalog, state ledger schema, XPath query patterns, and bi-directional traceability.                                                                          | Work Item Architecture Alignment |
| 2026-08-30 | 0.1.0   | Initial baseline outline of work item document types and metadata headers.                                                                                                                                                                                                      | Initial Specification            |
