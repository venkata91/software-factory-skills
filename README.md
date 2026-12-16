# software-factory-skills

These are the skills agent-kernel's software factory runs on. There are two plugins:

- `factory-worker` is what every agent-kernel worker loads, and nothing else. Its skills write code, test it and fix it inside the lane's worktree. None of them push, touch the PR on GitHub or make worktrees, because the kernel owns delivery.
- `factory-captain` is for the main session that drives the kernel: requirements, plans, tickets, reviews of other people's PRs, and session notes.

Each job has exactly one skill. `registry.json` lists every skill with its job, its plugin, whether it loads by itself or only when typed, and the upstream commit it was copied from.

## Using it

agent-kernel pins one release tag of this repo and loads `factory-worker` from it into each worker. A lane keeps the version it started with, so a new tag only reaches new lanes.

For a captain session, add this repo as a marketplace and install `factory-captain`:

```
copilot plugin marketplace add venkata91/software-factory-skills
copilot plugin install factory-captain@software-factory-skills
```

In Claude Code, `/plugin marketplace add venkata91/software-factory-skills` and then `/plugin install factory-captain@software-factory-skills`.

## Changing a skill

Every change goes through a PR. `go run ./tools/skillcheck` has to pass, and CI runs it on every PR. It fails when two skills claim the same job, when a skill and the registry disagree, or when a worker skill runs `git push`, `git worktree`, or gh's `pr`, `api` or `repo` commands.

## Evals

`evals/tasks` has ten small tasks on two fixture repos (see `evals/README.md`). The runner gives each one to a real worker through agent-kernel and scores what it did:

```
AK_ALLOW_UNVERIFIED=1 go run ./tools/eval -pack . -harness copilot -parallel 4
AK_ALLOW_UNVERIFIED=1 AK_CLAUDE=maigent-claude go run ./tools/eval -pack . -harness claude
```

It needs `ak`, tmux and a logged-in Copilot CLI or Claude Code on your machine. `AK_ALLOW_UNVERIFIED=1` is there for a harness version agent-kernel hasn't verified.

The pack that runs is the committed HEAD of `-pack`, so commit your skill changes first. The runner refuses uncommitted changes under `plugins/`, `evals/tasks` or `evals/fixtures`. For each task it makes a throwaway kernel home under `evals/.work/`, pins the pack there, starts a supervisor of its own, submits the task as a `local` lane with review on, and answers any question with "Decide yourself and record a ruling." It never touches `~/.agent-kernel`. A task that runs past its `timeout_min` is cancelled and listed in `failed`, and the run goes on.

The numbers come from `ak scorecard -json -failures` in each home: first pass (lanes whose checks passed the first time), blocking review findings per lane, questions per lane, rulings, and the tasks that failed. They land in `evals/results/<label>.json`, `<label>` being the commit's first 12 characters unless you give `-label`. A run on the other harness with the same label adds to the file instead of replacing it. `-only` runs some of the tasks. Its result says `"partial": true` and goes to `evals/.work/<label>-partial.json`, never over a complete result, and no release counts it.

A task fails on infrastructure when the eval couldn't give the worker a fair run: the fixture clone or `ak skills pin` failed, the supervisor didn't start, `ak submit` refused, `ak status` never showed the lane, or `ak scorecard` failed. Those tasks are listed under `infra` instead of `failed`. The eval then exits nonzero and writes its result to `evals/.work/<label>-infra.json` (or `-out`), and no release counts it, not even with `-no-baseline`.

`-keep` keeps each task's home and checkout, to look at with `AK_HOME=<home> ak show`. A kept home has a copy of your Copilot login in `worker-home/copilot/config.json`, so delete it when you're done.

agent-kernel runs every review lane on Claude Code, whatever harness the task ran on. So a Copilot eval with review on needs a working `claude` too. Without one, pass `-no-review`. The result then says `"no_review": true`, and the release gate doesn't compare its blocking findings with a reviewed run's.

### Evals in CI

`.github/workflows/eval.yml` runs the Copilot eval when you start it by hand and on a PR with the `eval` label (when the label is added and on each push after). It runs on a GitHub-hosted runner, installs the Copilot CLI version agent-kernel verified, builds `ak` at a pinned agent-kernel commit, and uploads the result as the `eval-result` artifact. There's no Claude login in CI, so it runs with `-no-review`.

