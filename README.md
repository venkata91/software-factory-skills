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

The numbers come from `ak scorecard -json -failures` in each home: first pass (lanes whose checks passed the first time), blocking review findings per lane, questions per lane, rulings, and the tasks that failed. They land in `evals/results/<label>.json`, `<label>` being the commit's first 12 characters unless you give `-label`. A run on the other harness with the same label adds to the file instead of replacing it.

`-keep` keeps each task's home and checkout, to look at with `AK_HOME=<home> ak show`. A kept home has a copy of your Copilot login in `worker-home/copilot/config.json`, so delete it when you're done.

## License

MIT. The copied skills keep their authors' notices in `NOTICE`.
