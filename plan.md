# Entire Lens plan

Status: design approved for planning. Implementation remains paused until explicitly requested.

## Product goal

Entire Lens is a local, keyboard-driven repository-history TUI. It lets a user move through commits while retaining a stable mental map of the repository, follow evidenced connections between packages, files, and symbols, inspect historical source, and investigate a selected revision with the user's installed Codex harness.

The product must remain useful for ordinary Git repositories and commits without Entire checkpoints. Entire Graph and checkpoint history add semantic structure and recorded intent when available.

The core hypothesis is:

> A stable, connected map of a repository makes architectural change through time easier to understand than a commit diff, file tree, or changed-symbol list alone.

The first prototype exists to test that hypothesis.

## Product decisions

The following decisions are settled for the first usable version:

- The central experience is a connected repository map, not a changed-symbol list.
- Containment and dependency are different visual concepts. Nested boxes show containment; labeled edges show evidenced relationships.
- The initial overview shows aggregated relationships between folded packages or directories. Selecting and expanding nodes reveals exact file- and symbol-level endpoints.
- Git supplies the complete historical directory and file backbone. Entire Graph enriches that backbone with symbols and relationships.
- Missing analysis is shown as missing analysis, not interpreted as absence.
- Selecting a commit shows that revision and highlights changes against its first parent. Merge comparisons say which parent is in use.
- Expansion, selection, ordering, and viewport position survive commit changes whenever the corresponding entities still exist.
- Deleted entities may appear as parent-only comparison overlays and must never look present in the selected revision.
- Research uses the native Codex harness through `codex app-server`. Lens renders the research client; it does not embed the literal Codex terminal UI.
- A research conversation is pinned to an explicit repository revision and comparison parent. Browsing another commit never silently changes it.
- Codex explanations can be attached to historical source anchors and rendered between source lines.
- The same `entire-lens` executable runs directly and as the Entire external command `entire lens`.
- Lens is an Entire external-command plugin, not an external agent plugin.
- DiffGraph remains a reference implementation and possible comparison/export adapter. Its current artifact is not the primary repository-history model.

## Current state

```text
Open the incomplete scaffold
└─ Load recent commits
   └─ Select a commit
      └─ Run `entire graph commit`
         └─ Render changed files and symbols as a two-pane report
```

The scaffold contains useful early adapters and fixtures, but it has no whole-repository historical model, relationship layout, persistent orientation, source inspector, or Codex client. No completed or passing application is assumed.

Existing anchors:

- `internal/gitlog/gitlog.go`: recent commit loading
- `internal/graph/graph.go`: Entire Graph commit-delta parsing
- `internal/delta/delta.go`: early config-collapse behavior
- `internal/tui/model.go`: incomplete two-pane Bubble Tea model
- `internal/graph/testdata/`: captured real Graph delta fixtures
- `docs/feasibility.md`: initial feasibility evidence
- `docs/interaction-sketch.md`: superseded containment-first sketch

## Desired user flow

```text
Open a repository
└─ See its major areas and relationships at HEAD
   ├─ Git supplies every historical path
   └─ Entire Graph adds available symbols and evidenced relationships
      └─ Select a commit
         └─ Keep the map stable while changes appear in place
            ├─ Expand repository → package/directory → file → symbol
            ├─ Follow a direct or aggregated relationship
            ├─ Step backward or forward without losing orientation
            ├─ Open revision-pinned source or diff
            └─ Ask Codex about the selected evidence
               ├─ Review the pinned context
               ├─ Watch streamed progress and tool activity
               ├─ Receive an evidence-grounded answer
               └─ Place selected explanations beside historical lines
```

## Main layout

This is a static design sketch, not a terminal capture:

```text
┌ HISTORY ─────────┬ REPOSITORY MAP · 55e69b8 vs 0083f83 ─────────────┬ RESEARCH ───────────┐
│                  │                                                    │ Codex · investigating│
│▶ 55e69b8 route…  │ ┌ cmd/entire/cli ───────────────────────────────┐ │                      │
│  0083f83 tighten │ │                                                │ │ Pinned              │
│  4c68dd5 prior…  │ │ ┌ ~ repo_clone.go ──────────────────────────┐ │ │ 55e69b8 → 0083f83  │
│                  │ │ │ invalidCloneRefError()                    │ │ │                      │
│                  │ │ │          │ verified call                 │ │ │ Checking why URL    │
│                  │ │ │          ▼                               │ │ │ parsing moved…      │
│                  │ │ └──────────┼───────────────────────────────┘ │ │                      │
│                  │ │            │                                 │ │ > Why introduce      │
│                  │ │ ┌ + repo_mirror_probe.go ─────────────────┐ │ │   this helper?       │
│                  │ │ │▶ parseHostedGitHubURL()                 │ │ │                      │
│                  │ │ │  matchGitHubURL()                       │ │ │                      │
│                  │ │ └─────────────────────────────────────────┘ │ │                      │
│                  │ └──────────────────────────────────────────────┘ │                      │
│                  │                                                    │                      │
│                  │ [strategy/ ▸] ══ 14 calls ══▶ [checkpoint/ ▸]   │                      │
│                  │ [agent/ ▸]                 [docs/ ▸]               │                      │
├──────────────────┴────────────────────────────────────────────────────┴──────────────────────┤
│ Tab focus  j/k select  h/l fold  n/N edge  Enter follow  [/] commit  d source  a ask         │
└───────────────────────────────────────────────────────────────────────────────────────────────┘
```

The center map receives most of the width. Research is initially closed unless an investigation exists. History can collapse into a drawer. The footer always describes keys for the focused pane.

## Map semantics

### Containment

Nested boxes express:

```text
repository → directory/package → file → symbol
```

Directories always come from Git. Package labels are annotations derived from language-aware analysis when available; they do not replace the path hierarchy.

### Relationships

- A solid arrow is an exact, evidenced relation between visible endpoints.
- An aggregated arrow summarizes exact relations whose endpoints are inside folded nodes. Its count is computed from those underlying relations.
- A dotted arrow represents explicitly labeled partial, unresolved, or lower-confidence evidence.
- Containment does not also appear as an arrow because nesting already communicates it.
- Heuristic dependent counts from Graph commit deltas are never presented as call edges.

The default overview shows only a bounded set of package- or directory-level aggregated edges. When the user selects a node, its incoming and outgoing direct neighborhood becomes prominent and unrelated edges fade.

Expanding a folded node moves an aggregated edge toward the most precise visible endpoint. Folding restores the edge to the nearest visible ancestor.

Relationship lenses begin with:

- calls
- imports or package dependencies
- contains/defines, represented through nesting

Caller trees, multi-hop data flow, and freeform relationship queries remain outside the first prototype.

### Change language

- `+`: added in the selected revision
- `~`: modified in the selected revision
- `-`: deleted relative to the selected revision and shown as a parent-only overlay
- no marker: unchanged and still navigable
- `?`: the path exists in Git but semantic analysis is unavailable or incomplete

Color reinforces these meanings but is never their only carrier. Deleted overlays use a distinct border and the text `parent only`.

### Stable layout

The layout is deterministic and layered. Users do not drag nodes freely.

Across revisions, preserve:

- sibling ordering
- expanded paths
- selected entity when matched reliably
- selected entity's approximate screen position
- viewport
- the active relationship and back-navigation stack

If a symbol disappears, move selection to its deletion overlay when available, then to its file or nearest surviving ancestor. Explain the transition briefly. Returning to a cached revision restores the previous selection.

## Keyboard model

Global keys:

- `Tab` / `Shift-Tab`: move pane focus
- `[` / `]`: previous or next commit
- `?`: contextual help
- `q`: close the active overlay or quit from the main view

History:

- `j/k` or arrows: move commit selection
- `Enter`: load the selected commit
- `p`: select the current commit's first parent

Map:

- `j/k`: select a visible node
- `h/l`: fold or expand
- `n/N`: next or previous visible connection
- `Enter`: follow the highlighted connection
- `Backspace`: return to the previous connection origin
- `/`: find and reveal a path or symbol
- `d`: open historical source/diff
- `a`: ask Codex about the selection

Research:

- ordinary typing belongs to the research composer
- `Esc`: leave the composer or close an overlay
- `Ctrl-C`: interrupt the active Codex turn when research owns focus
- approvals appear as explicit allow/deny controls supplied by Codex events
- `u`: explicitly add the browser's current selection to the pinned conversation
- `r`: return the browser to the conversation's pinned context

Exact bindings may change after terminal testing, but focus ownership must always be visible.

## Historical behavior and states

### Commit comparison

