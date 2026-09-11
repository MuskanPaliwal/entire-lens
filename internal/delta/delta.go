// Package delta turns a graph.Result into the model the TUI renders.
//
// Code entities (functions, methods, types, ...) are listed individually.
// Config "section" rows (per-key JSON/YAML entries) are collapsed to one
// summary per file, and their dependents counts are dropped: the plugin
// derives them from token frequency, which for config keys counts unrelated
// occurrences of common words like "id" or "agent", not real callers.
package delta

import "github.com/MuskanPaliwal/entire-lens/internal/graph"

type Delta struct {
	Base     string
	Head     string
	Files    []File
	Warnings []string
}

type File struct {
	Path     string
	OldPath  string
	Status   string // A, M, D, R
	Language string
	// FileNote is set for whole-file ("module" kind) changes with no
	// entity-level breakdown, e.g. "file rewritten".
	FileNote string
	Entities []Entity
	// Sections is non-nil when config section rows were collapsed.
	Sections *SectionSummary
}

type Entity struct {
	Marker     string // "+", "~", "-", "→"
	Kind       string
	Name       string
	Detail     string // rename target, "signature" tag, ...
	Dependents int
}

type SectionSummary struct {
	Added   int
	Changed int
	Removed int
}

func (s *SectionSummary) Total() int { return s.Added + s.Changed + s.Removed }

func Build(r *graph.Result) *Delta {
	d := &Delta{Base: r.Base, Head: r.Head}
	for _, w := range r.Warnings {
		d.Warnings = append(d.Warnings, warningLine(w))
	}
	for _, fc := range r.Files {
		d.Files = append(d.Files, buildFile(fc))
	}
	return d
}

func buildFile(fc graph.FileChange) File {
	f := File{Path: fc.Path, OldPath: fc.OldPath, Status: fc.Status, Language: fc.Language}
	for _, c := range fc.Changes {
		switch c.Kind {
		case "section":
			if f.Sections == nil {
				f.Sections = &SectionSummary{}
			}
			switch c.Type {
			case "added":
				f.Sections.Added++
			case "removed":
				f.Sections.Removed++
			default:
				f.Sections.Changed++
			}
		case "module":
			f.FileNote = moduleNote(c.Type)
		default:
			f.Entities = append(f.Entities, buildEntity(c))
		}
	}
	return f
}

func buildEntity(c graph.EntityChange) Entity {
	e := Entity{Kind: c.Kind, Name: c.Name, Dependents: c.DependentsCount}
	switch c.Type {
	case "added":
		e.Marker = "+"
	case "removed":
		e.Marker = "-"
	case "renamed", "moved":
		e.Marker = "→"
		switch {
		case c.NewName != "" && c.NewName != c.Name:
			e.Detail = "→ " + c.NewName
		case c.OldName != "" && c.OldName != c.Name:
			e.Detail = "was " + c.OldName
		case c.Type == "moved" && c.OldPath != "":
			e.Detail = "from " + c.OldPath
		}
	case "signature_changed":
		e.Marker = "~"
		e.Detail = "signature"
	default: // body_changed and anything a newer plugin adds
		e.Marker = "~"
	}
	return e
}

func moduleNote(changeType string) string {
	switch changeType {
	case "added":
		return "file added"
	case "removed":
		return "file removed"
	default:
		return "file changed"
	}
}

func warningLine(w graph.ProviderWarning) string {
	line := w.Code
	if w.FilePath != "" {
		line += " " + w.FilePath
	}
	if w.Effect != "" {
		line += ": " + w.Effect
	}
	return line
}
