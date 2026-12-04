package wts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/Equitable-Innovations/brevio/internal/storage"
)

const (
	brevioDirName = ".brevio"
	wtsDirName    = "wts"
	indexName     = "backlog.jsonl"
	viewName      = "backlog.md"
	lockName      = ".wts.lock"

	// RelDir is the directory of the work tracking system, relative to the workspace root.
	RelDir = brevioDirName + "/" + wtsDirName

	dirMode = 0o755

	// Defaults for the fields that `add` does not set.
	defaultPriority = PriorityP2
	defaultDomain   = DomainCore
	defaultTier     = TierPropose
	defaultAssignee = "Unassigned"
)

// itemFilePattern matches the name of a work item file and captures the ID.
var itemFilePattern = regexp.MustCompile(`^(WORK-ITEM-\d{3,})_.+\.md$`)

// Options holds the dependencies of a Service. A zero field gets the default.
type Options struct {
	Now    func() time.Time
	Lock   storage.LockPolicy
	Runner Runner // runs the DONE gate commands; the default is ShellRunner
}

// Service is the Work Tracking System. It has no cobra dependency.
type Service struct {
	root string
	dir  string
	opts Options
}

// New creates a Service for the workspace at root. All files live in <root>/.brevio/wts/.
func New(root string, opts Options) *Service {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Runner == nil {
		opts.Runner = ShellRunner{}
	}
	return &Service{root: root, dir: filepath.Join(root, brevioDirName, wtsDirName), opts: opts}
}

// Filter selects records for List. An empty field selects all.
type Filter struct {
	Status string
	ID     string
}

// AddInput holds the optional values of a new work item. An empty string or a nil slice
// selects the default.
type AddInput struct {
	Title      string
	Slug       string
	Priority   string
	Domain     string
	Tier       string
	Assignee   string
	Milestone  string
	Epic       string
	Implements []string
}

// EditInput holds the changes to a work item. A nil field means no change. ConfirmSkip allows
// a status change that is not a step of the lifecycle. HumanApprove approves the human-gate
// invariants of the DONE gate; only the CLI flag sets it (guideline 39).
type EditInput struct {
	ID           string
	Status       *string
	ConfirmSkip  bool
	HumanApprove bool
	Title        *string
	Slug         *string
	Priority     *string
	Domain       *string
	Tier         *string
	Assignee     *string
	Milestone    *string
	Epic         *string
	Implements   *[]string
}

// EditResult is the record after an edit and the names of the fields that changed.
type EditResult struct {
	Record  Record
	Changed []string
}

// RemoveResult is the removed record and whether its file was deleted.
type RemoveResult struct {
	Record      Record
	FileDeleted bool
}

func (s *Service) indexPath() string { return filepath.Join(s.dir, indexName) }

func (s *Service) today() string { return s.opts.Now().Format(dateLayout) }

// NextID returns the highest ID number in the index and in the file names, plus one.
func (s *Service) NextID() (string, error) {
	records, err := readIndex(s.indexPath())
	if err != nil {
		return "", err
	}
	return s.nextID(records)
}

func (s *Service) nextID(records []Record) (string, error) {
	highest := 0
	for _, r := range records {
		highest = max(highest, idNumber(r.ID))
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		if m := itemFilePattern.FindStringSubmatch(e.Name()); m != nil {
			highest = max(highest, idNumber(m[1]))
		}
	}
	return FormatID(highest + 1), nil
}

// List returns the records in ID order. It takes no lock, because it only reads.
func (s *Service) List(f Filter) ([]Record, error) {
	var wantStatus Status
	if f.Status != "" {
		var err error
		if wantStatus, err = ParseStatus(f.Status); err != nil {
			return nil, invalid(err)
		}
	}
	wantID := -1
	if f.ID != "" {
		var err error
		if wantID, err = ParseID(f.ID); err != nil {
			return nil, invalid(err)
		}
	}
	records, err := readIndex(s.indexPath())
	if err != nil {
		return nil, err
	}
	records = selectRecords(records, func(r Record) bool {
		return (wantStatus == "" || r.Status == wantStatus) && (wantID < 0 || idNumber(r.ID) == wantID)
	})
	slices.SortStableFunc(records, byID)
	return records, nil
}

// Generate rebuilds backlog.md from the index.
func (s *Service) Generate() error {
	return s.write(func() ([]storage.Op, error) {
		records, err := readIndex(s.indexPath())
		if err != nil {
			return nil, err
		}
		return s.viewOps(records)
	})
}

