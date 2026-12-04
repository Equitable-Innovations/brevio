# Static User Interface Specification

This directory (`build-docs/static-ui/`) specifies how `brevio` renders its user interface. It holds only technical
documentation, design requirements, component specifications, and template definitions for the product to build.

> [!NOTE]
> This directory does not contain the final product code, runtime assets, or production application bundles. It contains
the canonical specifications, design rules, and prototype examples that guide the development of the `brevio` static UI.

---

## Table of Contents

1. [Scope & Purpose](#scope--purpose)
2. [Target UI Architecture](#target-ui-architecture)
3. [Design System Specification](#design-system-specification)
4. [UI Component Specifications](#ui-component-specifications)
5. [Document Domain Integration (`build-docs/docs`)](#document-domain-integration-build-docsdocs)
6. [Document Templates Specification](#document-templates-specification)
7. [Rendering Engine & Header Specification](#rendering-engine--header-specification)
8. [Directory Content & Artifact Guidelines](#directory-content--artifact-guidelines)
9. [Rules & Constraints](#rules--constraints)
10. [Revisions](#revisions)

---

## Scope & Purpose

The specifications in this directory define how `brevio` will render local documentation as an interactive and fully
static user interface:

- Specification of UI Rendering: Describes how `brevio` will parse and style structured XHTML documents and show them to
  developers in a web browser.
- UI Component Catalog: Documents the standard custom web components (Material Design 3) that compose the UI views.
- Template Definitions: Defines the layout, structure, and component composition of the templates that render each
  document domain under [`build-docs/docs`](../docs/README.md).
- Prototyping & Reference Examples: Holds standalone reference examples (such as [
  `static-with-m3-example.html`](static-with-m3-example.html)). The examples make sure that layout patterns, web
  component behavior, and styling rules work before implementation.

---

## Target UI Architecture

The planned user interface that `brevio` builds must follow this architecture model:

- Completely Static: The UI needs no client-side compilation and no bundler at runtime. Pages are standard XHTML files
  that a browser runs. A user can open them directly through the `file://` protocol.
- Single-Pane Visualizer: One interface for navigation across all documentation domains. The domains are work items,
  the project manager, the project wiki, and OpenAPI contracts.
- Parseable Document Viewer: Each document has two purposes. It is a fully styled web page for developers. It is also a
  structured XML/XHTML document that LLM agents and the `brevio` CLI can query.

---

## Design System Specification

The user interface will use the Material Design 3 (M3) design system:

- Design System: [Material Design 3 (M3)](https://m3.material.io/)
- Component Implementation: [Material Web (`@material/web`)](https://material-web.dev/)
- Typography: [Roboto](https://fonts.google.com/specimen/Roboto) font family and standard M3 typescales
  (`md-typescale-display-*`, `md-typescale-headline-*`, `md-typescale-title-*`, `md-typescale-body-*`,
  `md-typescale-label-*`).
- Icons: [Material Symbols Outlined](https://fonts.google.com/icons).
- Color Roles & Theming: Standard M3 CSS custom properties (`--md-sys-color-surface`, `--md-sys-color-primary`,
  `--md-sys-color-outline`, and the other `--md-sys-color-*` roles) with dark and light themes.
- Context7 Library ID: `/material-components/material-web`

---

## UI Component Specifications

The planned UI uses standard Web Components (Custom Elements) from `@material/web`. The specifications define how
each documentation view uses each component:

### 1. Navigation & Structural Components

- Top App Bar (`md-elevation`): Anchors the document view. It shows the active work item ID, the document title,
  breadcrumbs, a search trigger, and a theme switcher.
- Navigation Rail & Drawer (`md-navigation-rail`, `md-navigation-drawer`): Left-hand navigation hierarchy. It switches
  between the top-level domains (Work Items, Project Manager, Wiki, OpenAPI).
- Tabs (`md-tabs`, `md-primary-tab`, `md-secondary-tab`): Horizontal switcher for multi-sub-intent workflows and unit
  suites. It also switches between the rendered view and the raw XHTML source.

### 2. Containers & Data Display

- Cards (`md-elevated-card`, `md-outlined-card`, `md-filled-card`): Primary building blocks that hold intents, strategy
  sections, unit goals, and metric blocks.
- Lists (`md-list`, `md-list-item`): Show invariant lists, dependency hierarchies, target scope lists, and sub-intent
  unit breakdowns.
- Dividers (`md-divider`): Separate the specification sections.

### 3. Metadata & Status Chips

- Chips & Chip Sets (`md-chip-set`, `md-assist-chip`, `md-filter-chip`): Show the document header metadata for fast
  inspection:
    - Status: `pending`, `in-progress`, `completed`, `failed`, `blocked`
    - Convergence: `declared`, `formulating`, `converging`, `verified`, `drift_detected`, `settled`
    - Autonomy tier: `observe`, `propose`, `change-with-review`, `scoped-automation`
    - Enforcement level: `advisory`, `build-gate`, `ci-gate`, `human-gate`
    - Priority: `critical`, `high`, `medium`, `low`
    - Verdicts: `pass`, `fail`
    - Classification: `intent-spec`, `solution-strategy`, `intent-unit-spec`, `unit-verification`, and the other `doc-type` values.

### 4. Interactive Controls

- Buttons (`md-filled-button`, `md-outlined-button`, `md-text-button`, `md-icon-button`): Actions to copy code snippets,
  jump to section anchors, expand collapsible blocks, and open diff inspections.
- Checkboxes (`md-checkbox`): Render acceptance criteria and verification checklists.
- Dialogs (`md-dialog`): Modal overlays to inspect raw telemetry data, conversation JSONL transcripts, or full git diffs.

### 5. Progress Indicators

- Progress Bars (`md-linear-progress`, `md-circular-progress`): Show convergence completion percentages for sub-intents,
  units, and test suites.

---

## Document Domain Integration (`build-docs/docs`)

The [
`build-docs/docs`](../docs/README.md) directory defines and governs the documents that the user interface shows. The UI
specification maps each document domain to its presentation mode:

| Document Domain            | Source Path in `build-docs/docs`                       | UI Presentation Specification                                                                                                                                                    |
|:---------------------------|:-------------------------------------------------------|:---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Work Items             | [`docs/work-items/`](../docs/work-items/README.md) | Multi-stage execution views for intents and invariants, solution strategies, decompositions, sub-intent and unit specifications, verification outputs, review findings, the lessons log, conversation logs, and telemetry. |
| Project Manager        | [`project-mgr/`](../project-mgr/README.md)             | Planning views for the PRD, the FSD, initiatives, epics, and milestones. Also the traceability matrix, the work item dependency graph, and the release gate results. |
| Project Wiki           | [`docs/wiki/`](../docs/wiki/README.md)                 | Structured documentation reader for team knowledge: project setup, coding standards, architecture decisions, and risk registries.                                                |
| OpenAPI Specifications | [`docs/open-api/`](../docs/open-api/README.md)         | Interactive endpoint explorer: HTTP method badges (for example `GET` and `POST`), path parameters, payload schemas, and response definitions.                                             |

---

## Document Templates Specification

`brevio` will generate and render each document type under [`build-docs/docs`](../docs/README.md) with a specific,
standard XHTML template.

### 1. Universal Base Shell Specification

All document templates inherit a standard XHTML shell:

- XML / XHTML Prolog: Strict XML declaration and XHTML namespace (`xmlns="http://www.w3.org/1999/xhtml"`).
- Standardized Metadata Header: The mandatory 7 baseline `<meta>` tags (`doc-id`, `doc-type`, `schema-version`,
  `domain`, `status`, `created-at`, `updated-at`) plus domain-specific metadata.
- Component Loader: Standard `<script type="importmap">` and an ES module script that imports `@material/web/all.js`.
- Semantic Structure: Semantic landmarks (`<header>`, `<nav>`, `<main>`, `<aside>`, `<footer>`) styled with M3
  typography and layout tokens.

```xhtml
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" lang="en">
<head>
    <meta charset="UTF-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
    <title>Work Item Specification</title>

    <!-- Universal Baseline Metadata Tags -->
    <meta name="doc-id" content="WI-20260830T170936Z:00:SPEC"/>
    <meta name="doc-type" content="intent-spec"/>
    <meta name="schema-version" content="1.0.0"/>
    <meta name="domain" content="work-items"/>
    <meta name="intent-id" content="20260830T170936Z_user_auth_service"/>
    <meta name="status" content="completed"/>
    <meta name="created-at" content="2026-08-30T17:10:00Z"/>
    <meta name="updated-at" content="2026-08-30T17:14:22Z"/>

    <!-- Design System Assets -->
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
<!-- Template body rendered using M3 components -->
</body>
</html>
```

Every Work Items XHTML template is also the source of the skeleton that `brevio doc new` writes. A skeleton holds the
base shell, the seven baseline tags, every domain tag of the type with `content=""`, and every section of the type. Each
section holds its `id`, its heading, and its empty structure: a table with its `id` and header row, an empty `md-list`,
or an empty card. A skeleton holds no placeholder text and no comments.

### 2. Domain-Specific Template Specifications

#### A. Intent Specification Template (`00_intent_spec.html`)

- Header Section: Shows the convergence status, risk class, priority, author, and acceptance record as chips.
- Intent Cards: One card each for the problem, the proposed outcome, and the affected users and systems, in the words
  of the originator.
- Constraint List: One `md-list-item` per constraint, with an out-of-scope chip where it applies.
- Open Question List: One `md-list-item` per question with its owner.

#### B. Solution Strategy Template (`01_solution_strategy.html`)

- Header Section: Shows the autonomy tier, risk class, open concern count, and acceptance record as chips.
- Solution Hypothesis: Visual diagrams, topology overviews, and component interaction maps.
- Requirement List: One `md-list-item` per requirement with its source section.
- Invariant List: One `md-list-item` per invariant with its shell command, enforcement level chip, and protective
  mechanism.
- Evidence Cards: One `<md-outlined-card>` per evidence requirement ID with its verification command and verdict.
- Open Question Resolution: Each question from the intent with a `resolved` or `carried-forward` chip.
- Interface Specifications: Endpoint and contract cards.
- Flagged Concerns: Concern list with policy owner and status chips.
- Decision Records: Micro-ADR cards, which include the options not chosen.

#### C. Intent Decomposition & Ledger Template (`02_intent_decomposition.html`, `03_intent_ledger.json`)

- Plan View: Files that change, order of work, risks, and proof in one panel.
- Component & Schema Models: Entity relationship tables, schema definitions, and module change cards.
- Plan Interrogation: Cards for what can break, the riskiest step, and the options not chosen.
- Convergence Overview: Sub-intent DAG, overall progress bar (`md-linear-progress`), and parallel branches. For the
  `light` layout, the unit list replaces the DAG.
- Sub-Intent Roadmap Table: Sequence, gating criteria, estimates, and unit summaries.
- Protected Resource Registry: List of protected paths and frozen contracts.
- Ledger Tree View: Interactive state machine view. It shows the real-time unit state, holds, gate verdicts, approver
  names, and relative file links.

#### C2. Intent Verification & Summary Templates (`03_intent_verification.html`, `04_intent_summary.html`, `05_intent_conversation_summary.html`)

- Intent Verification: Verification strategy card, evidence matrix table with a verdict chip per row, test suite cards
  with literal command output, quality gate and invariant monitor tables, manual check table, and the gating verdict
  chip.
- Intent Summary: Completion verdict chips, evidence traceability table, sub-intent rollup table, deliverables list,
  telemetry metric cards, and the pull request handoff card.
- Intent Conversation Summary: Decision table, planning telemetry metric cards, friction list, AI component improvement
  cards, and the handoff sign-off card.

#### D. Sub-Intent Templates (`sub_intent_spec.html`, `sub_intent_verification.html`, `sub_intent_summary.html`)

- Sub-Intent Specification: Scope boundaries, prerequisite checks, and the unit manifest.
- Sub-Intent Verification: Test suite outputs, cross-component invariant checks, and pass/fail verdict badges.
- Sub-Intent Summary: Verified milestones, execution duration, and roll-up metrics.

#### E. Unit Templates (`intent_unit_spec.html`, `verification.html`, `summary.html`)

- Intent Unit Specification: Unit goal, target scope chips, invariants, protected paths, and the verification
  contract.
- Unit Verification: Literal command output, exit codes, invariant audit, scope audit, and the verifier result.
- Unit Summary: Modified files manifest, git diff viewer, and pull request references.

#### F. Review & Lessons Templates (`07_review_findings.html`, `review_policy.html`, `lessons.html`)

- Review Findings: Severity summary and finding cards grouped by pass, with severity and status chips.
- Review Policy: Pass cards, severity definitions, nit cap, and reviewer modes.
- Lessons Log: Entry cards with the outcome chip and the eval case list.

#### G. Conversation & Metrics Templates (`conversation.jsonl`, `metrics.json`)

- Conversation Transcript Viewer: Structured dialogue stream. It highlights user prompts, model reasoning, and tool
  calls.
- Telemetry Dashboard: Metric cards for token usage (input/output/cached), latency, and model execution costs.

#### H. Project Manager Templates (`prd.html`, `fsd.html`, `initiatives/*.html`, `epics/*.html`, `milestones/*.html`, `traceability.html`)

- PRD and FSD Layout: Two-column reading layout with a sticky list of requirement identifiers. Each requirement is a
  `<section>` with an `id` equal to its identifier, such as `FSD-FR-204`.
- Epic and Initiative Layout: Header chips for status, parent, and milestone. A list of child work items with status
  chips.
- Milestone Board: Gate result cards for Completion, Convergence, Findings, Coverage, and Authorization, each with a
  pass or fail chip.
- Traceability Matrix: Table that shows each requirement with its epic, work items, and state chip (`unmapped`,
  `in-progress`, `verified`, `failing`).
- Dependency Graph: Diagram of `blocks` edges between work items. The diagram marks the work items that can start
  now.

#### I. Wiki Template (`wiki/*.html`)

- Documentation Layout: Two-column reading layout with a sticky table-of-contents navigation drawer and a main article
  container with styled callouts.
- Navigation Tree: The drawer groups pages into Core, Decisions, Risks, and Pages. The template builds the drawer in
  the browser from `.brevio/wiki/index.json`, so the page markup holds no navigation.
- State Display: Chips show a draft page and the status of an ADR. Banners show a page that needs a review and a
  superseded ADR. The [wiki specification](../docs/wiki/README.md#static-ui-rendering) defines the full rules.

#### J. OpenAPI Template (`open-api/*.html`)

- OpenAPI Layout: Endpoint cards grouped by tag with HTTP method chips (for example `GET` and `POST`), request schema tables,
  and response code accordions.

#### K. Report Template (`report/*.html`)

- Analytics Layout: KPI summary cards, test execution grids, token burn-down charts, and audit tables.

---

## Rendering Engine & Header Specification

Rendering needs no build-time compilation, because all templates specify an ES module importmap in the
`<head>` tag:

```xhtml

<head>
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
```

### Component Composition Example

This example shows the layout of an intent unit specification template with Material Web components:

```xhtml

<main class="brevio-doc-container">
    <header class="doc-header">
        <h1 class="md-typescale-headline-medium">Unit 001: Database Schema Migration</h1>
        <md-chip-set>
            <md-assist-chip label="Convergence: Verified"></md-assist-chip>
            <md-assist-chip label="Category: Database"></md-assist-chip>
            <md-assist-chip label="Sub-Intent: 01"></md-assist-chip>
        </md-chip-set>
    </header>

    <section class="doc-section">
        <md-outlined-card>
            <div class="card-content">
                <h2 class="md-typescale-title-medium">Verification Contract</h2>
                <md-list>
                    <md-list-item>
                        <md-checkbox slot="start" checked="checked"></md-checkbox>
                        <span slot="headline">Create user authentication tables</span>
                        <span slot="supporting-text">Schema defined in migrations/001_auth.sql</span>
                    </md-list-item>
                    <md-list-item>
                        <md-checkbox slot="start" checked="checked"></md-checkbox>
                        <span slot="headline">Add foreign key constraints</span>
                        <span slot="supporting-text">Enforce user_id relationships</span>
                    </md-list-item>
                </md-list>
            </div>
        </md-outlined-card>
    </section>
</main>
```

---

## Directory Content & Artifact Guidelines

The `build-docs/static-ui/` directory holds only documentation, specifications, and reference prototypes:

| File / Artifact                | Purpose                                                                                                  |
|:-------------------------------|:---------------------------------------------------------------------------------------------------------|
| `README.md`                    | Authoritative specification for the static UI architecture, components, and templates.                   |
| `static-with-m3-example.html`  | Minimal standalone reference prototype. It shows how M3 loads and renders in static XHTML.                |
| `*.md` specifications          | Additional detailed specifications for layout shells, theme tokens, and template contracts.              |
| `*.xhtml` prototypes / mockups | Reference mockups. They make sure that template layouts meet the XHTML and XSD constraints before implementation. |

> [!IMPORTANT]
> The final product code lives in the product codebase, not in this specification directory. Examples are the CLI code
that builds or serves templates, the bundled distribution assets, and the production UI code.

---

## Rules & Constraints

1. Strict XHTML Compliance: All HTML documents must be well-formed XHTML (`xmlns="http://www.w3.org/1999/xhtml"`).
2. XML Parser Interoperability: A standard XML parser must parse every document with no web browser environment.
3. XPath Queryable: All metadata, checklists, and document nodes must be addressable with XPath expressions.
4. XSD Conformance: Document structures must conform to their XML Schema Definitions (XSDs).
5. Zero Compile-Time Dependency: The UI must render directly in modern browsers with no client-side bundler, for
   example webpack or vite.
6. Local-First & Offline Capable: The UI must support offline viewing through local file access.
7. Current State Design: All documentation in this directory represents the current active specification. It contains
   no historical deliberations and no references to superseded decisions.

---

## Revisions

| Date       | Version | Description                                                                                                                                                         | Source                                  |
|:-----------|:--------|:--------------------------------------------------------------------------------------------------------------------------------------------------------------------|:----------------------------------------|
| 2026-12-04 | 0.8.0   | Added the skeleton rules of `brevio doc new` and the templates of the intent verification, intent summary, and intent conversation summary. | TOPIC-010 |
| 2026-11-25 | 0.7.1   | Rewrote the prose in plain English. No change to the design. | User request |
| 2026-11-04 | 0.7.0   | Added the navigation tree and the state display rules to the Wiki template. | TOPIC-002 |
| 2026-11-04 | 0.6.0   | Removed the SDK & API domain from the navigation rail, the domain integration table, and the template list. | TOPIC-004 |
| 2026-11-04 | 0.5.0   | Removed the local server from the static page statement and the offline viewing principle. | Removal of the REST API |
| 2026-11-25 | 0.4.1   | Updated the intent specification, solution strategy, and intent decomposition templates to the new document roles: intent cards, requirements, open question resolution, plan view, and plan interrogation. | TOPIC-007 |
| 2026-11-01 | 0.4.0   | Added the project manager presentation mode and the templates for the PRD, FSD, epics, milestones, traceability matrix, and dependency graph. | TOPIC-006 |
| 2026-10-31 | 0.3.0   | Renamed work item templates to the intent-based document set. Added convergence, autonomy tier, and enforcement level chips and the review and lessons templates. | TOPIC-005 |
| 2026-09-05 | 0.2.0   | Updated specification scope to clarify documentation-only purpose, detail M3 UI components, integrate with `build-docs/docs`, and define domain document templates. | [Build Docs UI Requirements](README.md) |
| 2026-08-30 | 0.1.0   | Initial baseline specification defining static UI concept, M3 design system, and core XHTML rules.                                                                  | Initial Design                          |