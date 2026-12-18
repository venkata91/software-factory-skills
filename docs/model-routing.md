# Let skills declare capability tiers

Status: proposal. This change adds no routing code or config.

Factory skills should declare the capability each task needs. agent-kernel
should resolve that requirement against its model catalog and lease capacity
for the run. Workers stay task-agnostic. We don't need separate pools for
implementers, designers or reviewers.

Skills and role prompts never name a concrete model. They name a tier and
optional constraints. The kernel catalog owns model IDs, supported execution
CLIs and reasoning effort.

## Scope decision

The user changed the scope on 2026-12-18. Captain message 2 for lane `l6cdee2`
relayed that direction:

> Narrow the doc to the skills side of a shared design. The concrete model
> catalog moves to agent-kernel (a separate design doc is being written there).

> Skills and roles never name a concrete model.

The same message fixed the execution policy:

> no model change mid-session (the model is fixed per run). If a reviewer's
> floor tier is unavailable, the lane asks the user. Escalating one tier on
> deterministic signals is automatic within a per-lane budget. Model leases
> are in scope.

This decision replaces the original brief's concrete model table and
kernel-side lookup of skill roles. Skills own requirements. The kernel owns
the catalog, resolution and leases. It also replaces downward fallback for an
unavailable reviewer floor with a user decision.

The sections below follow this revised scope. Concrete model assignments and
their fallback order must be reviewed in the companion catalog proposal,
not inferred from this skills table.

## Shared design boundary

This doc covers the skills side. The companion design is the source of tier
definitions, their ordering and concrete model choices:

https://github.com/venkatsowrirajan/agent-kernel/blob/main/docs/design/model-catalog.md

That is the planned location of a separate prerequisite, not a spec supplied
by this PR. Until the catalog proposal lands and its contract is versioned,
the routing described here cannot be implemented or enabled end to end.
Tier names below are examples for that contract, not a second catalog.

| Owner | Responsibility |
|---|---|
| Factory skills | Declare each role's tier and constraints. Use the resolved choice when spawning a child. |
| Software factory app | Select the run's role, read its requirement and bind task context such as the implementing run. |
| Kernel catalog and lease service | Resolve a tier to an eligible model and effort. Reserve capacity, enforce the lane budget and record usage. |
| Execution adapter | Launch the supplied choice or explicitly refuse unsupported settings. |

The kernel doesn't read the skills table or learn what an implementer does.
The app passes a requirement to a generic catalog service. Changing which
model meets a tier doesn't require a skill edit.

## Put role requirements in one file

Use a root-level `roles.json` in software-factory-skills. Ship it with the same
pinned release as the plugins.

| Location | What works | What we'd pay for |
|---|---|---|
| Skill frontmatter | The requirement sits beside the instructions. | Review has several agent prompts with different requirements. We would need to gather policy from many files. |
| `registry.json` | Skill names and owners already live there. | Job ownership and provenance would mix with execution requirements. Reviewer roles would need another nested structure. |
| Separate `roles.json` | The app and skills read one role-to-tier table. | We need schema checks and a way to include the file in standalone plugin installs. |

Recommend the separate file. Keep `registry.json` as the owner of skill names,
jobs and provenance. Skill instructions refer to role keys, not copied tier
values. Don't put model IDs or ordered model fallback lists in either file.
Those belong to the kernel catalog.

Use the owning plugin's qualified skill name as the key. A reviewer key adds
its agent filename without `.md`, such as
`factory-reviewer:review/code-reviewer`. The eight files under
`plugins/factory-reviewer/skills/review/agents/` define those reviewer keys.
The mirrored `write-like-me` skills use the canonical reviewer key.

Example fragment:

```json
{
  "schema_version": 1,
  "roles": {
    "factory-worker:implement": {
      "tier": "strong"
    },
    "factory-reviewer:review/code-reviewer": {
      "tier": "frontier",
      "constraints": {
        "not_family": "implementer",
        "long_context": true
      }
    }
  }
}
```

`not_family: implementer` refers to a named context binding. It isn't a model
name or a family name. The app binds it to the implementing run's recorded
model provenance. The kernel excludes that family, rather than merely choosing
a different model ID from the same family. If several implementing runs
contributed, the binding includes all their families.

