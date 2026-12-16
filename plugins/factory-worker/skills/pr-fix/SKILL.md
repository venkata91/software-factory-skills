---
name: pr-fix
description: Fix the CI failures and review comments on a lane's open PR, inside the lane's worktree, and commit the fixes. Use when agent-kernel hands you a follow-up worklist of failed checks or review comments for a PR you or an earlier worker opened. It never pushes, replies, resolves threads, rebases or merges. The kernel does those.
---

# PR Fix

Fix what the worklist names, in the worktree, and commit. Fix root causes, never silence failures or
guess an author's intent. Rate severity as Critical, Important or Suggestion.

## Your input

agent-kernel gives you a worklist taken from the PR. Each item has an id and is one of:

- a failed check, with its name and the failed log
- a review comment or thread, with its body and, for inline ones, the path and line

That worklist is complete. Don't fetch the PR or its comments yourself, and don't go looking for more
work. Read only what an item needs: the file under a comment, `git log` and `git blame` for its
history, the repo's own test command.

The kernel owns everything on GitHub. It pushes your commits, posts the replies you write, resolves
threads and handles conflicts with the base. You only change files in the worktree and commit them.

## Process

1. **Learn the repo's commands.** Find the build, test and lint commands from its `Makefile`,
   `package.json` scripts or CI config (`.github/workflows/*`). Never assume a toolchain.

2. **CI failures: reproduce first.** Don't do what the error message literally says. Diagnose. For
   each failed check:
   - **Reproduce locally.** Run the repo's failing command to get a tight red loop. If it only fails
     in CI, line up versions and env before guessing.
   - **Localize, then minimize.** Find the failing layer (table below), then shrink to the smallest
     failing case: one test, one file.
   - **Fix the root cause**, not the symptom.
   - **Regression test, red before and green after.** Add or adjust a test that fails without your
     fix and passes with it. Re-run the repo's full check command until it's green.
   - **Never silence a failure.** No deleting or skipping a test, no lint suppression, no loosened
     assertion. A test that now fails means behavior changed, so fix the code, not the test.

   | Category | Tell | Route |
   |---|---|---|
   | Type | type or compile error, signature mismatch | fix the type or the call site at the root |
   | Import | unresolved or circular import, missing symbol | fix the path or export, don't stub it out |
   | Config | failing lint, format or CI step config | match the repo's configured rule, don't suppress |
   | Dependency | version, lockfile or resolution error | fix the manifest and lockfile together |
   | Environment | passes locally, fails only in CI | align runtime, versions and env vars with CI |

3. **Review comments: classify each, then act.**
   - **Non-actionable** (praise, thanks, FYI or status notes, approvals, duplicate summaries,
     automated "no findings" reports, or anything with no concrete defect, question, requested
     change or decision): change nothing and write no reply.
   - **Obvious fix** (a clear bug, a missing test, a style or rule violation, a change with one right
     answer): make it and write a one or two line reply saying exactly what changed.
   - **Author decision** (it changes intended behavior, API shape or scope, or has two or more
     reasonable answers): don't guess. Ask the captain with `needs_decision`, quoting the comment and
     the options you see. Your session resumes with the answer.
   - **When you're not sure which it is, treat it as a decision.**

4. **Commit.** Commit each coherent fix with the repo's commit conventions. Leave the worktree clean
   and the full check command green.

## Your report

End with one entry per worklist item: its id, what you did, and one of `fixed`, `replied`,
`escalated`, `ignored_non_actionable` or `failed`, with the reason when it isn't `fixed`. For `fixed`
and `replied` items, include the reply text for the kernel to post. List the commits you made.

## Red flags

- Doing what the error message literally says without finding the root cause.
- Deleting or skipping a test, suppressing a lint, or weakening an assertion to turn a check green.
- Editing a failing test instead of the code it caught.
- Guessing an author-decision comment instead of asking.
- Writing a reply for a non-actionable comment.
- Pushing, posting on the PR, resolving a thread, rebasing or merging. Those belong to the kernel.
- Working on anything the worklist doesn't name.
- Assuming `npm`, `make` or another tool instead of the command the repo's config uses.

## Verification checklist

- [ ] Every worklist item has an outcome in the report.
- [ ] Each CI fix reproduced a local red loop and has a red-before, green-after regression test.
- [ ] No failure was silenced (no skipped or deleted test, no lint suppression, no loosened assertion).
- [ ] Every author decision went to the captain, not into the code as a guess.
- [ ] The repo's full check command passes and the worktree is clean, with every fix committed.
- [ ] Nothing was pushed or posted.
