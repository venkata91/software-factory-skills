# software-factory-skills

These are the captain and worker skills agent-kernel's software factory runs on. They're served to agent-kernel as a pinned plugin pack, in two plugins:

- [`factory-worker`](plugins/factory-worker) is what agent-kernel's dev workers load once you pin a tag, and nothing else. Review, judge and report lanes don't load it. Its skills write, test and fix code inside the lane's worktree. None of them push or touch the PR, because the kernel owns delivery.
- [`factory-captain`](plugins/factory-captain) is for the main session that drives the kernel: requirements, plans, tickets, reviews of other people's PRs, session notes, and writing in your own voice.

Each job has exactly one skill. [`registry.json`](registry.json) lists every skill with its job, its plugin, how it loads and where it was copied from. Each skill's own `SKILL.md` says what it does.

## Install and pin

Dev lanes load `factory-worker` once you pin a release tag:

```
ak skills pin <tag>
```

A lane records the pin at its first launch and keeps it, so a new pin only reaches lanes that start after it. agent-kernel's [skills doc](https://github.com/venkata91/agent-kernel/blob/main/docs/skills.md) has the rest.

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

`write-like-me` writes in your voice from a profile at `~/.config/write-like-me/profile.md`. Without one it follows your rules file, `~/write-like-me.md`, if you have it, and writes plain if you don't. Ask the captain to build your voice profile, and `build-write-like-me` makes it from your PRs, comments, docs and chat. The profile stays on your machine.

## Changing a skill

A change gets to workers in four steps:

1. Open a PR. CI's `check` job runs gofmt, `go vet`, `go test` and `go run ./tools/skillcheck`. Skillcheck fails when two skills claim the same job, when a skill and the registry disagree, or when a worker skill delivers (`git push`, `git worktree`, or gh's `pr`, `api` or `repo` commands). [AGENTS.md](AGENTS.md) has the rest of the rules.
2. Run the evals on the new pack and commit the result.
3. Run the release gate, `go run ./tools/release -tag vX.Y.Z`. It compares the result with the last tag's and refuses when any metric got worse by more than one task's worth.
4. When it passes, it tags HEAD and pushes the tag. Dev lanes get the change once someone pins the new tag.

[docs/releasing.md](docs/releasing.md) covers the gate.

## Evals

`evals/tasks` has ten small tasks on two fixture repos. The runner gives each one to a real worker through agent-kernel and scores what it did. For now, run them on your machine:

```
AK_ALLOW_UNVERIFIED=1 go run ./tools/eval -pack . -harness copilot -parallel 4
```

It needs `ak`, tmux, a logged-in Copilot CLI and Claude Code, which runs the reviews. The eval workflow can run the Copilot eval on a PR labeled `eval`, but it needs a Copilot token from a paid plan, and we don't have one yet. Without it the job skips. [evals/README.md](evals/README.md) covers running without Claude, the flags, the scores, the CI run and the fixtures.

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
