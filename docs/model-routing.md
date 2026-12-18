# Let skills own model routing

Status: proposal. This change adds no routing code or config.

The factory skills should own the model table. The software factory app should
resolve it before asking agent-kernel to start a session. The kernel never reads
the table. Workers stay task-agnostic, so we don't need separate pools for
implementers, designers or reviewers.

A worker gets a task and the skills needed to do it. The task determines the
model choice, rather than a permanent worker identity. Within a review, each
reviewer can have its own model and reasoning effort.

## Put the table in one file

Use a root-level `models.json` in software-factory-skills. Ship it with the
same pinned release as the plugins.

| Location | What works | What we'd pay for |
|---|---|---|
| Each skill's frontmatter | The choice sits beside the instructions. | Skill frontmatter isn't a portable routing API. Review needs separate choices for its agent prompts. Comparing the whole policy requires opening many files. |
| Each `registry.json` entry | We already have skill names and owners there. | The registry would mix job ownership and source records with runtime policy. Reviewer agents would need another nested structure. |
| One `models.json` | Skills and the factory app can read the same table. Users can compare routes in one place. | We need a schema, a resolver and a way to include the file in plugin installs. |

Recommend the separate file. Keep `registry.json` as the owner of skill names,
jobs and provenance. Don't copy model values into frontmatter or agent prompts.
Skills should refer to a route key.

Use the owning plugin's qualified skill name as the key. A reviewer key adds
the agent filename without `.md`, such as
`factory-reviewer:review/code-reviewer`. The eight files under
`plugins/factory-reviewer/skills/review/agents/` define those reviewer keys.
The mirrored `write-like-me` skills resolve to the canonical reviewer key.

Each route holds a non-empty, ordered list of candidates. A candidate has
`harness`, `model` and `reasoning_effort`. The field `harness` names the
execution CLI, such as `copilot` or `claude`. It doesn't name a model provider.
`null` effort means use that model's default, not an assumed effort level.

Example fragment:

```json
{
  "schema_version": 1,
  "routes": {
    "factory-worker:implement": [
      {
        "harness": "copilot",
        "model": "gpt-6.1-sol",
        "reasoning_effort": "high"
      },
      {
        "harness": "copilot",
        "model": "mai-code-2",
        "reasoning_effort": null
      }
    ],
    "factory-reviewer:review/code-reviewer": [
      {
        "harness": "copilot",
        "model": "claude-opus-5.5",
        "reasoning_effort": "high"
      },
      {
        "harness": "copilot",
        "model": "gemini-4-carbon",
        "reasoning_effort": "high"
      },
      {
        "harness": "claude",
        "model": "opus",
        "reasoning_effort": null
      },
      {
        "harness": "claude",
        "model": "sonnet",
        "reasoning_effort": null
      }
    ]
  }
}
```

### Example routes

These are starting choices for an experiment, not measured quality or cost
rankings. Model access and supported effort levels must be checked at runtime.
The tuple format below is `(execution CLI, model ID, reasoning effort)`.
Read candidates from left to right. `default` represents JSON `null`.

