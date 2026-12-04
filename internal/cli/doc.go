package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Equitable-Innovations/brevio/internal/doc"
	"github.com/Equitable-Innovations/brevio/internal/schema"
	"github.com/Equitable-Innovations/brevio/internal/xhtml"
)

const (
	flagFile  = "file"
	flagType  = "type"
	flagXPath = "xpath"
	flagJQ    = "jq"

	invalidDocumentName = "invalid_document"
	unknownDocTypeName  = "unknown_doc_type"
)

// newDocCommand builds the doc group. Its commands only read files, so they need no workspace.
func newDocCommand(env Env) *cobra.Command {
	group := &cobra.Command{
		Use:   "doc",
		Short: "Check and query document files",
		Args:  noExtraArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	group.AddCommand(newDocValidateCommand(env), newDocQueryCommand(env), newDocSchemaCommand(env))
	return group
}

func newDocValidateCommand(env Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Check an XHTML document against the baseline rules",
		Args:  noExtraArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, err := requiredFile(cmd)
			if err != nil {
				return err
			}
			return runValidate(cmd, env, file)
		},
	}
	cmd.Flags().String(flagFile, "", "path of the document, relative to the working directory")
	return cmd
}

func newDocQueryCommand(env Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "Print the fragments of a document that match an XPath or jq expression",
		Args:  noExtraArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, err := requiredFile(cmd)
			if err != nil {
				return err
			}
			return runQuery(cmd, env, file)
		},
	}
	cmd.Flags().String(flagFile, "", "path of the document, relative to the working directory")
	cmd.Flags().String(flagXPath, "", "XPath 1.0 expression, for an XHTML file")
	cmd.Flags().String(flagJQ, "", "jq expression, for a JSON or JSONL file")
	return cmd
}

func newDocSchemaCommand(env Env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Print the schema of a document type",
		Args:  noExtraArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			key, _ := cmd.Flags().GetString(flagType)
			if key == "" {
				return usageError(errors.New("--type is required"))
			}
			return runSchema(cmd, env, key)
		},
	}
	cmd.Flags().String(flagType, "", "document type key")
	return cmd
}

// requiredFile checks that --file is set. cobra returns a plain error for a missing
// required flag, and a plain error exits with code 1, so the check lives here.
func requiredFile(cmd *cobra.Command) (string, error) {
	file, _ := cmd.Flags().GetString(flagFile)
	if file == "" {
		return "", usageError(errors.New("--file is required"))
	}
	return file, nil
}

// printerFor builds the printer from the global flags.
func printerFor(cmd *cobra.Command, env Env) (*Printer, error) {
	global := cmd.Root()
	format, err := ParseFormat(flagValue(global, flagFormat), env.IsTerminal)
	if err != nil {
		return nil, err
	}
	quiet, _ := global.PersistentFlags().GetBool(flagQuiet)
	return NewPrinter(env, format, quiet), nil
}

func resolveFile(env Env, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(env.WorkDir, file)
}

// docError maps an error of the doc package to an exit code.
func docError(err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist), errors.Is(err, xhtml.ErrBadXPath), errors.Is(err, doc.ErrBadJQ),
		errors.Is(err, doc.ErrJQRuntime):
		return usageError(err)
	case errors.Is(err, doc.ErrInvalidDocument):
		return &ExitError{Code: ExitInvalidDocument, Name: invalidDocumentName, Err: err}
	}
	return &ExitError{Code: ExitFailure, Name: unexpectedErrorName, Err: err}
}

func runValidate(cmd *cobra.Command, env Env, file string) error {
	printer, err := printerFor(cmd, env)
	if err != nil {
		return err
	}
	report, err := doc.Validate(resolveFile(env, file))
	if err != nil {
		return docError(err)
	}
	if !report.Valid() {
		return &ExitError{
			Code:   ExitInvalidDocument,
			Name:   invalidDocumentName,
			Err:    errors.New(file + " is not valid:\n" + strings.Join(report.Problems, "\n")),
			Fields: map[string]any{"problems": report.Problems},
		}
	}
	return printer.Success("Valid: "+file, map[string]any{"file": file, "valid": true})
}

func runQuery(cmd *cobra.Command, env Env, file string) error {
	flags := cmd.Flags()
	xpathGiven, jqGiven := flags.Changed(flagXPath), flags.Changed(flagJQ)
	if xpathGiven == jqGiven {
		return usageError(errors.New("give exactly one of --xpath and --jq"))
	}
	printer, err := printerFor(cmd, env)
	if err != nil {
		return err
	}
	path := resolveFile(env, file)
	if xpathGiven {
		expr, _ := flags.GetString(flagXPath)
		matches, err := doc.QueryXPath(path, expr)
		if err != nil {
			return docError(err)
		}
		values := make([]any, len(matches))
		for i, m := range matches {
			values[i] = m
		}
		return printMatches(printer, values)
	}
	expr, _ := flags.GetString(flagJQ)
	values, err := doc.QueryJQ(path, expr)
	if err != nil {
		return docError(err)
	}
	return printMatches(printer, values)
}

// printMatches prints one line per match. A string prints raw in text mode.
// Other values print as compact JSON.
func printMatches(printer *Printer, values []any) error {
	for _, v := range values {
		text, err := matchText(v)
		if err != nil {
			return err
		}
		if err := printer.Data(text, map[string]any{"match": v}); err != nil {
			return err
		}
	}
	return nil
}

func matchText(v any) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return "", &ExitError{Code: ExitFailure, Name: unexpectedErrorName, Err: err}
	}
	return string(data), nil
}

// metaRule is one entry of requiredMeta.
type metaRule struct {
	Name   string   `json:"name"`
	Rule   string   `json:"rule"`
	Values []string `json:"values,omitempty"`
}

type schemaOutput struct {
	Type          string     `json:"type"`
	Name          string     `json:"name"`
	Format        string     `json:"format"`
	Domain        string     `json:"domain"`
	FileName      string     `json:"fileName"`
	Specification string     `json:"specification"`
	RequiredMeta  []metaRule `json:"requiredMeta,omitempty"`
}

func runSchema(cmd *cobra.Command, env Env, key string) error {
	printer, err := printerFor(cmd, env)
	if err != nil {
		return err
	}
	t, err := schema.Lookup(key)
	if err != nil {
		return &ExitError{Code: ExitUsage, Name: unknownDocTypeName, Err: err}
	}
	out := schemaOutput{
		Type: t.Key, Name: t.Name, Format: string(t.Format), Domain: t.Domain,
		FileName: t.FileName, Specification: t.Specification,
	}
	if t.Format == schema.FormatXHTML {
		out.RequiredMeta = requiredMeta(t)
	}
	return printer.Success(schemaText(out), out)
}

// requiredMeta lists the baseline rules for an XHTML type, in the order of the baseline tags.
func requiredMeta(t schema.Type) []metaRule {
	var out []metaRule
	for _, r := range schema.BaselineRules(t) {
		out = append(out, metaRule{Name: r.Name, Rule: r.Kind, Values: r.Values})
	}
	return out
}

func schemaText(s schemaOutput) string {
	lines := []string{
		"type: " + s.Type,
		"name: " + s.Name,
		"format: " + s.Format,
		"domain: " + s.Domain,
		"fileName: " + s.FileName,
		"specification: " + s.Specification,
	}
	for _, m := range s.RequiredMeta {
		line := fmt.Sprintf("meta %s: %s", m.Name, m.Rule)
		if len(m.Values) > 0 {
			line += " " + strings.Join(m.Values, ", ")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