If a requested binding is missing, ask for a decision. Don't guess the family
or drop the constraint. `long_context` asks for the catalog's long-context
capability. This doc doesn't define a token threshold.

### Example role-to-tier table

These are proposed requirements, not measured model rankings. A tier is the
role's capability floor. The catalog defines which choices meet it.

| Role key | Tier | Constraints |
|---|---|---|
| `factory-worker:implement` | `strong` | None |
| `factory-worker:pr-fix` | `strong` | None |
| `factory-worker:diagnosing-bugs` | `frontier` | None |
| `factory-worker:simplify` | `strong` | None |
| `factory-worker:validate` | `strong` | None |
| `factory-captain:clarify` | `strong` | None |
| `factory-captain:plan` | `frontier` | `long_context` |
| `factory-captain:grill-me` | `strong` | None |
| `factory-captain:to-tickets` | `strong` | None |
| `factory-captain:stow` | `fast` | None |
| `factory-captain:diagnostic-reasoning` | `frontier` | None |
| `factory-captain:validation-supervision` | `strong` | None |
| `factory-captain:build-write-like-me` | `strong` | None |
| `factory-reviewer:write-like-me` | `strong` | None |
| `factory-reviewer:review` | `strong` | None |
| `factory-reviewer:oss-pr-review` | `frontier` | None |
| `factory-reviewer:review/code-reviewer` | `frontier` | `not_family: implementer`, `long_context` |
| `factory-reviewer:review/silent-failure-hunter` | `frontier` | `not_family: implementer` |
| `factory-reviewer:review/type-design-analyzer` | `strong` | `not_family: implementer` |
| `factory-reviewer:review/pr-test-analyzer` | `strong` | `not_family: implementer` |
| `factory-reviewer:review/comment-analyzer` | `fast` | `not_family: implementer` |
| `factory-reviewer:review/security` | `frontier` | `not_family: implementer` |
| `factory-reviewer:review/git-history` | `fast` | `not_family: implementer` |
| `factory-reviewer:review/prior-pr-history` | `strong` | `not_family: implementer` |
| `factory-reviewer:oss-pr-review/code-reviewer` | `frontier` | `long_context` |
| `factory-reviewer:oss-pr-review/simplification` | `strong` | None |
| `factory-reviewer:oss-pr-review/claude-code-review` | `frontier` | None |

The OSS correctness task can reuse the local code-review prompt with its own
requirement key. It doesn't assume we know which model, if any, implemented
someone else's PR. A caller can add a family exclusion when it has that
provenance. Extra task-role keys stay owned by their existing skills.
They don't create new skill owners or require additional agents.

The app takes a requirement snapshot at run start and records the pack revision
and content hash. Children use that snapshot. Standalone plugin installs need
the same table as a packaged resource. Generated copies must match the pinned
root file. There must not be a separate hand-maintained table per plugin.

## Resolve and lease before fan-out

A skill can't change the model of its running session. Copilot CLI and Claude
Code both accept a model choice for a sub-agent, so the parent can apply a
resolved choice when it creates a child. The exact model IDs and effort fields
come from the catalog response and execution adapter, not the skill prompt.

`review` picks applicable roles using its existing rules. For each child:

1. Read the role's tier and constraints from the pinned table. Include the
   active execution CLI and any required context bindings.
2. Ask the kernel to resolve the requirement and acquire a model lease through
   a worker tool. Include a stable request identity for that child attempt.
3. Spawn only after the lease is granted. Pass the resolved model and supported
   effort setting through the task or agent tool. Give the child the pinned
   review scope, trusted guidance and output contract. If spawning fails,
   release the unused lease.
4. Associate the returned child ID with the lease. Collect its report and close
   the lease when execution ends, including failure or cancellation.

This describes a proposed worker-tool contract, not an existing tool name.
The kernel catalog design owns its concrete schema and lifecycle rules.
A retried tool request must not allocate a second lease for the same attempt.
Reserve only children that can start now. Don't hold an idle batch of leases
while waiting for the rest of the batch.