| Skill or role key | Ordered candidates |
|---|---|
| `factory-worker:implement` | `(copilot, gpt-6.1-sol, high)`, `(copilot, mai-code-2, default)` |
| `factory-worker:pr-fix` | `(copilot, gpt-6.1-sol, high)`, `(copilot, mai-code-2, default)` |
| `factory-worker:diagnosing-bugs` | `(copilot, gpt-6.3-astra, high)`, `(copilot, gpt-6.1-sol, high)` |
| `factory-worker:simplify` | `(copilot, mai-code-2, default)`, `(copilot, gpt-6.1-sol, high)` |
| `factory-worker:validate` | `(copilot, mai-code-2, default)`, `(copilot, gpt-6.1-sol, high)` |
| `factory-captain:plan` | `(copilot, gpt-6.3-astra, high)`, `(copilot, claude-opus-5.5, high)`, `(claude, opus, default)` |
| `factory-reviewer:review` | `(copilot, gpt-6.1-sol, high)`, `(copilot, mai-code-2, default)`, `(claude, sonnet, default)`, `(claude, opus, default)` |
| `factory-reviewer:oss-pr-review` | `(copilot, gpt-6.3-astra, high)`, `(copilot, gpt-6.1-sol, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/code-reviewer` | `(copilot, claude-opus-5.5, high)`, `(copilot, gemini-4-carbon, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/silent-failure-hunter` | `(copilot, gemini-4-carbon, high)`, `(copilot, claude-opus-5.5, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/type-design-analyzer` | `(copilot, gpt-6.3-astra, high)`, `(copilot, claude-opus-5.5, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/pr-test-analyzer` | `(copilot, claude-opus-5.5, high)`, `(copilot, gpt-6.1-sol, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/comment-analyzer` | `(copilot, gpt-6.1-sol, high)`, `(copilot, mai-code-2, default)`, `(claude, sonnet, default)`, `(claude, opus, default)` |
| `factory-reviewer:review/security` | `(copilot, claude-opus-5.5, high)`, `(copilot, gemini-4-carbon, high)`, `(claude, opus, default)`, `(claude, sonnet, default)` |
| `factory-reviewer:review/git-history` | `(copilot, mai-code-2, default)`, `(copilot, gpt-6.1-sol, high)`, `(claude, sonnet, default)`, `(claude, opus, default)` |
| `factory-reviewer:review/prior-pr-history` | `(copilot, gpt-6.1-sol, high)`, `(copilot, mai-code-2, default)`, `(claude, sonnet, default)`, `(claude, opus, default)` |
| `factory-reviewer:oss-pr-review/simplification` | `(copilot, mai-code-2, default)`, `(copilot, gpt-6.1-sol, high)`, `(claude, sonnet, default)`, `(claude, opus, default)` |
| `factory-reviewer:oss-pr-review/claude-code-review` | `(claude, opus, default)`, `(claude, sonnet, default)` |

`oss-pr-review` would reuse the `review/code-reviewer` route for its correctness
agent. Its read-only simplification agent needs its own route because it has a
different output contract from the editing `simplify` skill. The Claude-only
review step gets an explicit route too. These keys select models for existing
work. They don't create new skill owners or require more agents.

Other skills can keep the session model initially. They must report inherited
selection rather than pretend to have resolved a route. Once we make a skill
route-required, a missing entry becomes an error.

### User overrides and a fixed policy per run

Allow a private override at `~/.config/software-factory-skills/models.json`,
with an explicit factory app option to choose a different file. This is a
proposed path and option, not something supported today.

Merge by route key. An override replaces that route's entire candidate list.
Don't append candidates or merge individual tuple fields. That could authorize
a fallback the user meant to remove. Reject unknown keys and empty lists.

The factory app resolves the pinned repo file and the override once per run.
It gives the session a read-only resolved snapshot, plus the pack revision and
a content hash. Sub-agents use that snapshot too. A follow-up round gets a new
snapshot and records any policy change. An edit during a round affects the next
round, not a reviewer already running.

The root file must also reach standalone plugin installs. Package the same
repo table as an install resource, with a pack revision and checksum.
Generated copies aren't separate sources of policy. The install mechanism is
an implementation question below.

## A skill chooses children, not its own session

A running skill can't change the model of the session executing it.
Writing a model name in `SKILL.md` doesn't switch anything.
Copilot CLI and Claude Code support per-sub-agent model selection through their
task or agent tool. Their exact fields and accepted values differ.

For `review`, the parent picks the applicable roles exactly as it does today.
For each role it resolves a route and spawns the reviewer on that candidate's
model. It passes the same pinned scope and trusted guidance. The parent still
checks the evidence, assigns severity and emits the required verdict.
Routing doesn't change those responsibilities.

