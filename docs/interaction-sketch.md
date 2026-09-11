# Repository history TUI: interaction sketch

This is a design sketch, not a capture of a running application.

## Main experience

Open a repository → see its structure at HEAD → choose an older commit → see the structure at that commit with changes highlighted → select a file or symbol → ask the installed harness a question grounded in that selection.

The graph represents containment: repository → directories/packages → files → symbols. Call relationships can be a later optional lens. A Git branch graph is a separate navigation concern.

```text
┌ History ──────────┬ Repository at 55e69b893 ─────────────┬ Research ──────────────┐
│ fce049c remove…   │ [entire/cli]                         │ Context: 55e69b893     │
│▶55e69b8 route…    │      │                               │ Scope: repo_mirror…   │
│ 0083f83 tighten… │ [cmd/entire/cli]                      │                       │
│ …                │      ├── [~ repo_clone.go]            │ Native harness pane   │
│                  │      ├── [~ repo_clone_test.go]       │                       │
│                  │      └── [~ repo_mirror_probe.go]     │ > Why split URL       │
│                  │              ├── ~ parseGitHubURL    │   parsing here?       │
│                  │              ├── + parseHosted…     │                       │
│                  │              └── + matchGitHubURL    │ Evidence includes     │
│                  │                                      │ selected commit and   │
│                  │ Other unchanged branches folded      │ its parent.           │
├──────────────────┴──────────────────────────────────────┴───────────────────────┤
│ Tab focus   j/k move   Enter expand   a ask about selection   ? keys            │
└────────────────────────────────────────────────────────────────────────────────┘
```

The diagram pane gets most of the terminal width. Research is toggleable; narrow terminals show one main pane at a time. Large folders start folded. Selecting a commit preserves expanded paths where they still exist, and keeps the selected entity when it can be matched reliably.

## Navigation and meaning

- History: `j/k` and arrows select commits, with asynchronous loading. Clearly label first-parent comparison for merges.
- Diagram: `j/k` select visible nodes; Enter expands/collapses. Changed markers are `+`, `~`, and `-`. Unchanged nodes remain available.
- Removed entities appear only as explicitly marked comparison overlays from the parent. They must never look like entities still present at the selected commit.
- Config files display one summary node, with raw details available later. Unknown or skipped analysis remains visible at file level.
- Research: native harness receives keyboard input while focused. Reserve a deliberate application-level escape chord to return focus; do not intercept its ordinary typing or quit keys. Exact chord needs a compatibility prototype.
- Asking sends a context bundle explicitly. Moving through history afterward does not silently change the investigation's pinned revision. Offer an explicit new investigation or context update.

## Context boundary

The context bundle should identify repository, commit, parent, selected path/entity, relevant source at those revisions, entity delta, and evidence limitations. Entire checkpoint/search results can add recorded intent when available. Neither a structural delta nor missing transcripts establishes why someone made a change.

Use the installed harness for reasoning, tools, authentication, and conversation. First verify a PTY can host native Codex reliably with resize, focus, cancellation, and session return. A prompt handoff is a smaller fallback, but does not satisfy an embedded pane and must be described as such.

## Proposed build sequence, pending implementation approval

1. Prove the diagram interaction using a bounded real historical snapshot: folding, focus, viewport, and commit transitions. No agent integration required to test whether the central experience is useful.
2. Connect Git inventory, historical snapshots, commit deltas, loading states, bounded cache, and partial-analysis presentation. Validate three commits and config collapsing.
3. Prototype native Codex in a PTY pane and explicit context handoff. Establish one working harness adapter before generalizing to other harnesses.
4. Test with users on their repositories: can they locate a changed subsystem, navigate to its prior structure, and investigate it without losing their place?

Before code reuse, choose whether DiffGraph remains a reference/export adapter or whether to propose a broader upstream artifact contract. Its existing renderer and changed-file schema do not by themselves supply this experience.
