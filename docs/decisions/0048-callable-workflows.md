# 0048. A business's own workflows as callable components

**Status:** Accepted (2026-10-24)

## Context

[0047](0047-composable-templates.md) made the library's callable templates steps of a workflow: a template with typed run inputs and outputs is expanded into the calling workflow at deploy, so its approvals, payments and waits run in one run with one history and one set of exactly-once rules. It left one thing undecided: a business's own workflows as callable components, a private library. The need is the same as for templates. A business builds "Check a customer's credit" once and wants it inside "Approve a loan" and "Open a trade account"; a payroll run it has shaped to its own rules is what its month-end workflow should call, not a copy. Today the only ways are copying the steps (two copies to keep in step) or `subflow`, which is still unsupported at run time and, when it comes, runs a child run with its own history.

## Decision

1. **A workflow with `outputs` is callable.** wd/v1 gains a top-level `outputs`, with the shape a callable template's has: typed values over the workflow's own top-level steps, with an optional chain for a step that may not run. A workflow that declares outputs keeps the rules a callable template keeps (an inputs schema, no types, short step ids, no `respond` step, the trigger read only as `trigger.body` or under `has()`), checked by `engine/wd.Validate` as one set of rules shared with the template library. Without outputs a workflow is what it was.
2. **A template step names it by id.** The `template` step gains `workflow` (the workflow's UUID) as the alternative to `template`; exactly one is given, and a workflow takes no `params`. Everything else is the template step as built: the expansion into `<id>__body`, `<id>__input` and `<id>`, the id budget, the depth and cycle limits, `origin` on the expanded steps, the inherited rules, readiness and the run's pinned expansion.
3. **The published version is the component.** A workflow is callable once it has a published version, and that version is what a step uses: it is read as a template with no parameters (`runtime.WorkflowTemplate`), pinned with the calling version in `workflow_template_pins` under the workflow's id, and offered in `template_updates` when a newer version is published, so a change to the called workflow reaches its users only when they save. A draft that names a workflow with no published version, or one without outputs, carries the problem until there is one.
4. **One resolver.** Every place that finds a template step's template takes a resolver (`expansion.Templates`): the library, or `runtime.Callables`, which answers a UUID from the business's workflows and anything else from the library. The publishing checks, pins, readiness, the run's expansion, the AI builder's dry run and policy rules, and the read-back use it.
5. **Only the business's own.** Another business's workflows are not found; an embedded app's end user may not name one of the partner's customer's workflows (`workflow:<id>` in `not_allowed`); a workflow may not use itself; a chain that comes back to itself is refused as a cycle.
6. **Surfaces.** `GET /v1/workflows/callable` lists the callable workflows with their inputs, outputs and effect. The editor's template step picker gains a "Your workflows" group, and the inputs editor a "What it gives back" editor for the outputs. The SDK gains `outputs` on the header and `callWorkflow(id, input)`. The AI builder's context lists the callable workflows and its prompt says how to use one. The read-back says what a template step uses and what it does, for templates and workflows alike, in the five languages.

## Alternatives considered

| Alternative | Why not |
|---|---|
| `subflow` (a child run) | Its guarantees would have to span two runs, as 0047 found; and it does not exist at run time yet. It stays for workflows that must run and change on their own |
| Promote a workflow into the library | The library is Taskiem's, tested and shipped; a business's workflow is its own, changed on its own schedule. Pinning the published version gives the same safety without a second place to keep it |
| Any version callable, chosen by the caller | Two workflows could call two versions of the same component; the editor would have to explain versions. The published version is the one the business stands behind, and the update offer tells each user when it moved |
| Outputs declared on the version rather than the definition | The definition is what flow code, Git and the SDK carry; outputs belong with the steps they read |

## Consequences

- wd/v1 gains top-level `outputs` and the `workflow` field of a template step ([contract](../contracts/wd-v1.md#callable-workflows)). The template library's `checkCallable` now calls `wd.CheckCallable`, so the two cannot drift.
- `runtime.PinTemplates`, `PinnedTemplates`, `TemplateUpdates`, `wdtest.RunCaseWith`, `wdtext.DescribeWith` and the builder's `PolicyFindingsWith`, `HappyPathWith` and `DryRunWith` take a resolver; the library-only forms remain.
- A pinned workflow is a template keyed by a UUID: the pins table's id check already allows it.
- An expansion with template steps and no capability steps stores an empty list of choices (it stored null, which the table refuses; found while testing this).
- Templates in the connector catalogue for other publishers remain undecided.

## Provenance

From the review of 0047 as built (2026-10-24): the founder asked for the two items left undone there that could be done without `subflow`, the read-back of what a template step does and a business's own workflows as callable components.

## Amendment, 2026-12-22: a version runs a workflow only as it pinned it

Point 3 said a calling version pins the published version when it is saved, and that a draft naming a workflow with no published version carries the problem until there is one. It did not say what pins that draft once the workflow is published. Nothing did: the checks and every run found the workflow's newest published version instead. In an environment that takes versions by promotion, a new publication of the called workflow then ran without a promotion.

1. **Pinned at publish.** Publishing a version pins each of the business's workflows its template steps use that it did not pin when saved, as the workflow is published at that moment. A pin already written stays.
2. **No pin, no run.** A version that is not a draft finds one of the business's workflows only among its pins. Without one its checks, its promotion, its deploys and its runs are refused in plain words. A draft's checks still read the workflow as published now, which is what publishing would pin.
3. **The library is Taskiem's.** A library template with no pin is still read from the library the release ships. Only a release of Taskiem changes it, never a member of the business, so it stays outside this rule.
4. **A pin names its version.** `workflow_template_pins.source_version` is the version of the workflow a pin keeps. Migration 01670 fills it for pins already written, and pins every version that is not a draft and lacked a pin to the workflow's published version as it was then: what it would have run next. A step whose workflow is gone, has no published version or declares no outputs cannot be pinned. Its runs were refused before and still are. The migration reports their number as a notice.

## Amendment, 2026-12-22: the authors of a pinned workflow are authors of the calling version

Four-eyes publishing asks for a second person: not the version's author. A calling version carries the workflows it pins into every environment it reaches, whoever wrote them. So a member could write a workflow's next version, wait for a colleague to save the workflow that calls it, and promote the colleague's version themselves.

1. **Authors.** For publish approval and for promotion, the authors of a version are whoever wrote it, the members behind its Git commits, and the same for each version of the business's workflows it pins, at any depth (`workflow_template_pins.source_version`).
2. **Saving still takes the newest.** The next version saved pins the workflow's published version, as point 3 says and the update offer shows. Keeping the earlier pin unless the author asks for the newer one was considered. It needs a new field on every save, in the editor, the SDK and Git, and it leaves a business running old steps without knowing. Counting the authors closes the gap without changing what a save does.

## Amendment, 2026-12-22: every version of a pinned workflow since the one pinned before

The amendment above counted the authors of the one version a pin keeps. A promotion counts every version of the calling workflow since the one the environment runs, so that a later small edit by someone else does not make an earlier change theirs. The same edit, made to a workflow run as a step, did: Xavier writes its next version, a colleague saves it again with a word more and publishes that, and the calling workflow's next version pins the colleague's. Xavier was then a second person for his own change.

1. **Every version since.** For each of the business's workflows a deploy's versions pin, the authors (and the makers Taskiem cannot tell) are those of every version of it above the one pinned by the calling version the environment has now, up to and including the one pinned now. Where the environment has no version of the calling workflow, or that version pinned none of it, that is every version up to the one pinned now. The version pinned now always counts.
2. **At any depth.** A calling version's pins already name every workflow it runs, at any depth, so the same rule covers a workflow that runs a workflow.
3. **Publish approval and promotion alike** (`changeSpans`, `api/governance.go`).