Normal commits compare with their first parent. Root commits compare with an empty repository. Merge commits display:

```text
fce049cd · merge · comparing with parent 1 of 2
```

Switching comparison parents can follow after the first prototype.

### Loading

Keep the last fully loaded map under its real SHA while a new revision loads:

```text
Showing 55e69b8 · loading fce049cd…
```

Selection changes are debounced or coalesced. Stale results are discarded rather than displayed under the current selection.

### Partial analysis

Git inventory completeness and semantic completeness are reported independently:

```text
File inventory complete · symbols unavailable for 172 paths · 1 parser warning
```

Exit code zero and a summary level such as `ok` do not hide per-file failures.

### Missing tools

- Without Entire Graph: render the complete historical path map and explain that symbols and relationships are unavailable.
- Without checkpoints: retain all browsing and label author-intent evidence unavailable.
- Without Codex: retain browsing and source inspection; the research action explains how to install or configure the harness.
- Without Entire authentication: local history remains available; hosted Search and remote checkpoint retrieval are disabled.

## Source and inline explanations

The source drawer displays blobs from the selected revision, never the user's current working-tree file by accident. It can show the selected revision, its parent, or a unified comparison.

An inline explanation is attached to:

```text
repository identity + commit SHA + blob identity + path + source range
```

It is a projection of a research message, not an edit to the file. Incoming explanations start collapsed so streaming output does not unexpectedly move the source viewport.

When browsing another revision, an annotation either disappears or becomes a marker pointing back to its pinned revision. It cannot silently migrate to matching line numbers in another blob.

## Codex research boundary

Lens starts the installed `codex app-server` over a local stdio transport and acts as a client. Codex retains ownership of:

- authentication and account state
- model selection
- conversation and turn history
- reasoning and tool execution
- approvals and interruptions
- streamed agent, command, and tool events

Lens owns:

- the research-pane presentation
- explicit revision context
- historical workspaces
- evidence bundles
- graph/source navigation
- inline annotations

Each investigation is pinned to a full commit SHA and parent SHA. It receives a dedicated historical workspace that is never switched to another revision during the conversation. Browser navigation and conversation context are separate state machines.

The initial context bundle includes:

- stable repository identity
- full selected commit and comparison-parent SHAs
- selected path or symbol identity
- source blobs or bounded source ranges at both revisions
- relevant Git diff
- exact Graph relationships and entity deltas
- semantic coverage and warnings
- recorded Entire checkpoint intent when locally available

Moving through history shows that the browser and investigation differ. The user can start a new investigation, return to the pinned revision, or explicitly add the new selection to the current conversation.

Lens may expose client-executed research tools such as:

- `read_historical_source`
- `read_relationships`
- `show_source_annotation`

This interface must be proven against the installed app-server protocol before it becomes a product dependency. Lens does not parse the rendered Codex terminal screen.

## Responsive and accessible behavior

- At 140 columns or wider: History + Map + Research.
- At 100–139 columns: History + Map; Research replaces or overlays History when opened.
- Below 100 columns: single-pane modes for History, Map, Source, and Research, preserving shared state.
- When boxes cannot remain readable, the map becomes a compact connected outline with identical navigation semantics.
- Markers, labels, line styles, and focus borders carry meaning independently of color.
- A future release must provide a deterministic non-interactive or accessible representation of the selected revision and relationships; the interactive prototype should avoid choices that make this impossible.

## Data and architecture boundaries

### Git backbone

Git is authoritative for:

- commits and parent relationships
- tree paths and blob identities
- renames and file-level diffs
- historical source reads
- complete file inventory

### Entire Graph enrichment

Entire Graph is authoritative only for the structural evidence it emits:

- symbols
- definitions and containment
- exact relationships with resolution metadata
- entity-level changes
- analysis warnings and partial failures

The first connected-map experiment needs a relation-capable profile. The previously measured `syntax-only` snapshots contain containment and definitions but no call graph.

Provider IDs include checkout-derived repository identity. Lens must create its own stable identities from the canonical repository identity, revision, path, language, kind, and qualified symbol name, retaining provider IDs only as evidence.

JSON, YAML, and similar config entities are collapsed to file-level summaries. Token-frequency-derived dependent counts are discarded for relationship rendering.

### Historical reconstruction

Historical Graph analysis runs in Lens-owned disposable checkouts or clones. It never changes the user's checkout.