`oss-pr-review` applies the same rule to its correctness and read-only
simplification agents. Its extra Claude review must use a supported Claude
execution path. A Copilot task call can't launch Claude Code just because the
table contains a Claude candidate. Where the required path isn't available,
report the missing review rather than claim the step ran.

Don't spawn extra agents just to exercise the table. The caller's delegation
rules still decide whether to delegate. If a review runs inline, record that
it used the parent model and that separate reviewer routing wasn't applied.
If the run requires distinct reviewer models, report that requirement unmet
instead of substituting an inline review.

### Single-agent skills

Prefer launch-time selection for sustained work in one context. Use an
orchestrator when a captain needs to delegate a bounded task without restarting
the conversation.

| Skill or task | Proposed execution |
|---|---|
| `implement` | Launch a dev session on its route. Keep the edit and test sequence in that session. In a captain session, delegate one agreed implementation slice with the plan and worktree limits. |
| `pr-fix` | Launch the follow-up session on its route. Keep local fixes and commits together. Delivery stays outside the worker. |
| `diagnosing-bugs` | Prefer its launch model for a long investigation. A captain can delegate a bounded reproduction or investigation with a concrete report contract. |
| `plan` | In a captain session, delegate the technical design and plan draft on its route. The captain supplies settled requirements and accepts or revises the result. A dedicated planning session can use launch-time selection instead. |
| `simplify`, `validate` | Use their launch route in a dedicated task. In a mixed session, delegate only when the work warrants it. Otherwise report the inherited parent model. |
| `clarify`, `grill-me`, `diagnostic-reasoning`, `validation-supervision` | Keep interactive decisions and supervision in the captain session. Don't move user questions or validation ownership into a child to change models. |
| `stow`, `to-tickets`, `write-like-me`, `build-write-like-me` | Keep the parent model initially. The profile builder's existing source workers can get separate routes later. |

An orchestrator passes acceptance criteria and applicable skill instructions
to the child. It doesn't assume skills or context are inherited. The child
returns its artifact and model record. The parent owns acceptance and the
lane's terminal report. Only one session edits the worktree at a time.

A cheaper parent is still doing real work when it accepts a design or filters
review findings. We need to measure that choice too, rather than assume only
the children's models matter.

## The factory app resolves the launch model

The software factory app picks the top-level model for a lane. The user picks
it for a captain session. A skill cannot replace either choice after launch.

This follows the proposed boundary in agent-kernel's
`docs/design/kernel-app-split.md`. Its app interface has `Launch`, which returns
a `LaunchPlan` carrying the model. The kernel launches the supplied plan,
refuses choices its execution adapter can't run, and records what was used.
It doesn't resolve factory roles or read model config.

The related kernel proposals are venkatsowrirajan/agent-kernel#244 for a
per-lane model and venkatsowrirajan/agent-kernel#251 for reviewer-model rotation.
The follow-up in agent-kernel belongs in the software factory app. It should
consume the shared table instead of adding role-to-model choices to the kernel.

| Lane work | Launch route |
|---|---|
| Dev implementation | `factory-worker:implement` |
| Dev PR follow-up with comments, failed checks or conflicts | `factory-worker:pr-fix` |
| Review of the author's local change | `factory-reviewer:review` |
| Report reviewing someone else's PR | `factory-reviewer:oss-pr-review` |
| Other report task | The skill explicitly named in its brief, or the existing launch default if no routed skill applies |

The factory app knows the lane's work and brief. Give it a small lookup:
resolve the skill key, load the pinned policy and user override, then select
the first usable candidate for an allowed execution CLI. Put the resolved
execution CLI, model and effort into the launch request passed to the kernel.
`LaunchPlan` already carries a model in the split design. Use the existing
execution selection path and add a generic effort field only if needed.
Don't add a factory role or config parser to the kernel.

The app also supplies the resolved snapshot in the brief or another supported
session input. It records the selected route and policy hash as factory
metadata. The kernel records the actual launch choice without interpreting
the route. A capability refusal goes back to the app, which may select the
next permitted tuple. The kernel never chooses a fallback itself.

