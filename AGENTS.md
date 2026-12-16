# Working in this repo

- One skill per job. A new skill can't claim a job another skill in `registry.json` owns, and its description can't trigger on another skill's words.
- Worker skills never deliver. No `git push`, `gh pr`, `gh api`, `gh repo` or `git worktree`. The kernel pushes, posts on the PR and follows it until it merges. A local rebase is fine, since the kernel asks for one when the PR conflicts with its base.
- Every skill on disk has a `registry.json` entry, and every entry has a skill on disk. A copied skill records its upstream repo, path, commit and license, and `modified` says whether we changed it.
- A skill that should only run when typed has `disable-model-invocation: true` in its frontmatter and `"load": "typed"` in the registry.
- Run `go run ./tools/skillcheck` and `go test ./...` before you open a PR.
- Prose follows `~/write-like-me.md` when it's available: no em-dashes, no semicolons.
