package cli

import (
	"errors"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Equitable-Innovations/brevio/internal/wts"
)

const (
	flagTitle      = "title"
	flagSlug       = "slug"
	flagPriority   = "priority"
	flagDomain     = "domain"
	flagTier       = "tier"
	flagAssignee   = "assignee"
	flagMilestone  = "milestone"
	flagEpic       = "epic"
	flagImplements = "implements"
	flagID         = "id"
	flagStatus     = "status"
	flagKeepFile   = "keep-file"

	flagConfirmSkip  = "confirm-skip"
	flagHumanApprove = "human-approve"

	unknownWorkItemName = "unknown_work_item"
	lineBreak           = "\n" // joins the lines of a multi-line message
	gateFailedName      = "gate_failed"
	driftName           = "drift"
	lockConflictName    = "lock_conflict"
)

// newWTSCommand builds the wts group. Each subcommand only parses flags, calls the service and
// prints. The rules live in internal/wts.
func newWTSCommand(env Env) *cobra.Command {
	group := &cobra.Command{
		Use:   "wts",
		Short: "Track work items in .brevio/wts/",
		Args:  noExtraArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	group.AddCommand(
		newWTSNextIDCommand(env), newWTSAddCommand(env), newWTSEditCommand(env),
		newWTSRemoveCommand(env), newWTSGenerateCommand(env), newWTSListCommand(env),
		newWTSCheckCommand(env),
	)
	return group
}

// wtsRun is the body of a subcommand. It gets the service, the printer and the workspace root.
type wtsRun func(cmd *cobra.Command, svc *wts.Service, p *Printer, root string) error

// wtsCommand builds a subcommand and wraps run with the shared setup: load the workspace, build
// the service and the printer, and map the errors of the wts package to exit codes.
func wtsCommand(env Env, use, short string, setFlags func(*cobra.Command), run wtsRun) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  noExtraArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			printer, err := printerFor(cmd, env)
			if err != nil {
				return err
			}
			root, _, err := loadWorkspace(cmd.Root(), env)
			if err != nil {
				return err
			}
			return wtsError(run(cmd, wts.New(root, wts.Options{}), printer, root))
		},
	}
	if setFlags != nil {
		setFlags(cmd)
	}
	return cmd
}

func newWTSNextIDCommand(env Env) *cobra.Command {
	return wtsCommand(env, "next-id", "Print the next free work item ID", nil,
		func(_ *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			id, err := svc.NextID()
			if err != nil {
				return err
			}
			return p.Data(id, map[string]any{"id": id})
		})
}

func newWTSCheckCommand(env Env) *cobra.Command {
	return wtsCommand(env, "check", "Check the work items for drift", nil,
		func(_ *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			report, err := svc.Check()
			if err != nil {
				return err
			}
			warnings := make([]string, len(report.Warnings))
			for i, w := range report.Warnings {
				warnings[i] = "warning: " + w
			}
			if len(report.Problems) > 0 {
				lines := append(slices.Clone(report.Problems), warnings...)
				return &ExitError{
					Code: ExitDrift, Name: driftName, Err: errors.New(strings.Join(lines, lineBreak)),
					Fields: map[string]any{"problems": report.Problems, "warnings": report.Warnings},
				}
			}
			text := strings.Join(append([]string{"No drift."}, warnings...), lineBreak)
			return p.Success(text, map[string]any{"problems": report.Problems, "warnings": report.Warnings})
		})
}

func newWTSGenerateCommand(env Env) *cobra.Command {
	return wtsCommand(env, "generate", "Rebuild backlog.md from backlog.jsonl", nil,
		func(_ *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			if err := svc.Generate(); err != nil {
				return err
			}
			file := wts.RelDir + "/backlog.md"
			return p.Success("Generated "+file, map[string]any{"file": file})
		})
}

func newWTSListCommand(env Env) *cobra.Command {
	return wtsCommand(env, "list", "Print the work items as JSON lines",
		func(cmd *cobra.Command) {
			cmd.Flags().String(flagStatus, "", "only work items with this status")
			cmd.Flags().String(flagID, "", "only the work item with this ID")
		},
		func(cmd *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			status, _ := cmd.Flags().GetString(flagStatus)
			id, _ := cmd.Flags().GetString(flagID)
			records, err := svc.List(wts.Filter{Status: status, ID: id})
			if err != nil {
				return err
			}
			for _, r := range records {
				data, err := wts.EncodeRecord(r)
				if err != nil {
					return err
				}
				// The spec defines the output as JSON lines, so text mode prints the same line.
				if err := p.Data(data, r); err != nil {
					return err
				}
			}
			return nil
		})
}

// setFieldFlags registers the flags that add and edit share.
func setFieldFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String(flagTitle, "", "title of the work item")
	f.String(flagSlug, "", "slug for the file name (default: from the title)")
	f.String(flagPriority, "", "priority: P0 to P3")
	f.String(flagDomain, "", "domain: CLI, MCP, Static UI, Work Items, Wiki, OpenAPI or Core")
	f.String(flagTier, "", "autonomy tier: observe, propose, change-with-review or scoped-automation")
	f.String(flagAssignee, "", "assignee")
	f.String(flagMilestone, "", "target milestone")
	f.String(flagEpic, "", "epic ID")
	f.String(flagImplements, "", "comma-separated IDs that the work item implements")
}