If a follow-up needs a different parent model, the app requests a fresh session
through the launch plan and supplies the prior work in its brief. Don't assume
resuming a session applies a new launch model. The split design already includes
a fresh-session choice in `LaunchPlan`.

Keep model policy out of scheduler code. The kernel owns generic worker
capacity and session execution. The factory app owns PR monitoring and
delivery. A follow-up that needs code changes uses `pr-fix`. Watching CI or
waiting for merge doesn't need a new model role. Review rounds select the
review route again.

For captain sessions, an explicit user model wins. Without a factory app
integration, the table can choose children but cannot choose the captain's
parent model.

For lanes, keep any explicit per-run model override above the table and record
it as an override. Otherwise, a route-required task must resolve successfully.
During rollout, tasks not yet opted in keep the existing launch behavior.

The launch integration is a small follow-up in agent-kernel's factory app.
This repo owns the schema and resolution contract. The app reads them and
hands resolved values to the kernel. Any execution-adapter work stays generic.
The README also says pinned reviewer plugins aren't yet loaded by report and
review lanes. That separate integration must land before those lanes can use
the routing skills.

## Execution differences and fallbacks

Model IDs belong to an execution CLI's catalog. Copilot IDs such as
`claude-opus-5.5` and `gemini-4-carbon` aren't portable Claude Code IDs.
Claude Code supports model names such as `opus` and `sonnet`. Those aliases can
change their target, so record the resolved model version when exposed.
Don't translate IDs by guessing.

Copilot's task tool accepts a model and a reasoning-effort override. Claude's
agent interface also selects a model, but effort support depends on its version
and interface. An adapter must check those capabilities before promising the
requested tuple. Don't turn `high` into a guessed token budget. If an effort
setting isn't supported, skip that candidate or use a later explicit candidate
with default effort.

For a sub-agent, consider only candidates for the current execution CLI and
preserve their order. The factory app may consider another CLI only when the
caller has allowed it and that CLI has the required tools and plugins. The table
doesn't grant access or permission to move work to another provider.

Try the first eligible candidate. On a confirmed unavailable model, unsupported
effort or capacity rejection before task execution, record the reason and try
the next eligible candidate. Attempt each candidate at most once per selection.
Don't retry a denied operation through another model.
Invalid config and task failures aren't model availability failures.
After a child has changed files, stop and report an execution failure rather
than replay the task on a fallback without reconciling its partial work.

Never select a model outside the list. A later candidate can cost more than an
earlier one, as the example `simplify` route allows, but its position explicitly
authorizes that fallback. Don't infer permission from a label like "stronger".
When every candidate is unavailable, report the attempted choices and block.
Don't fall back to the parent model without an explicit table entry for it.

Record the effective model and effort when the execution CLI exposes them.
If it silently changes a requested value, report the mismatch. If it exposes
no confirmation, mark the effective value unknown. Don't call a requested
model a verified selection.

### Config checks

Extend `go run ./tools/skillcheck` in the implementation change. It should reject
unknown schema versions, duplicate keys and unknown fields. Skill keys must
match `registry.json`. Reviewer keys must match the eight agent files, and
additional task-role keys must have declared owners such as `oss-pr-review`.
Reject unknown roles and empty candidate lists.

Require a known execution CLI, a non-empty model ID and a valid effort value
or `null` in every tuple. Check that every route-required skill and reviewer
has an entry. For each enabled review CLI, check that every required child
route has a candidate for that CLI, including after user overrides. A non-empty
list for another CLI doesn't count.
Use runtime capability checks for account-specific availability.
Static checks can't prove that an account can use a model.

Test whole-list override replacement, stable ordering, unsupported effort,
unavailable models and exhaustion. Check that a child can't cross execution
CLIs through a task call. Run the same resolver fixtures against the factory
app's lookup so the two consumers don't choose differently. Check that the
kernel receives only resolved execution choices and refuses unsupported plans.

## Report what actually ran

