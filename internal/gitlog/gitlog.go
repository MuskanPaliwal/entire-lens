// Package gitlog loads the commit list for the left pane.
package gitlog

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Commit struct {
	SHA     string
	Short   string
	Subject string
}

// Load returns up to limit commits reachable from HEAD, newest first.
func Load(ctx context.Context, repoDir string, limit int) ([]Commit, error) {
	cmd := exec.CommandContext(ctx, "git", "log",
		"--format=%H%x1f%h%x1f%s", "-n", fmt.Sprint(limit))
	cmd.Dir = repoDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("git log: %s", msg)
	}
	var commits []Commit
	for _, line := range strings.Split(stdout.String(), "\n") {
		parts := strings.SplitN(line, "\x1f", 3)
		if len(parts) != 3 {
			continue
		}
		commits = append(commits, Commit{SHA: parts[0], Short: parts[1], Subject: parts[2]})
	}
	return commits, nil
}