A lease covers actual execution, not just model selection. A cancellation
request alone doesn't release capacity. Confirm execution has stopped first.
After parent failure or session loss, the kernel reconciles abandoned leases
with execution state before reclaiming capacity.
If the execution integration can't associate a child with its lease, report
that limitation rather than claim the reservation is enforced.

`oss-pr-review` follows the same sequence for its correctness and read-only
simplification agents. Its Claude-specific review step also needs a lease.
A child stays on the parent's execution CLI. A catalog choice for another CLI
doesn't make a task call launch that CLI.

If the active CLI can't run an eligible choice, report it through the worker
tool. Don't translate model IDs or discard effort settings. The kernel can
consider another eligible catalog choice without changing the role's floor
or constraints. An unsupported required review remains incomplete.

The parent still checks evidence, assigns severity and emits the required
verdict. Tier routing doesn't change review scope, delegation limits or
delivery authority. Don't spawn agents just to exercise the table.

## Launching a run

The factory app passes the run's role, tier and bound constraints to the kernel
at launch. The role is an opaque reporting label to the kernel. It doesn't
trigger a kernel-side lookup of factory skills.

| Run's work | Requirement key |
|---|---|
| Dev implementation | `factory-worker:implement` |
| PR follow-up with comments, failed checks or conflicts | `factory-worker:pr-fix` |
| Local review | `factory-reviewer:review` |
| Report reviewing someone else's PR | `factory-reviewer:oss-pr-review` |
| Other report task | The skill explicitly selected in the brief |

The kernel resolves and leases the launch choice through the same catalog used
by the worker tool. The launch contract carries the requirement and resulting
lease reference. Its execution path supplies the resolved model and effort to
the adapter. The app's `LaunchPlan` already carries a model in the proposed
kernel-app split. Extend that generic contract as needed for tier requests and
leases, without moving the skills table into the kernel.

The related work is venkatsowrirajan/agent-kernel#244 for a per-lane model and
venkatsowrirajan/agent-kernel#251 for reviewer-model rotation. The catalog design
must settle how those launch paths consume tier resolution. This repo only
defines the skill requirements and their use.

The model is fixed for the whole run. A later skill invocation doesn't switch
the parent model. If the run's current choice can't meet a newly required tier
or constraint, delegate a separately leased child or request a fresh run.
Don't claim the requirement was met by continuing inline.

| Skill or task | How it uses the requirement |
|---|---|
| `implement`, `pr-fix`, `diagnosing-bugs` | Prefer a launch choice for the sustained edit, test or investigation work. A captain can instead delegate a bounded task under a child lease. |
| `plan` | A captain can lease a child for technical design and the plan draft. A dedicated planning run uses its launch lease. |
| `review`, `oss-pr-review` | The parent uses its launch choice. Each selected reviewer gets a separate lease for its own requirement. |
| `simplify`, `validate` | Use a dedicated run or a bounded child when the parent doesn't meet the requirement. |
| Interactive questions, supervision and prose skills | Stay in the parent when its fixed choice meets the requirement. Don't transfer user decisions or validation ownership merely to change tiers. |

An orchestrator passes acceptance criteria and applicable skill instructions
to its child. It doesn't assume context or skills are inherited. The parent
owns acceptance and the terminal lane report. Only one session edits the
worktree at a time.

A standalone captain session needs the kernel worker-tool connection to obtain
leases for routed children. Without it, report tier routing as unavailable.
The user still chooses the captain's parent model. Don't claim a table entry
can replace that existing session's model.

## Unavailable floors and escalation

If a reviewer's floor tier is unavailable under the active constraints, the
lane asks the user. It doesn't run a lower-tier reviewer or silently remove
`not_family`. Report the blocked role and the unmet requirement. The user can
choose to wait or explicitly authorize a changed requirement.

Unavailability alone isn't permission to escalate. Moving one tier higher on
deterministic evidence is automatic within the per-lane budget. The kernel
checks the catalog's tier order and the remaining budget before granting the
new lease. It must preserve the role's other constraints.

