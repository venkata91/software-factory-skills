# software-factory-skills

These are the captain and worker skills agent-kernel's software factory runs on. They're served to agent-kernel as a pinned plugin pack, in two plugins:

- [`factory-worker`](plugins/factory-worker) is what every agent-kernel worker loads, and nothing else. Its skills write, test and fix code inside the lane's worktree. None of them push or touch the PR, because the kernel owns delivery.
- [`factory-captain`](plugins/factory-captain) is for the main session that drives the kernel: requirements, plans, tickets, reviews of other people's PRs, and session notes.

Each job has exactly one skill. [`registry.json`](registry.json) lists every skill with its job, its plugin, how it loads and where it was copied from. Each skill's own `SKILL.md` says what it does.

## Install and pin

Workers get the pack when you pin a release tag:

```
ak skills pin <tag>
```

A lane keeps the pin it started with, so a new tag only reaches new lanes. agent-kernel's [skills doc](https://github.com/venkata91/agent-kernel/blob/main/docs/skills.md) has the rest.

For a captain session, add this repo as a marketplace and install `factory-captain`. In the Copilot CLI:

```
copilot plugin marketplace add venkata91/software-factory-skills
copilot plugin install factory-captain@software-factory-skills
```

In Claude Code:

```
/plugin marketplace add venkata91/software-factory-skills
/plugin install factory-captain@software-factory-skills
```

## Changing a skill

A change gets to workers in four steps:

1. Open a PR. CI's `check` job runs gofmt, `go vet`, `go test` and `go run ./tools/skillcheck`. Skillcheck fails when two skills claim the same job, when a skill and the registry disagree, or when a worker skill delivers (`git push`, `git worktree`, or gh's `pr`, `api` or `repo` commands). [AGENTS.md](AGENTS.md) has the rest of the rules.
2. Run the evals on the new pack and commit the result.
3. Run the release gate, `go run ./tools/release -tag vX.Y.Z`. It compares the result with the last tag's and refuses when any metric got worse by more than one task's worth.
4. When it passes, it tags HEAD and pushes the tag. Workers get the change once someone pins it.

[docs/releasing.md](docs/releasing.md) covers the gate.

## Evals

`evals/tasks` has ten small tasks on two fixture repos. The runner gives each one to a real worker through agent-kernel and scores what it did. For now, run them on your machine:

```
AK_ALLOW_UNVERIFIED=1 go run ./tools/eval -pack . -harness copilot -parallel 4
```

It needs `ak`, tmux and a logged-in Copilot CLI or Claude Code. The eval workflow can run the Copilot eval on a PR labeled `eval`, but it needs a Copilot token from a paid plan, and we don't have one yet. Without it the job skips. [evals/README.md](evals/README.md) covers the flags, the scores, the CI run and the fixtures.

## What's where

- `plugins/`: the two plugins, one dir per skill.
- `registry.json`: every skill's job, plugin, load mode and upstream source.
- `.claude-plugin/`: the marketplace manifest you install `factory-captain` from.
- `evals/`: the eval tasks, fixture repos and committed results.
- `tools/`: the Go commands. `skillcheck` checks the skills against the registry, `eval` runs the evals, `release` is the gate, and `mine` turns failed lanes into skill fix PRs ([docs/mining.md](docs/mining.md)).
- `docs/`: how releasing and mining work.
- `.github/workflows/`: the `check` job and the eval workflow.

## License

MIT. The copied skills keep their authors' notices in `NOTICE`.
