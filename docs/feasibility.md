# Repository history TUI: feasibility review

Status: design investigation only. Application implementation is paused.

## Recommendation

Build the experience around a repository containment diagram at a selected commit, with changes against its first parent highlighted. Git supplies the complete file inventory; Entire Graph enriches it with symbols and structural relationships. Load asynchronously and keep a bounded in-memory cache. Native harness integration should follow a working history-navigation prototype.

DiffGraph is useful reference code and a possible interchange/export integration. Its existing terminal renderer does not provide the interactive diagram. Its v2 artifact is change-oriented: files cannot have an `unchanged` change kind, and its symbol kinds do not directly cover every Entire Graph entity. It should not become the primary model for a whole-repository historical view without schema changes.

## Fork and local checkout

- Fork: https://github.com/MuskanPaliwal/DiffGraph-CLI
- Local checkout: `/Users/muskanpaliwal/Work/open-source/DiffGraph-CLI`
- `origin`: `git@github.com:MuskanPaliwal/DiffGraph-CLI.git`
- `upstream`: `git@github.com:WildestAI/DiffGraph-CLI.git`
- Inspected revision: `a779095`, clean `main` tracking `origin/main`.
- Fork created with `gh repo fork WildestAI/DiffGraph-CLI --clone=false`.

Source anchors: `diffgraph/formatters/terminal.py`, `diffgraph/contract.py`, `diffgraph/artifact.py`, and `diffgraph/schema/diffgraph-v2.schema.json`. These are source observations, not claims about recorded author intent.

The actual LICENSE is GPLv3, while the package classifier says MIT. Resolve that discrepancy before choosing how to distribute reused code.

## Live findings

Environment: Entire `0.10.5-nightly.202609030626.408372c97`, graph `v0.4.0`, native Codex `0.153.4`.

`entire graph commit <ref> --json` offers structured entity deltas. `entire graph snapshot --profile syntax-only --format ndjson` supplies containment/definition records, but has no arbitrary-revision option in the inspected version. Historical snapshots were generated in a disposable local clone checked out at each revision; the user's working checkout was not switched.

The reference corpus was `/Users/muskanpaliwal/Work/open-source/entire/cli/main`. All six direct snapshot commands below exited zero and identified the requested commit in their headers.

| Commit | Snapshot run / repeat | Tracked files | Graph files | Symbols |
| --- | --- | ---: | ---: | ---: |
| `fce049cd3` | 1.211 / 1.191 s | 1,574 | 1,402 | 28,254 |
| `55e69b893` | 1.149 / 1.146 s | 1,576 | 1,404 | 28,295 |
| `0083f834d` | 0.251 / 0.248 s | 1,576 | 1,404 | 28,293 |

These are local, previously exercised filesystem/cache timings, not cold-start benchmarks. Output was about 30 MB per snapshot. One separate successful `/usr/bin/time -l` run took 1.55 s and reported maximum resident set size 355,631,104 bytes (about 339 MiB). Earlier sandboxed time-wrapper runs failed to read a system statistic and are excluded from the successful timing results.

Each graph omitted 172 tracked paths, including unsupported files and some Go files; do not infer that every omission is a language limitation. The final summary also reported `E_MINIFIED` for `.entire/runners/trail-security.json`: its file record existed but symbol parsing was skipped. A successful process exit and header alone do not establish complete analysis.

Consequences:

- Use `git ls-tree` as the file inventory and expose missing symbol analysis plainly.
- Parse the final NDJSON summary and retain partial-failure information.
- Fetch asynchronously, discard stale selection results, and cap cached snapshot memory.
- Keep stable repository identity independent of the temporary checkout path; graph IDs include a repository key.
- Collapse config section entities to file summaries. Dependent token counts are not verified call edges.
- Show only a folded overview initially: tens of thousands of symbols cannot be legible simultaneously.

## Three-commit checks

Raw commit JSON and `git show --stat` agreed on these changed files and entities:

- `fce049cd3`: two `trail-review-focus.json` files deleted; `runner_init_test.go` modified. Raw graph output contained 20 removed section entities per deleted config plus two changed Go test functions. The historical snapshot no longer contained the deleted config.
- `55e69b893`: `repo_clone.go`, `repo_clone_test.go`, and `repo_mirror_probe.go` modified. Graph reported added `parseHostedGitHubURL` and `matchGitHubURL`; both appeared in this snapshot.
- `0083f834d`: `CLAUDE.md`, `repo_clone.go`, and `repo_clone_test.go` modified. Graph reported added `invalidCloneRefError`; it appeared in this snapshot. The two later helper functions above were absent.

The captured commit JSON fixtures are in `internal/graph/testdata/`. No application rendering, parser test suite, `go build`, or `go vet` validation is claimed by this investigation.

## Commands and evidence

Executed tool capability checks:

```sh
entire version
entire graph version
entire graph commit --help
entire graph snapshot --help
codex --help
```

Historical checkout preparation:

```sh
git -c core.hooksPath=/dev/null clone --shared --no-checkout /Users/muskanpaliwal/Work/open-source/entire/cli/main /tmp/entire-lens-history-reference
```

For each of `fce049cd3121cd0759eae5143b6f54e03ea45693`, `55e69b893f96a4e99a1e651ccc452602cf26b3f8`, and `0083f834d72e75231367d7b80d5d8d5ae39bb272`, the benchmark invoked these argument sequences (snapshot twice, wall time measured with Python `time.perf_counter`):

```sh
git -C /tmp/entire-lens-history-reference -c core.hooksPath=/dev/null checkout --detach <sha>
entire graph snapshot --repo /tmp/entire-lens-history-reference --profile syntax-only --format ndjson
git -C /tmp/entire-lens-history-reference ls-tree -r --name-only -z HEAD
entire graph commit <sha> --json --repo /Users/muskanpaliwal/Work/open-source/entire/cli/main
git -C /Users/muskanpaliwal/Work/open-source/entire/cli/main show --stat --oneline --first-parent <sha>
```

Machine-readable metrics and full snapshot captures remain under `/tmp/entire-lens-feasibility/`; they are temporary evidence, not project dependencies. Snapshots were not copied into this project.

DiffGraph's packaged structural example was validated and rendered through its actual `TerminalFormatter` Python API in a temporary virtual environment. Capture:

```text
wild diff — 1 file changed  ·  1 symbol modified

▶ REVIEW NEXT
  src/greeting.py  greet [modified]

────────────────────────────────────────────────────────────────
Analysis: structural · python · 12ms · unstaged changes
Optional: wild diff --llm openai  (adds LLM summary · diff sent to OpenAI)
```

The `12ms` value belongs to the packaged example metadata; it is not our measured runtime. This proves the existing report renderer works, not that our planned interactive TUI exists.
