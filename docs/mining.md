# Mining failures

The miner turns lanes that went wrong into PRs that fix the skills behind them:

```
go run ./tools/mine [-since 7d] [-n]
```

This one runs against your real kernel. It reads `ak scorecard -json -failures`, which lists the lanes whose first check failed, that got blocking review findings, that asked questions, or whose rulings you undid. It groups them by the worker skill their findings, questions or undone rulings name (`factory-worker:pr-fix`, "the implement skill", `` `validate` ``, `skills/simplify`). A lane that names two skills goes in both groups, and one that names none, such as a lane with only a failed first check, goes under `unattributed`. Then it submits one dev lane per group on this repo, delivered as a PR. Each one asks for the smallest skill change that would have stopped the failure, plus an eval task that reproduces it.

It never merges. You review those PRs like any other, and the [release gate](releasing.md) decides whether the change ships.

## What it remembers

It keeps its state in `.mine-mark` (gitignored): when its last finished run started, every piece of evidence it already mined, and the lanes it submitted.

Evidence is told apart item by item: a lane's failed first check, each blocking finding and question by a hash of its text, and each undone ruling by its id. So a new finding on a lane it mined before still gets mined.

The kernel picks lanes by when they were created, and an older lane can fail later. So each run looks back `-lookback` (7 days by default) before the mark and skips what it already mined. `-since` replaces that window. An item is remembered for 90 days after the scorecard last showed it, so a wider `-since` doesn't send old evidence again.

Each submit is saved as soon as it succeeds. When one fails, the next run sends only what's left, and the mark moves only once a run finishes. A lock file stops two miners running at once. `-n` prints the briefs without submitting and leaves `.mine-mark` alone. Lanes it submitted itself (titled `mine: ...`) aren't mined again.

## Running it every morning

Add a crontab line like this one:

```
0 7 * * * cd ~/git/software-factory-skills && PATH=$HOME/.agent-kernel/bin:$PATH go run ./tools/mine >> ~/.mine.log 2>&1
```