Every parent and child should emit a model-use record. Put it in structured
run metadata, with a short table in the lane completion or review report.
Don't put operational metadata into the user's postable review drafts.

Record the run and parent IDs, skill or reviewer key, pack revision, resolved
policy hash and override source. Include each attempted tuple and rejection
reason, the selected tuple, and the effective model and effort when known.
Distinguish table selection from explicit user choice and inherited selection.
Attach outcome and elapsed time to each attempt.

Include input and output tokens when available, with cache usage reported
separately. Report billed cost only when the execution system provides it.
Otherwise say cost is unknown, or label it an estimate with its price source,
date and billing basis. Subscription credits aren't measured dollar cost.
Count failed attempts and the parent session, not only successful reviewers.

Compare routes on similar tasks with the same scope and checks. Track accepted
findings, missed defects found later and rework alongside time and usage.
The example table is a hypothesis about which models fit each task. We have
no measured savings or quality improvement to claim yet.

## Rollout

Start with reviewer agents only. Add the schema, resolver and reporting in this
repo, then teach `review` and `oss-pr-review` to select their existing children.
Keep parent launch behavior unchanged in phase 1. Run routing tests and reviewer
evals in both Claude and Copilot sessions, including model-unavailable cases.
Verify that each required reviewer has an eligible candidate before enabling
routing for that CLI. Existing evals cover dev workers,
not reviewer quality, so they can't establish the benefit on their own.

Next, make the small factory app launch integration in agent-kernel. The app
uses the same pinned policy for dev, report and review lanes and their follow-up
rounds, then passes resolved choices in the launch plan.
Gate adoption on the reviewer-plugin loading support noted above.
Replace independent reviewer rotation with table-driven choices before enabling
both, so one mechanism doesn't override the other.

Then try bounded `plan` and `implement` orchestration in captain sessions.
Keep a control using the current session model. Promote routes based on measured
results. Roll back by disabling routing for new runs or pinning the prior pack.
Don't change an active run's snapshot.

## Decisions still needed

| Question | Recommendation | Trade-off |
|---|---|---|
| How do standalone plugins get the root config? | Generate a checked install resource from the pinned root file. Choose the supported packaging path before phase 1 ships. | One source stays authoritative, but release checks must catch missing or stale copies. |
| Do we allow fallback to another execution CLI? | Keep phase 1 within the current CLI. Add factory app launch selection across CLIs later if needed. | Fewer availability options, but no surprise changes to tools, login or execution behavior. |
| Can fallbacks cost more? | Only when a later tuple explicitly allows it. Users can replace a route with a shorter list. | Better availability can increase spend. We don't yet have comparable measured costs for these choices. |
| How much work should a captain delegate? | Delegate bounded design and implementation work. Keep interactive decisions and acceptance in the parent. | A child adds startup and context-transfer work. Parent reasoning can still limit the result. |
| Should reviewer models rotate? | Start with a fixed model per reviewer role. Add explicit variants only after comparable evals exist. | Fixed choices are easier to compare. They provide less model diversity across rounds. |
| Should private overrides apply to follow-ups? | Resolve them at each round start and record the hash. | Users can tune an active lane's next round, but two rounds may use different policies. |
| Do we need hard spend limits? | Treat them as a separate factory app requirement. The ordered list only controls allowed choices. | A model list doesn't cap tokens, retries or the number of agents. |

## References

Current skill behavior comes from `registry.json` and the `SKILL.md` files
under `plugins/`. The reviewer role names come from
`plugins/factory-reviewer/skills/review/agents/`. `README.md` describes pack
pinning, plugin loading and the current eval limits.

Copilot behavior was checked against this build's CLI documentation for
`/model`, `/subagents` and reasoning effort, plus its exposed task-tool schema.
Claude's sub-agent model selection is documented at:
https://code.claude.com/docs/en/sub-agents

The app and kernel launch boundary is proposed at:
https://github.com/venkatsowrirajan/agent-kernel/blob/main/docs/design/kernel-app-split.md