It needs a repo secret `COPILOT_GITHUB_TOKEN`, a fine-grained PAT with the Copilot Requests permission, owned by an account with a paid Copilot plan. Copilot rejects a PAT from a Copilot Free account, and Free's monthly quota wouldn't cover a full run anyway. Without the secret the job prints a notice and skips. PRs from forks never get secrets, so they skip too. Until there's a paid token, run the Copilot eval locally and commit the result.

Before the eval, the job sends Copilot one prompt, so a token it rejects fails in seconds. After the eval it prints each task's kernel logs. A hand-started run takes `only` (task ids to run) and `peek` (print the worker screens as it goes).

Claude evals run locally only. Run them on your machine and commit the result.

## Releasing

```
go run ./tools/release -tag v0.2.0
```

A release needs a clean worktree, a new `vX.Y.Z` tag, skillcheck passing, and a committed eval result for the pack at HEAD that ran every task in `evals/tasks` as it is now. Results are matched on the git tree of `plugins/factory-worker`, so a result still counts after you commit it, or after a docs-only commit. Each result also records the git hashes of every task it ran (the `evals/tasks/<id>` tree and the fixture bundle's blob, under `defs`), so editing a task's brief, checks or fixture in place retires the results that ran the old one.

The latest tag comes from `git ls-remote --tags origin` (`-remote` picks another). The gate fails closed when it can't list them, when that tag is missing here or points somewhere else, or when a newer `v*` tag exists only here. The new tag has to come after it. The baseline is the result committed in the latest tag's own tree, for that tag's pack. A result committed later can't replace it. The gate compares the two harness by harness, and only for harnesses both ran. The two runs must have the same tasks with the same hashes. It refuses when any metric got worse by more than one task's worth: one checked lane for first pass, one lane for blocking findings and questions per lane, and one for rulings and failed tasks. Otherwise it tags HEAD with the comparison in the tag message and pushes the tag. `-push=false` tags without pushing.

When HEAD's pack is the tag's pack, the worker skills didn't change and there's nothing to compare. When the tag predates the evals (v0.0.1 does), when its tree has no complete result, or when the tasks changed since it (one added, removed or edited), the gate refuses unless you pass `-no-baseline`, which skips the comparison.

The result can come from a local run or from the eval workflow. To use the workflow's, download its artifact into `evals/results/` and commit it:

```
gh run download <run-id> -R venkata91/software-factory-skills -n eval-result -D evals/results
```

`gh run list -R venkata91/software-factory-skills -w eval.yml` finds the run. Check its `pack` matches `git rev-parse HEAD:plugins/factory-worker` before you commit it.

## Mining failures

```
go run ./tools/mine [-since 7d] [-n]
```

This one runs against your real kernel. It reads `ak scorecard -json -failures`, which lists the lanes whose first check failed, that got blocking review findings, that asked questions, or whose rulings you undid. It groups them by the worker skill the evidence names (`factory-worker:pr-fix`, "the implement skill", `` `validate` ``), with the rest under `unattributed`. Then it submits one dev lane per group on this repo, delivered as a PR, asking for the smallest skill change that would have stopped it and an eval task that reproduces it. It never merges. You review those PRs like any other, and the release gate decides whether the change ships.

It keeps its state in `.mine-mark` (gitignored): when it last finished, every piece of evidence it already mined, and the lanes it submitted. Evidence is told apart item by item: a lane's failed first check, each blocking finding and question by a hash of its text, and each undone ruling by its id. So a new finding on a lane it mined before still gets mined. The kernel picks lanes by when they were created, and an older lane can fail later, so each run looks back `-lookback` (7 days by default) before the mark and skips what it already mined. `-since` replaces that window. An item is remembered for 90 days after the scorecard last showed it, so a wider `-since` doesn't send old evidence again. Each submit is saved as soon as it succeeds, so when one fails the next run sends only what's left, and the mark moves only once a run finishes. A lock file stops two miners running at once. `-n` prints the briefs without submitting. Lanes it submitted itself (titled `mine: ...`) aren't mined again.

To run it every morning, add a crontab line like this one:

```
0 7 * * * cd ~/git/software-factory-skills && PATH=$HOME/.agent-kernel/bin:$PATH go run ./tools/mine >> ~/.mine.log 2>&1
```

## License

MIT. The copied skills keep their authors' notices in `NOTICE`.
