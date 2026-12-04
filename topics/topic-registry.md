# Topic Registry

This document is the central ledger that tracks all product ideation, architectural discussions, and design decisions
for **`brevio`**.

When someone proposes a new topic, or a topic changes state, update its entry in the registry below. For the topic
lifecycle, the template structure, and the conversion pipeline, read [topics/README.md](README.md).

---

## Registry Index

| ID | Title | Status | Facilitator | Target Build-Doc(s) | Last Updated |
|:---|:---|:---|:---|:---|:---|
| [`TOPIC-001`](TOPIC-001_report-documents-domain-definition.md) | Report Documents Domain Definition & Architecture | `REJECTED` | @team | — | 2026-11-02 |
| [`TOPIC-002`](TOPIC-002_wiki-documents-domain-definition.md) | Project Wiki Documents Domain Definition & Architecture | `GRADUATED` | @samsassin | [`build-docs/docs/wiki/README.md`](../build-docs/docs/wiki/README.md), [`build-docs/docs/README.md`](../build-docs/docs/README.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/mcp/README.md`](../build-docs/mcp/README.md), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md) | 2026-11-04 |
| [`TOPIC-003`](TOPIC-003_openapi-documents-rendering-and-storage.md) | OpenAPI Documents Rendering & Storage Architecture | `GRADUATED` | @samsassin | [`build-docs/docs/open-api/README.md`](../build-docs/docs/open-api/README.md), [`build-docs/docs/README.md`](../build-docs/docs/README.md) | 2026-11-04 |
| [`TOPIC-004`](TOPIC-004_sdk-api-documents-domain-definition.md) | SDK & Code API Documents Domain Definition & Architecture | `REJECTED` | @team | — | 2026-11-04 |
| [`TOPIC-005`](TOPIC-005_intent-based-sdlc-work-items.md) | Intent-Based SDLC Architecture & Work Item Transformation | `GRADUATED` | @architect | [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md), [`build-docs/docs/README.md`](../build-docs/docs/README.md), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md) | 2026-10-31 |
| [`TOPIC-006`](TOPIC-006_project-mgr-product-management-and-work-tracking.md) | Project Manager (project-mgr), Product Management and Work Tracking | `GRADUATED` | @samsassin | [`build-docs/project-mgr/README.md`](../build-docs/project-mgr/README.md), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/mcp/README.md`](../build-docs/mcp/README.md) | 2026-11-04 |
| [`TOPIC-007`](TOPIC-007_work-item-alignment-with-sdlc-playbook-intent-spec-plan.md) | Work Item Alignment with the SDLC Playbook Intent, Spec, and Plan | `GRADUATED` | @samsassin | [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md), [`build-docs/docs/README.md`](../build-docs/docs/README.md), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md) | 2026-11-25 |
| [`TOPIC-008`](TOPIC-008_wts-gate-flags-and-lock-path.md) | WTS Gate Flags and Lock Path | `GRADUATED` | @samsassin | [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) | 2026-12-03 |
| [`TOPIC-009`](TOPIC-009_intent-ledger-population-gates-and-mvp-cut.md) | Intent Ledger Population, Gate Recording, and MVP Cut | `GRADUATED` | @samsassin | [`build-docs/docs/work-items/intent-ledger.md`](../build-docs/docs/work-items/intent-ledger.md), [`build-docs/docs/work-items/README.md`](../build-docs/docs/work-items/README.md), [`build-docs/docs/work-items/intent-decomposition.md`](../build-docs/docs/work-items/intent-decomposition.md), [`build-docs/docs/work-items/sub-intent-specification.md`](../build-docs/docs/work-items/sub-intent-specification.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/commands.md`](../build-docs/commands.md), [`build-docs/mcp/README.md`](../build-docs/mcp/README.md), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) | 2026-12-04 |
| [`TOPIC-010`](TOPIC-010_brevio-doc-new-and-work-items-template-sections.md) | `brevio doc new` and Work Items Template Sections | `GRADUATED` | @samsassin | [`build-docs/cli/README.md`](../build-docs/cli/README.md), [`build-docs/commands.md`](../build-docs/commands.md), [`build-docs/static-ui/README.md`](../build-docs/static-ui/README.md), seven Work Items document specifications in [`build-docs/docs/work-items/`](../build-docs/docs/work-items/README.md) | 2026-12-04 |

---

## How to Register a New Topic

1. Allocate the next ID. Find the next sequential three-digit identifier (for example, `TOPIC-001`).
2. Create the topic file. Copy [topics/template.md](template.md) to `topics/TOPIC-###_<kebab-case-slug>.md`.
3. Add an entry to the table. Add a row to the Registry table above, with the status `PROPOSED`.
4. Keep the lifecycle state current. As the topic moves through `IN_DISCUSSION`, `DECIDED`, and at the end
   `GRADUATED` (or `DEFERRED` / `REJECTED`), update the status and the target build-docs.
5. Archive on graduation. When the topic is converted into specifications in
   [`build-docs/`](../build-docs/README.md), set its status to `GRADUATED`. Link directly to the new
   build-doc (s).