// Add creates a work item: its file, its index line, the view and any missing template.
func (s *Service) Add(in AddInput) (Record, error) {
	var rec Record
	err := s.write(func() ([]storage.Op, error) {
		records, err := readIndex(s.indexPath())
		if err != nil {
			return nil, err
		}
		id, err := s.nextID(records)
		if err != nil {
			return nil, err
		}
		if rec, err = s.newRecord(id, in); err != nil {
			return nil, err
		}
		path := filepath.Join(s.dir, rec.FileName())
		if _, err := os.Stat(path); err == nil {
			return nil, fmt.Errorf("work item file %s exists already", rec.FileName())
		}
		template, err := loadTemplate(s.dir, templateName)
		if err != nil {
			return nil, err
		}
		text, err := renderItem(template, rec)
		if err != nil {
			return nil, err
		}
		ops, err := s.indexOps(append(records, rec))
		if err != nil {
			return nil, err
		}
		return append([]storage.Op{{Path: path, Data: []byte(text)}}, ops...), nil
	})
	return rec, err
}

// newRecord builds a valid record from the input, the defaults and today's date.
func (s *Service) newRecord(id string, in AddInput) (Record, error) {
	rec := Record{
		ID: id, Title: in.Title, Slug: in.Slug, Status: StatusBacklog,
		Priority: defaultPriority, Domain: defaultDomain, Tier: defaultTier,
		Assignee: defaultAssignee, Milestone: Dash, Epic: Dash, Implements: []string{},
		Created: s.today(), Active: Dash, Updated: s.today(), Completed: Dash,
	}
	if rec.Slug == "" {
		rec.Slug = Slugify(in.Title)
	}
	var err error
	if in.Priority != "" {
		if rec.Priority, err = ParsePriority(in.Priority); err != nil {
			return Record{}, invalid(err)
		}
	}
	if in.Domain != "" {
		if rec.Domain, err = ParseDomain(in.Domain); err != nil {
			return Record{}, invalid(err)
		}
	}
	if in.Tier != "" {
		if rec.Tier, err = ParseTier(in.Tier); err != nil {
			return Record{}, invalid(err)
		}
	}
	setIfGiven(&rec.Assignee, in.Assignee)
	setIfGiven(&rec.Milestone, in.Milestone)
	setIfGiven(&rec.Epic, in.Epic)
	if in.Implements != nil {
		rec.Implements = in.Implements
	}
	if err := rec.Validate(); err != nil {
		return Record{}, invalid(err)
	}
	return rec, nil
}

func setIfGiven(target *string, value string) {
	if value != "" {
		*target = value
	}
}

// Edit changes fields of a work item. If nothing changes, it writes nothing.
func (s *Service) Edit(in EditInput) (EditResult, error) {
	number, err := ParseID(in.ID)
	if err != nil {
		return EditResult{}, invalid(err)
	}
	var result EditResult
	err = s.write(func() ([]storage.Op, error) {
		records, at, err := s.find(number)
		if err != nil {
			return nil, err
		}
		old := records[at]
		oldPath := filepath.Join(s.dir, old.FileName())
		text, err := readItemFile(oldPath)
		if err != nil {
			return nil, err
		}
		next, err := s.applyEdit(old, in)
		if err != nil {
			return nil, err
		}
		if next, err = s.applyLifecycle(next, text, in); err != nil {
			return nil, err
		}
		result = EditResult{Record: next, Changed: changedFields(old, next)}
		if len(result.Changed) == 0 {
			return nil, nil
		}
		next.Updated = s.today()
		result.Record = next
		if text, err = rewriteItem(text, old, next); err != nil {
			return nil, err
		}
		records[at] = next
		ops, err := s.indexOps(records)
		if err != nil {
			return nil, err
		}
		newPath := filepath.Join(s.dir, next.FileName())
		if newPath != oldPath {
			if _, err := os.Stat(newPath); err == nil {
				return nil, fmt.Errorf("work item file %s exists already", next.FileName())
			}
			ops = append(ops, storage.Op{Path: oldPath, Delete: true})
		}
		return append([]storage.Op{{Path: newPath, Data: []byte(text)}}, ops...), nil
	})
	return result, err
}

func readItemFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w: %s", ErrItemFileMissing, filepath.Base(path))
	}
	return string(data), err
}

// rewriteItem changes only the rows and the title line that the edit touches.
func rewriteItem(text string, old, next Record) (string, error) {
	var err error
	if old.Title != next.Title {
		if text, err = setTitle(text, next); err != nil {
			return "", err
		}
	}
	return setRows(text, changedRows(old, next))
}

// applyEdit returns a validated copy of old with the changes of the input.
func (s *Service) applyEdit(old Record, in EditInput) (Record, error) {
	next := old
	var err error
	setIfPresent(&next.Title, in.Title)
	setIfPresent(&next.Slug, in.Slug)
	setIfPresent(&next.Assignee, in.Assignee)
	setIfPresent(&next.Milestone, in.Milestone)
	if in.Epic != nil {
		next.Epic = *in.Epic
		if next.Epic == "" {
			next.Epic = Dash
		}
	}
	if in.Implements != nil {
		next.Implements = slices.Clone(*in.Implements)
	}
	if in.Priority != nil {
		if next.Priority, err = ParsePriority(*in.Priority); err != nil {
			return Record{}, invalid(err)
		}
	}
	if in.Domain != nil {
		if next.Domain, err = ParseDomain(*in.Domain); err != nil {
			return Record{}, invalid(err)
		}
	}
	if in.Tier != nil {
		if next.Tier, err = ParseTier(*in.Tier); err != nil {
			return Record{}, invalid(err)
		}
	}
	if err := next.Validate(); err != nil {
		return Record{}, invalid(err)
	}
	return next, nil
}