The loader must:

- resolve all refs to full immutable SHAs
- validate the snapshot commit and tree headers
- stream and parse NDJSON
- parse final warnings and partial failures
- join the Graph records to `git ls-tree`
- reject stale selection results
- serialize or explicitly bound Graph subprocesses
- maintain a bounded cache measured by retained memory, not entry count alone
- clean up abandoned historical workspaces safely

### DiffGraph boundary

DiffGraph can later contribute:

- commit-range resolution ideas
- validated comparison artifacts
- Python structural comparisons
- JSON/HTML export or interoperability

Its current terminal formatter is a ranked report, its canonical symbol extraction is currently Python-only, and its artifact does not represent the complete unchanged historical repository. Lens therefore does not force its internal model into the DiffGraph schema.

Source reuse also remains blocked on the repository's GPLv3 `LICENSE` versus MIT package classifier discrepancy. Integration through its CLI or independently designed concepts remains separable from copying code.

## Entire plugin packaging

The application is one binary named `entire-lens`.

Direct invocation:

```sh
entire-lens [repository]
```

Entire invocation:

```sh
entire lens [repository]
```

Entire's external-command mechanism passes terminal I/O, signals, arguments, and exit codes through to the binary. Lens can use `ENTIRE_REPO_ROOT` when present and `ENTIRE_PLUGIN_DATA_DIR` for bounded caches and durable local state. It must continue to work when launched directly without those variables.

Capability levels:

| Available components | Experience |
| --- | --- |
| Git | historical directories, files, source, and file changes |
| Git + Entire Graph | symbols, containment, relationships, semantic changes |
| Git + Graph + checkpoints | recorded author intent when present |
| Git + Graph + Codex | pinned investigation and inline explanations |
| Authenticated Entire Search | optional related hosted history |

The plugin must not implement the external agent protocol. It consumes Codex and Entire evidence; it is not an agent.

Entire filters plugin environment variables. Stored Codex login remains discoverable because the user's home environment is forwarded, but an API-key-only Codex setup may need an explicit diagnostic and documented `ENTIRE_PLUGIN_ENV` opt-in. Lens does not add an authentication system.

Publishing to the Entire plugin index, creating a public repository, or requesting official-plugin status happens only after explicit authorization and a successful private demonstration.

## Prototype stages

### Stage 0: relationship evidence spike

Close the largest data uncertainty before building the map UI.

Work:

- Generate relation-capable historical Graph output for a bounded real change in the Entire CLI repository.
- Confirm at least one exact cross-file function relationship and its evidence.
- Compare that relationship with the parent revision.
- Measure elapsed time, output size, and peak retained memory only where the relation-capable profile differs from the earlier syntax-only evidence.

Acceptance criteria:

- A real relationship can be traced to exact Graph records and historical source at both endpoints.
- Missing, unresolved, and ambiguous relations remain distinguishable.
- We can state whether package-level aggregation is derived from exact underlying edges.
- The experiment identifies a viable profile or establishes that another relationship source is necessary.

### Stage 1: connected history-map prototype

Build the interaction that tests the product's appeal using captured real evidence first.

Work:

- Render a deterministic folded map for the three reference revisions.
- Show unchanged landmarks, changed symbols, one cross-file relationship, and a deleted overlay.
- Implement focus, folding, edge traversal, viewport behavior, and commit stepping.
- Preserve orientation through `A → B → A` navigation.
- Implement wide and narrow layouts.

Acceptance criteria:

- A user can start at a changed function, follow a relationship to another file, visit the parent revision, and return without rebuilding their place.
- The current revision and comparison parent are always visible.
- Deleted nodes cannot be mistaken for current structure.
- Relationship types and evidence strength are understandable without color.
- A real terminal capture demonstrates the flow; static sketches remain labeled as sketches.

### Stage 2: live historical loader

Replace fixture-only loading with safe, on-demand reconstruction.

Work:

- Join `git ls-tree`, relation-capable Graph snapshots, and Graph commit deltas.
- Add asynchronous loading, stale-result rejection, coalescing, bounded caching, and cleanup.
- Expose partial coverage at repository and file level.
- Collapse noisy config entities.

Acceptance criteria:

- The user's checkout does not change.
- The map file inventory equals `git ls-tree` for every reference commit.
- Added and deleted symbols appear only in the appropriate revisions.
- Rapid navigation never displays a snapshot under the wrong SHA.
- Cache behavior stays within a declared and measured bound.
- Graph absence and analysis failures degrade to usable Git history.

