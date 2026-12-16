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

## License

MIT. The copied skills keep their authors' notices in `NOTICE`.
