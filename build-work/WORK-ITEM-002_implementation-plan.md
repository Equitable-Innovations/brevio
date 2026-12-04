# WORK-ITEM-002 Implementation Plan: Core Document Engine and `brevio doc` Commands

| Metadata | Value |
| :--- | :--- |
| Work item | [`WORK-ITEM-002`](../backlog/WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) |
| Status | `pending` (a human has not accepted this plan) |
| Target frameworks | `go 1.26`, `cobra`, `github.com/antchfx/xmlquery`, `github.com/itchyny/gojq` |
| Implements | `EV-001`, `EV-002`, `EV-003`, `EV-004` |
| Open concerns | 0 (see [section 7](#7-flagged-concerns)) |
| Created | 2026-12-03 |

---

## 1. Solution Summary

The plan adds four internal packages and one command group. Each package has one reason to change. The CLI layer only
parses flags, maps errors to exit codes, and prints. The MCP server in Phase 4 can call the same packages.

```text
cmd/brevio/main.go
   v
internal/cli         doc group: validate, query, schema. Workspace helper. Error printer.
   |        \
   v         v
internal/doc        internal/schema
(Validate,          (46 types, baseline tag names,
 QueryXPath,         enums, value rules)
 QueryJQ)
   |   \__________________
   v                      v
internal/xhtml           gojq
(Parse, Document, Meta,
 SetMeta, Query, Write,
 RenderShell)
   v
xmlquery + encoding/xml

internal/workspace (FindRoot, LoadConfig), called only by internal/cli
```

The dependency direction is one way. `schema` imports nothing from this repository. `xhtml` imports nothing from this
repository. `doc` imports `xhtml` and `schema`. `cli` imports all of them.

---

## 2. Packages and Files

| Path | Responsibility | Main symbols |
| :--- | :--- | :--- |
| `internal/workspace/root.go` | Find the nearest parent directory that holds a `.brevio/` directory. | `FindRoot`, `ErrNotFound` |
| `internal/workspace/config.go` | Read `.brevio/brevio.config.json`. Accept any JSON object. Ignore unknown keys. | `Config`, `LoadConfig`, `ErrConfigMissing`, `ErrConfigInvalid` |
| `internal/xhtml/parse.go` | Parse bytes into a `Document`. Reject a document that is not well-formed or not XHTML. | `Parse`, `Document`, `ErrNotWellFormed`, `ErrNotXHTML`, `Namespace` |
| `internal/xhtml/serialize.go` | Write a `Document` or a node as XHTML that a browser also parses. | `(*Document).WriteTo` |
| `internal/xhtml/meta.go` | Read and write `<meta name content>` tags in `<head>`. | `(*Document).MetaValues`, `(*Document).SetMeta` |
| `internal/xhtml/query.go` | Run an XPath 1.0 expression. Return each result as a string. | `(*Document).Query`, `ErrBadXPath` |
| `internal/xhtml/shell.go`, `shell.html.tmpl` | Render the Universal Base Shell from an embedded `text/template`. | `RenderShell`, `ShellData`, `Meta` |
| `internal/schema/types.go` | Hold the 46 document types. Look up a type by its key. | `Type`, `Format`, `Types`, `Lookup`, `ErrUnknownType` |
| `internal/schema/baseline.go` | Hold the seven baseline tag names, the enums, and the value rules. Report each broken rule. | `BaselineTags`, `CheckBaseline`, `Problem` |
| `internal/doc/validate.go` | Read a file, parse it, and apply the baseline rules. | `Validate`, `Report` |
| `internal/doc/query.go` | Read a file and run an XPath or a jq expression on it. | `QueryXPath`, `QueryJQ`, `ErrBadJQ` |
| `internal/doc/testdata/` | Fixtures for the tests and for the evidence commands. | `valid.html`, `missing-doc-id.html`, `malformed.html`, `bad-status.html`, and more |
| `internal/cli/errors.go`, `output.go` | Let an `ExitError` carry extra JSON fields, such as `problems`. | `ExitError.Fields` |
| `internal/cli/workspace.go` | Resolve the workspace for a command that needs one. Map the errors to exit codes `2` and `3`. | `loadWorkspace` |
| `internal/cli/doc.go` | The `doc` command group and its three subcommands. | `newDocCommand` |
| `go.mod`, `go.sum` | Add `xmlquery` and `gojq`. | None |
| `CLAUDE.md` | List the new packages and commands. | None |

---

## 3. Design Details

### 3.1 Workspace root discovery and configuration loader (SI-1)

- `FindRoot(start string) (string, error)` makes `start` absolute. It walks up the parents until it finds a directory
  entry named `.brevio` that is a directory. At the file system root, it returns `ErrNotFound`.
- `LoadConfig(root string) (Config, error)` reads `.brevio/brevio.config.json`. A missing file returns
  `ErrConfigMissing`. The loader decodes into `map[string]json.RawMessage`, so any JSON object passes. Any other JSON
  value, or bad JSON, returns `ErrConfigInvalid`. `Config` is an empty struct now. Later work items add fields to it.
- If the user gives `--root`, `loadWorkspace` in `internal/cli` uses it. Otherwise it calls `FindRoot(env.WorkDir)`. If
  no `.brevio/` exists, it returns exit code `2` with the name `not_initialized` and the message
  `No .brevio/ directory found. Run brevio init.`. A config error returns exit code `3` with the name `invalid_config`.
- No command calls `loadWorkspace` in this work item. Its unit tests cover it, as the resolved open question requires.
  `brevio init` keeps its own root logic (`INV-003`).

### 3.2 Strict XHTML parser (SI-2)

`Parse` reads the whole input and runs two passes.

1. A strict token pass with `encoding/xml` (`Strict = true`, no `AutoClose`, no HTML entity map). It rejects mismatched
   tags, unknown entities such as `&nbsp;`, a second root element, and text outside the root. It makes sure that the
   root element is `html` in the namespace `http://www.w3.org/1999/xhtml`. The error names the line.
2. A tree pass with `xmlquery.Parse` on the same bytes. The tree is the input for XPath and for the meta reader.

The `<!DOCTYPE html>` line is a directive token. Both passes accept it. `Document` wraps the `xmlquery` root node, so
no `xmlquery` type leaks out of the package.

### 3.3 Serializer (SI-2)

The serializer writes `<!DOCTYPE html>` and then the tree. It does not write an XML declaration. The files are `.html`,
so a browser reads them with its HTML parser. The output must be valid for both parsers.

- The serializer writes each void element as `<meta ... />`. The void elements are `area`, `base`, `br`, `col`,
  `embed`, `hr`, `img`, `input`, `link`, `meta`, `source`, `track`, and `wbr`. Every other element gets an end tag,
  also an empty element. An HTML parser reads `<main/>` as an open tag, so this rule keeps the page layout correct.
- Text escapes `&`, `<`, and `>`. Attribute values escape `&`, `<`, and `"`. The serializer does not escape `'`. The
  text of a `<script>` element is raw text in HTML, so an entity such as `&#39;` there breaks the script.
- Comments are kept. Attributes keep their order and their prefixes.

`Query` uses the same serializer for element results. One escape function serves the serializer and the shell
template.

### 3.4 Baseline meta reader and writer (SI-2)

- `MetaValues(name) []string` returns the `content` of every `/html/head/meta[@name=name]`. A list, and not one value,
  lets the validator report a duplicate tag.
- `SetMeta(name, value) error` changes the `content` of the first matching tag. If no tag exists, it appends a new
  `<meta>` in the XHTML namespace to `<head>`. If `<head>` is missing, it returns an error.
- A round trip test parses `valid.html`, sets `status`, writes the document, parses the output, and reads the new value.

### 3.5 XPath query (SI-5)

- `Query(expr) ([]string, error)` compiles the expression with `antchfx/xpath`. A compile error returns `ErrBadXPath`.
- A node-set result gives one string per node. An attribute gives its value. A text node gives its text. An element
  gives its serialized XHTML. A number, string, or boolean result, such as `count(//meta)`, gives one string.
- An unprefixed name matches the local name in any namespace. A test proves that `/html/head` matches the XHTML
  elements of `valid.html`.

### 3.6 Schema registry (SI-3)

`Type` holds `Key`, `Name`, `Format` (`xhtml`, `json`, `jsonl`, `markdown`, `diff`), `Domain`, `FileName`, and
`Specification`. The registry is a Go slice literal in the order of `document-types.md`.

- The key of a type is its `doc-type` value. Fourteen types have no `doc-type`. Their key is the kebab-case form of
  the type name, for example `intent-ledger`, `wiki-index`, `api-catalog`, and `wts-backlog-index`. See `CONCERN-002`.
- `BaselineTags` lists the seven names in the order of `docs/README.md`.
- `CheckBaseline(values func(name string) []string) []Problem` applies the rules in table 3.7. It takes a function
  and not a `Document`, so `schema` does not depend on `xhtml`.

### 3.7 Validation rules (SI-4)

| Rule | Problem text (example) |
| :--- | :--- |
| The file is well-formed XML. | `not well-formed XML: line 12: element <p> closed by </div>` |
| The root element is `html` in the XHTML namespace. | `root element must be <html> in namespace http://www.w3.org/1999/xhtml` |
| Each baseline tag is present once and is not empty. | `missing <meta name="doc-id">`, `duplicate <meta name="status">` |
| `doc-type` is a registered XHTML type. | `unknown doc-type "foo"` |
| `domain` is one of `work-items`, `wiki`, `open-api`, `project-mgr`, and it equals the domain of the type. | `domain "wiki" does not match doc-type "intent-spec" (work-items)` |
| `status` is one of `pending`, `in-progress`, `completed`, `failed`, `blocked`. | `status "done" is not one of pending, in-progress, completed, failed, blocked` |
| `schema-version` matches the SemVer 2.0.0 pattern. | `schema-version "1.0" is not SemVer` |
| `created-at` and `updated-at` parse as RFC 3339 timestamps. RFC 3339 is the ISO-8601 profile that the examples use. | `created-at "2026-09-05" is not an ISO-8601 timestamp` |

A malformed document gives one problem and stops. A well-formed document gives every problem in one report. The rule
checks use only the standard library (`regexp`, `time`).

### 3.8 jq query (SI-5)

`QueryJQ(path, expr)` compiles the expression with `gojq`. A compile error returns `ErrBadJQ`. A `json.Decoder` reads
the file as a stream of JSON values. A JSON file is a stream of one value. A JSONL file is a stream of one value per
line. One code path serves both formats. The query runs on each value. Bad JSON is an invalid document. The
code does not set an environment loader or an input iterator, so `env` and `input` give the query no outside data.

### 3.9 Command surface (SI-4, SI-5)

All three subcommands take `--file` relative to `env.WorkDir`, so the tests do not depend on the process directory.
The commands need no workspace. They only read files (`INV-004`).

| Case | Exit | Error name |
| :--- | :--- | :--- |
| `--file` or `--type` is missing, both or neither of `--xpath` and `--jq` are given, or an extra argument is given | `2` | `invalid_argument` |
| The file does not exist | `2` | `invalid_argument` |
| The XPath or jq expression does not compile | `2` | `invalid_argument` |
| The document is not valid, or the JSON input is bad | `3` | `invalid_document` |
| `doc schema` names an unknown type | `2` | `unknown_doc_type` |
| A jq runtime error, or a read error | `1` | `unexpected_error` |

The commands check required flags in `RunE` and return `usageError`. `cobra` returns a plain error for
`MarkFlagRequired`, and a plain error exits with code `1`.

| Command | `text` output | `json` output |
| :--- | :--- | :--- |
| `doc validate`, valid | `Valid: <path>` | `{"file":"<path>","valid":true}` |
| `doc validate`, invalid (standard error) | `<path> is not valid:` and one problem per line | `{"error":"invalid_document","message":"...","problems":["..."]}` |
| `doc query --xpath` | One result per line | One `{"match":"..."}` object per line |
| `doc query --jq` | One result per line. A string prints raw. Other values print as compact JSON. | One `{"match":<value>}` object per line |
| `doc schema` | One `key: value` line per field and one line per baseline tag | One object: `type`, `name`, `format`, `domain`, `fileName`, `specification`, `requiredMeta` |

A query with no match prints nothing and exits with code `0`. `requiredMeta` is a list of objects with `name` and
`rule` (for example `{"name":"status","rule":"enum","values":["pending",...]}`). Non-XHTML types have no
`requiredMeta`.

The JSON error object for an invalid document needs a `problems` field. `ExitError` gets a new field,
`Fields map[string]any`. `Printer.Error` adds these fields to the JSON object. The CLI specification shows this shape
in its `gate_failed` example. The existing tests of the printer stay unchanged.

### 3.10 Universal Base Shell (SI-6)

`shell.html.tmpl` is the shell of `docs/README.md`, embedded with `//go:embed`. It starts with `<!DOCTYPE html>`. It
keeps the two font URLs, the `importmap`, and the module script. `ShellData` holds `Title` and `Meta []Meta`. The
template writes one `<meta>` per entry, in the order given.

The template uses `text/template` with the escape function of the serializer. Every value goes through that function.
A test renders a title with `<`, `&`, and `"` and makes sure that the output still parses.

The main test of SI-6 lives in `internal/doc`. It renders the shell with the seven baseline tags, writes it to a
temporary file, and calls `Validate`. The report must have no problem. A second test makes sure that the output
starts with `<!DOCTYPE html>` and has no `<?xml`.

---

## 4. Implementation Order

Each unit starts with a failing test (guideline 44). Each unit ends with `go build ./... && go vet ./... && go test
./...` exiting with code `0`.

| Unit | Sub-intent | Work | Tests first |
| :--- | :--- | :--- | :--- |
| `U-01` | SI-1 | `workspace.FindRoot` | Root in the start directory, in a parent, not found. A file named `.brevio` does not count. |
| `U-02` | SI-1 | `workspace.LoadConfig` | `{}` passes. Unknown keys pass. Missing file, `[]`, and bad JSON fail with the right error. |
| `U-03` | SI-1 | `cli.loadWorkspace` | `--root` wins. Discovery from a subdirectory. Exit `2` with `not_initialized`. Exit `3` with `invalid_config`. |
| `U-04` | SI-2 | Add `xmlquery`. `xhtml.Parse`. | Valid shell parses. Unclosed tag, `&nbsp;`, two roots, and a wrong namespace fail. `<!DOCTYPE html>` passes. |
| `U-05` | SI-2 | Serializer | Void elements self-close. `<main></main>` keeps its end tag. Script text keeps `'`. `&amp;` in an `href` survives a round trip. |
| `U-06` | SI-2 | `MetaValues`, `SetMeta` | Read, duplicate, update, insert, missing `<head>`. The meta round trip. |
| `U-07` | SI-3 | `schema.Types`, `Lookup` | Exactly 46 types. Unique keys. 32 XHTML types with a domain. `Lookup("intent-spec")` works. Unknown key fails. |
| `U-08` | SI-3 | `schema.CheckBaseline` | One test per row of table 3.7. |
| `U-09` | SI-4 | `doc.Validate` and the fixtures | `valid.html` passes. `missing-doc-id`, `malformed`, `bad-status`, `bad-semver`, `bad-date`, `wrong-domain` each give the expected problem. |
| `U-10` | SI-4 | `ExitError.Fields` in the printer | The JSON error object holds `problems`. Existing printer tests still pass. |
| `U-11` | SI-4 | `doc validate` and `doc schema` commands | Exit codes and output from table 3.9, in both formats. |
| `U-12` | SI-5 | Add `gojq`. `xhtml.Query`, `doc.QueryXPath`, `doc.QueryJQ`. | Attribute, element, and `count()` results. Unprefixed names. JSON and JSONL input. Bad expressions. |
| `U-13` | SI-5 | `doc query` command | Flag rules, exit codes, and output from table 3.9. |
| `U-14` | SI-6 | `xhtml.RenderShell` | The rendered shell passes `doc.Validate`. It starts with `<!DOCTYPE html>`. Escaping of the title. |
| `U-15` | Close-out | `CLAUDE.md`. Add the `INV-002` and `INV-004` steps to `ci.yml`. Run every `INV` and `EV` command. Commit the fixtures. | Not applicable |

`U-01` to `U-03`, `U-04` to `U-06`, and `U-07` to `U-08` have no dependency on each other. One person can do them in any
order. `U-09` needs `U-04`, `U-06`, and `U-08`. `U-12` needs `U-05`. `U-14` needs `U-05` and `U-09`.

---

## 5. Invariant Preservation

| Invariant | How the plan keeps it |
| :--- | :--- |
| `INV-001` | Every unit ends with `go build` and `go vet`. CI runs them on every push. |
| `INV-002` | No repository code calls `LoadURL` or imports `net/http`. `Parse` takes bytes, not a URL. No Go file, test files included, contains the three banned strings, because the scan reads all `.go` files. |
| `INV-003` | The plan does not change `internal/initcmd`. In `internal/cli`, it only adds files and the `Fields` field. The `init` tests stay unchanged. |
| `INV-004` | The `doc` services open files read-only. The fixtures must be committed before the invariant can pass, because it fails on untracked files under `internal`. |
| `INV-005` | The plan changes no file in `topics/` and no file in `build-docs/`. |

---

## 6. Evidence Traceability

| Evidence | Units | Fixtures |
| :--- | :--- | :--- |
| `EV-001` | `U-04`, `U-08`, `U-09`, `U-11` | `valid.html`, `missing-doc-id.html`, `malformed.html`, `bad-status.html` |
| `EV-002` | `U-12`, `U-13` | `valid.html` with `status` set to `completed`, `backlog/backlog.jsonl` |
| `EV-003` | `U-07`, `U-11` | None |
| `EV-004` | All units | All fixtures |

---

## 7. Flagged Concerns

On 2026-12-03, @samsassin accepted all three resolutions. The work item records them in its open questions.

| ID | Description | Resolution (`resolved`) |
| :--- | :--- | :--- |
| `CONCERN-001` | `EV-002` pipes `doc query --xpath` into `grep -qx completed`. In a pipe, the default format is `json`, so the output is `{"match":"completed"}` and the `grep` fails. | Add `--format text` to the XPath part of `EV-002`. The JSON output stays as the CLI specification requires. |
| `CONCERN-002` | `doc schema --type` takes a `doc-type`, but 14 of the 46 types have none. Type 40 (Traceability Matrix) is XHTML with no `doc-type`, but the baseline requires the tag. | Use a kebab-case key for the 14 types. Treat a `traceability.html` file as not registered until a topic gives it a `doc-type`. Capture this topic after the merge, because `INV-005` blocks changes to `topics/`. |
| `CONCERN-003` | `INV-002` and `INV-004` say `ci-gate`, but the CI workflow runs only build, vet, and test. | Add two steps to `.github/workflows/ci.yml` that run the two invariant commands. The work item now lists this file. |

---

## 8. Technical Decisions

- ADR-001, two parse passes. `encoding/xml` in strict mode gives exact well-formedness errors. `xmlquery` gives the
  XPath tree. Documents are small, so the second pass costs little (guideline 3).
- ADR-002, a custom serializer. The output must be valid XML and must also render in a browser HTML parser. A generic
  XML writer self-closes empty `<main>` elements and escapes `'` in scripts. Both break the page.
- ADR-003, `text/template` for the shell. `html/template` treats the `content` attribute of `<meta>` as an unsafe
  context, and it removes comments. The shared escape function gives the same safety with less surprise.
- ADR-004, one decoder for JSON and JSONL. A JSON stream decoder reads both formats, so the code needs no file
  extension rule.
- ADR-005, extra fields on `ExitError`. The invalid document error must list its problems. A general `Fields` map
  matches the `gate_failed` example in the CLI specification and serves later gates.

---

## 9. Guideline Check

Guidelines that shaped this plan:

- 1, 2, 4, 42: One small package per concern. `Config` has no fields yet. No `doc` wrapper for `schema.Lookup`. No
  per-type tag rules.
- 5: One escape function for the serializer and the shell. One list of baseline tag names in `schema`.
- 6, 7, 9: The engine packages hold logic. `internal/cli` holds only flags, error mapping, and printing.
- 8, 15: `schema` and `xhtml` import nothing from the repository. `Document` hides the `xmlquery` types.
  `CheckBaseline` takes a function, not a `Document`.
- 21: The namespace, the void elements, the enums, and the SemVer pattern are named values.
- 24, 25, 26: `Parse` fails at the first well-formedness error. Required flags are checked in `RunE`. Every error maps
  to one exit code.
- 29: `--file` resolves against `env.WorkDir`, not against the process directory.
- 32, 33, 44: Each unit starts with a failing test. Tests use `t.TempDir()` and fixtures, and run in any order.
- 39: No network code. jq gets no environment loader. The shell template escapes every value.
- 41: A human resolved the three concerns in section 7 before the build started.
- 43: `internal/initcmd`, `build-docs/`, and `topics/` stay unchanged.

Guidelines that the plan breaks:

- 12 (open/closed): `U-10` changes the working `ExitError` and `Printer.Error`. The JSON error object cannot carry a
  problem list without this change. The change only adds a field, and the existing tests stay unchanged.
- 2 (YAGNI): `loadWorkspace`, `FindRoot`, `LoadConfig`, and `SetMeta` have no caller in this work item. The work item
  keeps them in scope, as its resolved open question states.

---

## Revisions

| Date | Version | Description | Source |
| :--- | :--- | :--- | :--- |
| 2026-12-03 | 0.1.0 | Initial implementation plan for WORK-ITEM-002. | WORK-ITEM-002 |
| 2026-12-03 | 0.1.1 | Resolved the three flagged concerns. Added the CI steps to `U-15`. | WORK-ITEM-002 |
