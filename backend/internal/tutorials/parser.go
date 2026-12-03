// Package tutorials loads tutorial Markdown files and syncs them to the database.
package tutorials

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Step is one page of a tutorial.
type Step struct {
	Position int
	Title    string
	BodyMD   string
}

// Tutorial is a parsed tutorial directory.
type Tutorial struct {
	Slug      string
	Title     string
	Summary   string
	Category  string
	Position  int
	Variables []Variable
	Steps     []Step
}

type metaFile struct {
	Title     string     `yaml:"title"`
	Summary   string     `yaml:"summary"`
	Category  string     `yaml:"category"`
	Position  int        `yaml:"position"`
	Variables []Variable `yaml:"variables"`
}

type stepFront struct {
	Title string `yaml:"title"`
}

// Load parses every tutorial found under root (e.g. "tutorials") in fsys.
func Load(fsys fs.FS, root string) ([]Tutorial, error) {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", root, err)
	}

	var result []Tutorial
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		t, err := loadTutorial(fsys, path.Join(root, e.Name()), e.Name())
		if err != nil {
			return nil, fmt.Errorf("tutorial %q: %w", e.Name(), err)
		}
		result = append(result, t)
	}
	return result, nil
}

func loadTutorial(fsys fs.FS, dir, slug string) (Tutorial, error) {
	raw, err := fs.ReadFile(fsys, path.Join(dir, "tutorial.yml"))
	if err != nil {
		return Tutorial{}, fmt.Errorf("missing tutorial.yml: %w", err)
	}
	var meta metaFile
	if err := yaml.Unmarshal(raw, &meta); err != nil {
		return Tutorial{}, fmt.Errorf("invalid tutorial.yml: %w", err)
	}
	if meta.Title == "" {
		return Tutorial{}, fmt.Errorf("tutorial.yml: title is required")
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return Tutorial{}, err
	}
	sort.Strings(files) // numeric prefixes (01-, 02-, ...) define the order
	if len(files) == 0 {
		return Tutorial{}, fmt.Errorf("no step files (*.md) found")
	}

	if err := validateVariables(meta.Variables); err != nil {
		return Tutorial{}, fmt.Errorf("tutorial.yml: %w", err)
	}

	t := Tutorial{
		Slug: slug, Title: meta.Title, Summary: meta.Summary, Category: meta.Category,
		Position: meta.Position, Variables: meta.Variables,
	}
	for i, f := range files {
		data, err := fs.ReadFile(fsys, f)
		if err != nil {
			return Tutorial{}, err
		}
		front, body, err := splitFrontMatter(data)
		if err != nil {
			return Tutorial{}, fmt.Errorf("%s: %w", path.Base(f), err)
		}
		if front.Title == "" {
			return Tutorial{}, fmt.Errorf("%s: front matter title is required", path.Base(f))
		}
		if err := checkPlaceholders(front.Title+"\n"+body, meta.Variables); err != nil {
			return Tutorial{}, fmt.Errorf("%s: %w", path.Base(f), err)
		}
		t.Steps = append(t.Steps, Step{Position: i + 1, Title: front.Title, BodyMD: body})
	}
	return t, nil
}

// splitFrontMatter separates the leading "---" YAML block from the Markdown body.
func splitFrontMatter(data []byte) (stepFront, string, error) {
	var front stepFront
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return front, "", fmt.Errorf("missing front matter (file must start with ---)")
	}
	rest := data[4:]
	end := bytes.Index(rest, []byte("\n---\n"))
	if end < 0 {
		return front, "", fmt.Errorf("unterminated front matter")
	}
	if err := yaml.Unmarshal(rest[:end], &front); err != nil {
		return front, "", fmt.Errorf("invalid front matter: %w", err)
	}
	return front, strings.TrimSpace(string(rest[end+5:])), nil
}
