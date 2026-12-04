<!-- GENERATED FILE. Do not edit by hand. Source: backlog.jsonl. Template: backlog.template.md. Script: scripts/backlog.mjs -->
# Product & Development Backlog

This document is the central ledger that tracks all work items for **`brevio` (Token Optimized Software Harness)**.

A work item is the parent of all intent-driven SDLC documents. Each discrete unit of engineering work has its own work item file in this directory. The file name follows the pattern [`WORK-ITEM-###_{file-name-slug}.md`](README.md). Each file declares one intent. The index of work items is in [`backlog.jsonl`](backlog.jsonl). The script generates this file from that index.

For the work item lifecycle, the format standards, and the execution workflows, read the [Backlog Documentation](README.md).

---

## Backlog Metrics

| Total Work Items | Backlog | Planned | Ready | In Progress | In Review | Done | Blocked |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| 5 | 0 | 0 | 2 | 0 | 0 | 3 | 0 |

---

## Active & Planned Work Items

> Work items are sorted by Active Date, ascending. The work item that is active for the longest time is first. Work items in `BACKLOG` with `—` are last, sorted by Created Date, ascending. If two rows are equal, the ID decides the order.

| ID | Title | Status | Priority | Domain | Autonomy Tier | Assignee | Target Release | Active | Last Updated |
|:---|:---|:---|:---|:---|:---|:---|:---|:---:|:---|
| [`WORK-ITEM-004`](WORK-ITEM-004_intent-ledger-engine-and-brevio-work-item-commands.md) | Intent Ledger Engine and `brevio work-item` Commands | `READY` | `P1` | `Work Items` | `propose` | Unassigned | `v0.1.0` | 2026-12-04 | 2026-12-04 |
| [`WORK-ITEM-005`](WORK-ITEM-005_work-items-static-ui-templates-and-brevio-doc-new.md) | Work Items Static UI Templates and `brevio doc new` | `READY` | `P1` | `Static UI` | `propose` | Unassigned | `v0.1.0` | 2026-12-04 | 2026-12-04 |

---

## Completed & Archived Work Items

| ID | Title | Domain | Autonomy Tier | Resolution | Completed Date | Target Release |
|:---|:---|:---|:---|:---|:---|:---|
| [`WORK-ITEM-001`](WORK-ITEM-001_go-project-skeleton-and-brevio-init-command.md) | Go Project Skeleton and brevio init Command | `CLI` | `propose` | `DONE` | 2026-11-04 | `v0.1.0` |
| [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) | Core Document Engine and brevio doc Commands | `Core` | `propose` | `DONE` | 2026-12-03 | `v0.1.0` |
| [`WORK-ITEM-003`](WORK-ITEM-003_work-tracking-system-and-brevio-wts-commands.md) | Work Tracking System and `brevio wts` Commands | `CLI` | `propose` | `DONE` | 2026-12-04 | `v0.1.0` |

---

## How to Register a New Work Item

> [!TIP]
> Never edit this file by hand. Each time `backlog.jsonl` changes, the script `backlog/scripts/backlog.mjs` rebuilds this file. To create a work item, run `/create-work-item` (or give the task to `backlog-manager`). To change its status, run `/update-work-item-status`. To report drift and apply bulk edits, run `/update-backlog`.

To register a work item manually:
1. Allocate the next ID. Run `node backlog/scripts/backlog.mjs next-id`.
2. Create the file. Copy [`template.md`](template.md) to `WORK-ITEM-###_{file-name-slug}.md` in this directory.
3. Declare the intent. Fill in the declared intent, invariants, boundary envelope, evidence requirements, and autonomy tier.
4. Register the record. Run `node backlog/scripts/backlog.mjs add --title "..." --domain CLI`. The script adds the line to `backlog.jsonl` and rebuilds this file.
5. Keep the lifecycle state current. As the work item moves from `READY` &rarr; `IN_PROGRESS` &rarr; `IN_REVIEW` &rarr; `DONE`, run `node backlog/scripts/backlog.mjs edit --id N --status IN_PROGRESS`.
6. Archive on completion. When you set the status to `DONE` or `CANCELLED`, the row moves to the Completed & Archived Work Items table.