For example, evidence could be an exhausted configured test-repair attempt
limit, with the failed command and results attached. A model's own claim that
it needs more reasoning isn't deterministic evidence. The catalog contract
must define accepted evidence and prevent the same event being charged twice.

Escalation starts a fresh run or child attempt, never a mid-session model
change. Pass a checkpoint of the work and reconcile partial edits before a new
attempt starts. One escalation moves one adjacent tier, not several at once.
Further attempts remain subject to the lane budget. If the budget is exhausted
or no higher eligible tier exists, ask the user rather than bypass the limit.

## Validate the requirements

Extend `go run ./tools/skillcheck` in the implementation change. It should
validate the role file against the shared catalog contract, including:

- A supported schema version, known fields and unique role keys.
- Every registered skill and each of the eight reviewer agent files has a
  requirement. Mirrors resolve to the canonical skill rather than a new owner.
- Extra task-role keys have a declared owning skill. Unknown roles fail.
- Each entry has a non-empty tier known to the catalog contract. Skills can't
  invent a tier or redefine its ordering.
- Only supported constraints appear, with valid types and declared context
  bindings. Reject concrete model, family, effort and fallback-list settings.

Skillcheck needs a versioned tier and constraint schema from the catalog
design. It must work offline against that contract. It doesn't need the user's
live model inventory to validate this repo.

Runtime resolution separately checks whether the active CLI has an eligible
choice for the requested tier and constraints. A non-empty catalog entry for
another CLI doesn't count. Test that case for both Claude and Copilot reviews,
along with missing family provenance, denied leases and unavailable floors.
Also check that escalation starts fresh execution and respects the lane budget.

## Reporting and rollout

Record the role, requested tier, constraints, pack revision and requirement
hash. Associate each child with its lease and the actual model and effort
reported by the execution system. Include the catalog revision, escalation
evidence and any unmet requirement. Distinguish a requested choice from a
confirmed one. Keep this metadata out of postable review drafts.

Start with reviewer agents and the worker-tool lease integration. Keep parent
models unchanged in that phase. Enable routing only where all required roles
can resolve and their leases can be tracked. An unavailable floor still asks
the user. The separate pinned reviewer-plugin loading support noted in the
README remains a prerequisite for those lanes.

Next, connect the factory app's launch requirements to the catalog and leases.
Then use bounded child tasks for captain planning and implementation.
The table, worker-tool contract and catalog schema must be version-compatible
before enabling either path. This proposal doesn't implement those changes.

## Open decisions

The scope decision above settles catalog ownership, fixed-per-run models,
reviewer floors and budgeted escalation. Those choices aren't reopened here.
The skills-side trade-offs still need a decision:

| Question | Recommendation | Trade-off |
|---|---|---|
| Accept `roles.json` rather than frontmatter or registry entries? | Keep one role-to-tier file with registry-backed ownership checks. | Easier to inspect all role requirements, but the file must ship with each plugin install. |
| How should standalone plugins receive that file? | Generate a checked resource from the pinned root table. | Avoids separate policy copies, but adds a packaging check. |
| How should skillcheck get the catalog contract? | Pin a versioned tier and constraint schema that works offline. | Checks are repeatable, but schema changes need a coordinated update across repos. |
| What must land before phase 1 is enabled? | Require the catalog contract and tracked child leases, including failure and cancellation handling. | Delays adoption until both sides are ready, rather than claiming tier routing without enforceable leases. |

## Follow-ups

Per-model capacity tuning belongs with the catalog and lease service.
Cost accounting and evals-based tier ranking are separate work. Any cost
claim must be measured or clearly marked as an estimate.

Measure orchestration overhead and parent acceptance quality before expanding
delegation. Those questions don't require concrete model policy in skills.

## References

`registry.json` owns skill names and jobs. The skills under `plugins/` define
their execution and reporting boundaries. The reviewer agent files define the
eight local reviewer roles. `README.md` describes pack pinning and plugin loading.

The kernel-app boundary is proposed at:
https://github.com/venkatsowrirajan/agent-kernel/blob/main/docs/design/kernel-app-split.md

Claude's per-sub-agent model selection is documented at:
https://code.claude.com/docs/en/sub-agents