func newWTSAddCommand(env Env) *cobra.Command {
	return wtsCommand(env, "add", "Add a work item",
		setFieldFlags,
		func(cmd *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			f := cmd.Flags()
			title, _ := f.GetString(flagTitle)
			if title == "" {
				return usageError(errors.New("--title is required"))
			}
			in := wts.AddInput{Title: title}
			in.Slug, _ = f.GetString(flagSlug)
			in.Priority, _ = f.GetString(flagPriority)
			in.Domain, _ = f.GetString(flagDomain)
			in.Tier, _ = f.GetString(flagTier)
			in.Assignee, _ = f.GetString(flagAssignee)
			in.Milestone, _ = f.GetString(flagMilestone)
			in.Epic, _ = f.GetString(flagEpic)
			if f.Changed(flagImplements) {
				raw, _ := f.GetString(flagImplements)
				in.Implements = splitList(raw)
			}
			rec, err := svc.Add(in)
			if err != nil {
				return err
			}
			path := wts.RelDir + "/" + rec.FileName()
			return p.Success("Added "+rec.ID+": "+path, rec)
		})
}

func newWTSEditCommand(env Env) *cobra.Command {
	return wtsCommand(env, "edit", "Change fields of a work item",
		func(cmd *cobra.Command) {
			cmd.Flags().String(flagID, "", "ID of the work item")
			cmd.Flags().String(flagStatus, "", "new status; the READY and DONE gates apply")
			cmd.Flags().Bool(flagConfirmSkip, false, "allow a status change that is not a step of the lifecycle")
			cmd.Flags().Bool(flagHumanApprove, false, "approve the human-gate invariants of the DONE gate")
			setFieldFlags(cmd)
		},
		func(cmd *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			id, err := requiredID(cmd)
			if err != nil {
				return err
			}
			res, err := svc.Edit(editInput(cmd, id))
			if err != nil {
				return err
			}
			if len(res.Changed) == 0 {
				return p.Success("No change for "+res.Record.ID, res.Record)
			}
			return p.Success("Edited "+res.Record.ID+": "+strings.Join(res.Changed, ", "), res.Record)
		})
}

// editInput turns the flags that the person set into pointer fields. A flag that is not set
// stays nil, which means no change.
func editInput(cmd *cobra.Command, id string) wts.EditInput {
	f := cmd.Flags()
	text := func(name string) *string {
		if !f.Changed(name) {
			return nil
		}
		value, _ := f.GetString(name)
		return &value
	}
	in := wts.EditInput{
		ID: id, Title: text(flagTitle), Slug: text(flagSlug), Priority: text(flagPriority),
		Domain: text(flagDomain), Tier: text(flagTier), Assignee: text(flagAssignee),
		Milestone: text(flagMilestone), Epic: text(flagEpic), Status: text(flagStatus),
	}
	in.ConfirmSkip, _ = f.GetBool(flagConfirmSkip)
	in.HumanApprove, _ = f.GetBool(flagHumanApprove)
	if raw := text(flagImplements); raw != nil {
		list := splitList(*raw)
		in.Implements = &list
	}
	return in
}

func newWTSRemoveCommand(env Env) *cobra.Command {
	return wtsCommand(env, "remove", "Remove a work item from the index",
		func(cmd *cobra.Command) {
			cmd.Flags().String(flagID, "", "ID of the work item")
			cmd.Flags().Bool(flagKeepFile, false, "keep the work item file")
		},
		func(cmd *cobra.Command, svc *wts.Service, p *Printer, _ string) error {
			id, err := requiredID(cmd)
			if err != nil {
				return err
			}
			keep, _ := cmd.Flags().GetBool(flagKeepFile)
			res, err := svc.Remove(id, keep)
			if err != nil {
				return err
			}
			text := "Removed " + res.Record.ID + " (file kept)"
			if res.FileDeleted {
				text = "Removed " + res.Record.ID + " and deleted " + wts.RelDir + "/" + res.Record.FileName()
			}
			return p.Success(text, map[string]any{"id": res.Record.ID, "fileDeleted": res.FileDeleted})
		})
}

func requiredID(cmd *cobra.Command) (string, error) {
	id, _ := cmd.Flags().GetString(flagID)
	if id == "" {
		return "", usageError(errors.New("--id is required"))
	}
	return id, nil
}

// splitList splits a comma-separated flag value. An empty value gives an empty list.
func splitList(raw string) []string {
	items := []string{}
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			items = append(items, part)
		}
	}
	return items
}

// wtsError maps an error of the wts package to an exit code (see the error table of the plan).
// An error that already is an ExitError passes through.
func wtsError(err error) error {
	if err == nil {
		return nil
	}
	var exitErr *ExitError
	var invalid *wts.ValidationError
	var indexErr *wts.IndexError
	var missingRow *wts.MissingRowError
	var gate *wts.GateError
	switch {
	case errors.As(err, &exitErr):
		return err
	case errors.As(err, &invalid):
		return usageError(err)
	case errors.As(err, &gate):
		return &ExitError{
			Code: ExitGateFailed, Name: gateFailedName, Err: err,
			Fields: map[string]any{"gate": gate.Gate, "failures": gate.Failures},
		}
	case errors.Is(err, wts.ErrUnknownItem):
		return &ExitError{Code: ExitUsage, Name: unknownWorkItemName, Err: err}
	case errors.As(err, &indexErr), errors.As(err, &missingRow):
		return &ExitError{Code: ExitInvalidDocument, Name: invalidDocumentName, Err: err}
	case errors.Is(err, wts.ErrItemFileMissing):
		return &ExitError{Code: ExitDrift, Name: driftName, Err: err}
	case errors.Is(err, wts.ErrLocked):
		return &ExitError{Code: ExitConflict, Name: lockConflictName, Err: err}
	}
	return &ExitError{Code: ExitFailure, Name: unexpectedErrorName, Err: err}
}