### Stage 3: Codex investigation prototype

Prove the research seam without creating another agent loop.

Work:

- Start the installed Codex app-server over stdio.
- Render streamed messages, tool activity, completion, errors, interruption, and approvals.
- Pin a conversation to its own historical workspace.
- Send a reviewable selection context.
- Render one structured source annotation between historical lines.
- Navigate the browser to another revision while the conversation remains pinned.

Acceptance criteria:

- Existing Codex authentication is reused.
- Lens does not require an OpenAI API key of its own.
- The user can distinguish browser revision from research revision at all times.
- Historical source reads resolve to the pinned blobs.
- An inline explanation survives redraw and resize and cannot attach to an unrelated blob.
- Interrupt and approval flows are usable entirely from the keyboard.

### Stage 4: polish and plugin packaging

Work:

- Refine visual hierarchy, empty space, transitions, help, errors, themes, and accessibility.
- Make direct and `entire lens` invocation equivalent.
- Add plugin metadata and release packaging only when distribution is authorized.
- Conduct a private demonstration on the Entire CLI repository.

Acceptance criteria:

- First-time users can identify the changed subsystem, follow one relationship, and ask a grounded question without instruction.
- The opening screen is useful before anything is expanded.
- Narrow terminals remain navigable.
- `entire-lens` and `entire lens` open the same repository and produce the same behavior.
- No publication or hosted-state mutation occurs without explicit approval.

## Validation corpus

Use the local Entire CLI repository and resolve these references to full SHAs:

- `fce049cd3121cd0759eae5143b6f54e03ea45693`
- `55e69b893f96a4e99a1e651ccc452602cf26b3f8`
- `0083f834d72e75231367d7b80d5d8d5ae39bb272`

Validation includes:

- real Graph output, including relation evidence and final summary records
- noisy JSON/config fixtures
- file inventory comparison with `git ls-tree`
- file-level comparison with Git stats
- source verification at both relationship endpoints
- added and deleted symbol placement at the correct revisions
- parser tests for truncated, partial, unsupported-version, and malformed records
- exact commands and real terminal captures for navigation, loading, and cache behavior
- focused Go tests, `go build`, and `go vet` once implementation begins

## Non-goals for the first prototype

- custom agent, authentication, or reasoning systems
- embedding the literal Codex terminal UI
- support for every terminal harness
- freeform two-dimensional canvas editing
- multi-hop caller or data-flow expansion
- branch rewriting, staging, committing, or other Git mutation
- browser or editor extensions
- live agent trails or transcript drawers
- team collaboration or monetization
- persistent precomputation of every historical graph
- caller claims derived from heuristic dependent counts

## Principal risks

1. Relation-capable historical Graph analysis may be too slow, large, incomplete, or unstable for interactive navigation.
2. A connected layout may lose spatial continuity when entities move, disappear, or fan out widely.
3. App-server client tools and structured inline annotations use an evolving integration surface.
4. Historical analysis, provider caches, UI models, and research workspaces can exceed a reasonable memory or disk budget without one clear owner.
5. Symbol identity across revisions is inherently ambiguous for moves, overloads, anonymous entities, and parser changes.

The Stage 0 relation spike is the first technical experiment. The Stage 1 `A → B → A` navigation is the first product experiment. Both must succeed before expanding scope.

## Quality bar

The private demonstration should let an Entire engineer:

1. Recognize the structure of the Entire CLI repository.
2. See a real change in its architectural context.
3. Follow a verified relationship across files.
4. Step to the parent and back without losing orientation.
5. Open the exact historical source supporting the edge.
6. Ask Codex a revision-pinned question and see a grounded explanation beside the relevant lines.

If the prototype cannot make that sequence feel immediate and trustworthy, additional features do not compensate for it.

## Open questions deferred to experiments

- Which relation-capable Graph profile provides sufficient exact edges within an interactive latency and memory budget?
- What stable layered layout best preserves landmarks across revisions in ordinary terminal dimensions?
- Which client-tool mechanism should carry structured Lens annotations through the installed app-server version?
- What cache limits work across small and large repositories?
- What deterministic accessible/non-interactive output should accompany the eventual plugin release?

These questions change implementation details, not the product direction established above.
