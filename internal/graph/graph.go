// Package graph runs `entire graph commit <rev> --json` and parses its output.
//
// The wire types mirror entire-graph's internal/sem/model.go Result schema
// (schema_version is carried through so a future format bump is detectable).
package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Result struct {
	Base          string            `json:"base"`
	Head          string            `json:"head"`
	Files         []FileChange      `json:"files"`
	Warnings      []ProviderWarning `json:"warnings,omitempty"`
	SchemaVersion string            `json:"schema_version,omitempty"`
}

type FileChange struct {
	Path     string         `json:"path"`
	OldPath  string         `json:"old_path,omitempty"`
	Status   string         `json:"status"`
	Language string         `json:"language,omitempty"`
	Changes  []EntityChange `json:"changes"`
}

// EntityChange types: added, removed, renamed, moved, signature_changed,
// body_changed. Kinds include function, method, type, class, section (config
// keys), and the synthetic "module" for file-scope changes.
type EntityChange struct {
	Type            string  `json:"type"`
	Kind            string  `json:"kind"`
	Name            string  `json:"name"`
	OldName         string  `json:"old_name,omitempty"`
	NewName         string  `json:"new_name,omitempty"`
	OldSignature    string  `json:"old_signature,omitempty"`
	NewSignature    string  `json:"new_signature,omitempty"`
	OldPath         string  `json:"old_path,omitempty"`
	NewPath         string  `json:"new_path,omitempty"`
	BeforeStartLine int     `json:"before_start_line,omitempty"`
	AfterStartLine  int     `json:"after_start_line,omitempty"`
	DependentsCount int     `json:"dependents_count"`
	Similarity      float64 `json:"similarity,omitempty"`
	Reconciliation  string  `json:"reconciliation,omitempty"`
}

type ProviderWarning struct {
	Code     string `json:"code"`
	Severity string `json:"severity,omitempty"`
	FilePath string `json:"file_path,omitempty"`
	Effect   string `json:"effect_on_semantic_completeness,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

func Parse(data []byte) (*Result, error) {
	var r Result
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse entire graph commit output: %w", err)
	}
	return &r, nil
}

// Run analyzes one commit against its first parent. maxSeconds bounds the
// plugin's analysis budget (0 = plugin default).
func Run(ctx context.Context, repoDir, rev string, maxSeconds int) (*Result, error) {
	args := []string{"graph", "commit", rev, "--json", "--repo", repoDir}
	if maxSeconds > 0 {
		args = append(args, "--max-seconds", fmt.Sprint(maxSeconds))
	}
	cmd := exec.CommandContext(ctx, "entire", args...)
	cmd.Dir = repoDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("entire graph commit %s: %s", rev, msg)
	}
	return Parse(stdout.Bytes())
}
