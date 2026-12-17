# Releasing

A tag is how a skill change reaches workers. The release gate makes one, but only when the eval result for HEAD is no worse than the last tag's:

```
go run ./tools/release -tag v0.2.0
```

## What it needs

A release needs a clean worktree, a new `vX.Y.Z` tag, skillcheck passing, and a committed eval result for the pack at HEAD that ran every task in `evals/tasks` as it is now.

Results are matched on the git tree of `plugins/factory-worker`. So a result still counts after you commit it, or after a docs-only commit. Each result also records the git hashes of every task it ran (the `evals/tasks/<id>` tree and the fixture bundle's blob, under `defs`). Editing a task's brief, checks or fixture in place retires the results that ran the old one.

## What it compares

The latest tag comes from `git ls-remote --tags origin` (`-remote` picks another). The gate fails closed when it can't list them, when that tag is missing here or points somewhere else, or when a newer `v*` tag exists only here. The new tag has to come after it.

The baseline is the result committed in the latest tag's own tree, for that tag's pack. A result committed later can't replace it. The gate compares the two harness by harness, and only for harnesses both ran. The two runs must have the same tasks with the same hashes.

It refuses when any metric got worse by more than one task's worth: one checked lane for first pass, one lane for blocking findings and questions per lane, and one for rulings and failed tasks. Otherwise it tags HEAD with the comparison in the tag message and pushes the tag. `-push=false` tags without pushing.

When HEAD's pack is the tag's pack, the worker skills didn't change and there's nothing to compare. Some tags have no baseline to compare with: the tag predates the evals (v0.0.1 does), its tree has no complete result, or the tasks changed since it (one added, removed or edited). Then the gate refuses unless you pass `-no-baseline`, which skips the comparison.

## Using a CI result

The result can come from a local run or from the [eval workflow](../evals/README.md#in-ci). To use the workflow's, download its artifact into `evals/results/` and commit it:

```
gh run download <run-id> -R venkata91/software-factory-skills -n eval-result -D evals/results
```

`gh run list -R venkata91/software-factory-skills -w eval.yml` finds the run. Check its `pack` matches `git rev-parse HEAD:plugins/factory-worker` before you commit it.
