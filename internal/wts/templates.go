package wts

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Equitable-Innovations/brevio/internal/storage"
)

const (
	templateName        = "template.md"
	backlogTemplateName = "backlog.template.md"
	embeddedDir         = "templates"
)

// defaultTemplates holds the two templates that every workspace starts from.
//
//go:embed templates/template.md templates/backlog.template.md
var defaultTemplates embed.FS

// templateNames lists the templates in a fixed order, so the ops of a commit are stable.
var templateNames = []string{templateName, backlogTemplateName}

// loadTemplate returns the workspace copy of a template if it exists, and the embedded default
// otherwise. A read command therefore works before the first write has created the copies.
func loadTemplate(dir, name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err == nil {
		return data, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	data, err = defaultTemplates.ReadFile(embeddedDir + "/" + name)
	if err != nil {
		return nil, fmt.Errorf("unknown template %q", name)
	}
	return data, nil
}

// templateOps returns one write op for each template that has no copy in dir. A writing
// operation adds these ops to its commit, so the copies appear on the first write. If a person
// deletes a copy, the next write puts the default back.
func templateOps(dir string) ([]storage.Op, error) {
	var ops []storage.Op
	for _, name := range templateNames {
		path := filepath.Join(dir, name)
		_, err := os.Stat(path)
		if err == nil {
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		data, err := loadTemplate(dir, name)
		if err != nil {
			return nil, err
		}
		ops = append(ops, storage.Op{Path: path, Data: data})
	}
	return ops, nil
}