// applyLifecycle applies the status of the input, if it has one: the transition rule, then the
// gate of the target status, then the date stamps. It runs before any write, so a failed gate
// changes no file. text is the work item file as it is now.
func (s *Service) applyLifecycle(next Record, text string, in EditInput) (Record, error) {
	if in.Status == nil {
		return next, nil
	}
	to, err := ParseStatus(*in.Status)
	if err != nil {
		return Record{}, invalid(err)
	}
	if to == next.Status {
		return next, nil
	}
	if err := transition(next.Status, to, in.ConfirmSkip); err != nil {
		return Record{}, err
	}
	if err := checkGate(to, text, s.root, in.HumanApprove, s.opts.Runner); err != nil {
		return Record{}, err
	}
	return applyStatus(next, to, s.today()), nil
}

func setIfPresent(target *string, value *string) {
	if value != nil {
		*target = *value
	}
}

// changedFields names the fields that differ, in record order.
func changedFields(old, next Record) []string {
	var names []string
	add := func(name string, differs bool) {
		if differs {
			names = append(names, name)
		}
	}
	if old.Status != next.Status {
		names = append(names, fmt.Sprintf("status %s -> %s", old.Status, next.Status))
	}
	add("title", old.Title != next.Title)
	add("slug", old.Slug != next.Slug)
	add("priority", old.Priority != next.Priority)
	add("domain", old.Domain != next.Domain)
	add("tier", old.Tier != next.Tier)
	add("assignee", old.Assignee != next.Assignee)
	add("milestone", old.Milestone != next.Milestone)
	add("epic", old.Epic != next.Epic)
	add("implements", !slices.Equal(old.Implements, next.Implements))
	return names
}

// Remove deletes the record, and its file unless keepFile is true. A missing file is no error.
func (s *Service) Remove(id string, keepFile bool) (RemoveResult, error) {
	number, err := ParseID(id)
	if err != nil {
		return RemoveResult{}, invalid(err)
	}
	var result RemoveResult
	err = s.write(func() ([]storage.Op, error) {
		records, at, err := s.find(number)
		if err != nil {
			return nil, err
		}
		result.Record = records[at]
		ops, err := s.indexOps(slices.Delete(records, at, at+1))
		if err != nil {
			return nil, err
		}
		path := filepath.Join(s.dir, result.Record.FileName())
		if _, statErr := os.Stat(path); !keepFile && statErr == nil {
			result.FileDeleted = true
			ops = append(ops, storage.Op{Path: path, Delete: true})
		}
		return ops, nil
	})
	if err != nil {
		result.FileDeleted = false
	}
	return result, err
}

// find reads the index and returns it with the position of the record that has the number.
func (s *Service) find(number int) ([]Record, int, error) {
	records, err := readIndex(s.indexPath())
	if err != nil {
		return nil, 0, err
	}
	at := slices.IndexFunc(records, func(r Record) bool { return idNumber(r.ID) == number })
	if at < 0 {
		return nil, 0, fmt.Errorf("%w: %s", ErrUnknownItem, FormatID(number))
	}
	return records, at, nil
}

// indexOps returns the ops for backlog.jsonl, backlog.md and the missing templates.
func (s *Service) indexOps(records []Record) ([]storage.Op, error) {
	data, err := encodeIndex(records)
	if err != nil {
		return nil, err
	}
	view, err := s.viewOps(records)
	if err != nil {
		return nil, err
	}
	return append([]storage.Op{{Path: s.indexPath(), Data: data}}, view...), nil
}

// viewOps returns the ops for backlog.md and the missing templates.
func (s *Service) viewOps(records []Record) ([]storage.Op, error) {
	template, err := loadTemplate(s.dir, backlogTemplateName)
	if err != nil {
		return nil, err
	}
	ops, err := templateOps(s.dir)
	if err != nil {
		return nil, err
	}
	view := storage.Op{Path: filepath.Join(s.dir, viewName), Data: RenderView(template, records)}
	return append([]storage.Op{view}, ops...), nil
}

// write runs the write sequence of the plan: make the directory, take the lock, let plan read
// the files and compute the ops, commit them, release the lock. A plan that returns no ops
// writes nothing.
func (s *Service) write(plan func() ([]storage.Op, error)) (err error) {
	if err := os.MkdirAll(s.dir, dirMode); err != nil {
		return err
	}
	release, err := storage.Lock(filepath.Join(s.dir, lockName), s.opts.Lock)
	if err != nil {
		return err
	}
	// The release error joins the command error, so neither is lost (guideline 26).
	defer func() { err = errors.Join(err, release()) }()

	ops, err := plan()
	if err != nil || len(ops) == 0 {
		return err
	}
	return storage.Commit(ops)
}
