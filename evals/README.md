# Evals

Each task under `tasks/<id>/task.json` is a small change a worker makes on a fixture repo, modeled on a lane agent-kernel merged. The runner in `tools/eval` gives every task to a real worker and scores what it did.

```json
{"id":"go-clip-utf8","lang":"go","kind":"bug","fixture":"evals/fixtures/go-kit.bundle","base":"bug-clip",
 "task":"<the brief>","checks":["go vet ./...","go test ./..."],"review":true,"timeout_min":20}
```

- `kind` is `feature`, `bug`, `refactor` or `ambiguous`. A bug task's checks fail at its base, and every other task's pass there, so a failed first check is the worker's doing.
- The ambiguous task leaves a real choice open, and should end with a ruling instead of a question.
- `go test ./tools/eval/ -run Fixtures` clones every fixture, runs its checks and validates each `task.json`.

## Fixtures

There are two fixture repos, kept as git bundles so they stay small:

- `go-kit.bundle`: a tiny `lanes` CLI in Go. Branch `main`, plus `bug-clip`, where `Clip` counts bytes and a test with accents fails.
- `py-notes.bundle`: a tiny `notes` package in Python. Branch `main`, plus `bug-dedupe`, where `dedupe` compares raw text and a spacing test fails.

To change a fixture, clone it, commit on the branch you need, and write the bundle back with every branch:

```
git clone -q evals/fixtures/go-kit.bundle go-kit
cd go-kit && git checkout -q bug-clip && ...commit... && git checkout -q main
git bundle create ../evals/fixtures/go-kit.bundle --all
```

Clone into a dir git ignores, such as `evals/.work/`.

## Results

`results/<label>.json` holds one run's numbers per harness. It's keyed by `pack`, the git tree of `plugins/factory-worker` it ran, so a commit that only adds results or docs still matches it. The release gate in `tools/release` reads these files.
