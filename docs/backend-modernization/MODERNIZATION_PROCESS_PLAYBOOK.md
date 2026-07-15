# AgriSompu Backend Modernization Execution Playbook

**Document role:** Canonical process-control document for the post-audit
backend modernization program.\
**Project:** AgriSompu agricultural insurance backend\
**Status:** ACTIVE\
**Audit status:** FROZEN / READ-ONLY\
**Modernization status:** PRE-IMPLEMENTATION SETUP\
**Current task:** `BACKEND-CODEX-P0-001`\
**Current phase:** Repository setup → task reconnaissance

------------------------------------------------------------------------

## 1. Purpose

This document defines the mandatory engineering process for converting
the frozen backend audit into controlled corrective code changes.

Its purpose is to prevent:

-   divergence from the audited improvement backlog;
-   uncontrolled AI-generated refactoring;
-   implementation of multiple backlog tasks in one patch;
-   accidental modification of frozen audit evidence;
-   task selection that violates HARD dependencies;
-   acceptance of code merely because it builds;
-   undocumented implementation decisions;
-   opportunistic dependency upgrades or architecture redesign;
-   loss of traceability between audit finding, task, source change,
    test, and validation result.

This document governs **how modernization work is executed**. It does
not replace the frozen audit and does not redefine audit findings,
maturity scores, parameter scores, task IDs, or canonical task
priorities.

------------------------------------------------------------------------

## 2. Canonical source hierarchy

When sources disagree, use this precedence order.

### 2.1 Application source truth

The actual repository implementation is the final authority for current
runtime behavior.

Source inspection may reveal implementation facts that affect **how** a
task is implemented.

Source inspection must not silently rewrite the frozen audit.

### 2.2 Frozen audit corpus

Directory:

`docs/backend-audit-codex/`

This directory is **READ-ONLY CANONICAL AUDIT EVIDENCE** during
modernization.

Primary final artifacts:

-   `docs/backend-audit-codex/final/15-master-improvement-backlog.md`
-   `docs/backend-audit-codex/final/16-task-dependency-analysis.md`
-   `docs/backend-audit-codex/final/17-prioritization-analysis.md`
-   `docs/backend-audit-codex/final/18-previous-gemini-audit-comparison.md`
-   `docs/backend-audit-codex/final/AI_HANDOFF_REPORT_CODEX.md`
-   `docs/backend-audit-codex/final/AUDIT_INDEX.md`
-   `docs/backend-audit-codex/validation/FINAL_VALIDATION_REPORT.md`

Canonical audit baseline:

-   Total tasks: 30
-   P0: 3
-   P1: 5
-   P2: 5
-   P3: 7
-   P4: 7
-   P5: 2
-   P6: 1
-   HARD dependencies: 6
-   SOFT dependencies: 14
-   SEQUENCING_PREFERENCE dependencies: 13
-   Current raw maturity score: 1.44/5
-   Target raw maturity score: 3.77/5
-   Target attainment: 38.25%
-   Final audit validation: 40/40 PASS

The audit explains **WHAT IS WRONG, WHY IT MATTERS, AND WHAT TASKS WERE
DERIVED**.

### 2.3 Modernization workspace

Directory:

`docs/backend-modernization/`

This directory is the writable execution record.

It explains:

-   what task is currently being executed;
-   how the corrective change was designed;
-   what source changed;
-   what tests were added or run;
-   whether acceptance criteria passed;
-   what implementation facts were discovered;
-   what task became eligible next.

The modernization workspace must never masquerade as a replacement
audit.

------------------------------------------------------------------------

## 3. Core execution principle

> One canonical backlog task is one controlled engineering unit.

Default rule:

-   one active canonical task;
-   one bounded source-impact analysis;
-   one approved implementation plan;
-   one surgical implementation;
-   one task-specific validation cycle;
-   one closure record;
-   then selection of the next eligible task.

Do not ask an AI coding agent to:

-   "fix the backend";
-   "implement the audit";
-   "make the project production ready";
-   "apply all security fixes";
-   "complete P0 and P1";
-   "refactor everything while fixing this task".

Broad instructions destroy task isolation and traceability.

------------------------------------------------------------------------

## 4. Task-selection algorithm

A task is **eligible** only when every canonical HARD prerequisite is
COMPLETE.

SOFT dependencies and SEQUENCING_PREFERENCE relationships inform
planning but do not mechanically block task eligibility.

Selection process:

1.  Read current implementation state.
2.  Build the set of incomplete tasks.
3.  Remove tasks with incomplete HARD prerequisites.
4.  Compare remaining eligible tasks using the canonical implementation
    ordering and priority rationale.
5.  Select exactly one task.
6.  Record why it is eligible and why it is selected now.
7.  Create or activate only that task's implementation workspace.

Conceptually:

``` text
ELIGIBLE_TASKS =
    INCOMPLETE_TASKS
    WHERE ALL HARD_PREREQUISITES ARE COMPLETE

NEXT_TASK =
    HIGHEST CANONICAL IMPLEMENTATION-ORDER TASK
    AMONG ELIGIBLE_TASKS
```

Priority value alone does not override HARD dependency ordering.

If source reconnaissance reveals a previously unknown technical blocker,
do not silently reorder the canonical audit. Record the implementation
discovery in the modernization workspace and evaluate it explicitly
before proceeding.

------------------------------------------------------------------------

## 5. Mandatory per-task lifecycle

Every task must pass through the following phases in order.

### Phase 0 --- Task activation

Before source analysis:

-   confirm the exact canonical `TASK_ID`;
-   confirm task title and priority class;
-   confirm canonical implementation position;
-   confirm HARD prerequisites;
-   verify all HARD prerequisites are COMPLETE;
-   copy/reference the canonical task definition into the task
    workspace;
-   set the task state to `IN_PROGRESS`;
-   set current phase to `RECONNAISSANCE`.

No application source is modified in Phase 0.

### Phase 1 --- Reconnaissance

Goal: understand the actual implementation boundary before editing.

The coding agent must:

-   read the canonical task definition;
-   read linked canonical findings and parameter references needed for
    the task;
-   inspect relevant application source;
-   identify affected services;
-   identify affected routes;
-   identify handlers and middleware;
-   identify service-layer functions;
-   identify repositories and SQL queries;
-   identify database/schema implications;
-   identify configuration implications;
-   identify existing utilities that may be reused;
-   identify existing tests;
-   identify frontend/API compatibility risks when relevant;
-   identify security and insurance-domain regression risks.

The agent must produce a repository-grounded source-impact map.

**No application source modification is allowed during reconnaissance.**

### Phase 2 --- Change design

Goal: define the smallest coherent corrective patch.

The plan must identify each proposed file operation as:

-   `CREATE`
-   `MODIFY`
-   `DELETE` only when explicitly justified

For every affected file, document:

-   `WHY`
-   `CURRENT_BEHAVIOR`
-   `REQUIRED_BEHAVIOR`
-   `PROPOSED_CHANGE`
-   `CHANGE_BOUNDARY`
-   `REGRESSION_RISK`
-   `VALIDATION_METHOD`

The plan must also document:

-   route behavior before and after;
-   security boundary before and after;
-   expected error behavior;
-   compatibility considerations;
-   tests to add or update;
-   commands to validate the patch;
-   acceptance-criteria mapping.

No source modification is allowed until the plan is reviewed and
implementation is explicitly authorized.

### Phase 3 --- Surgical implementation

The coding agent may implement only the approved task plan.

Mandatory restrictions:

-   no unrelated refactoring;
-   no broad formatting pass;
-   no unrelated naming cleanup;
-   no dependency upgrades unless required by the approved task;
-   no framework migration;
-   no architecture redesign;
-   no database cleanup outside task scope;
-   no frontend redesign;
-   no opportunistic audit fixes;
-   no editing `docs/backend-audit-codex/`;
-   no implementation of the next backlog task;
-   no silently expanding task scope.

If a new issue is discovered:

1.  stop expanding the patch;
2.  record the issue;
3.  classify it as:
    -   task blocker,
    -   required sub-change within current task,
    -   follow-up candidate,
    -   unrelated defect;
4.  continue only if the change is necessary to satisfy the current
    task's acceptance criteria.

### Phase 4 --- Build and static validation

Run the relevant project validation available in the repository.

Depending on affected services, this may include:

-   Go compilation;
-   `go test`;
-   `go vet` if configured/appropriate;
-   TypeScript compilation if API integration is affected;
-   frontend build if contracts are affected;
-   configuration syntax checks;
-   migration/schema checks;
-   repository-specific scripts.

Exact commands and results must be recorded.

A successful build is necessary but not sufficient for task completion.

### Phase 5 --- Targeted adversarial validation

Validation must target the task's actual failure mode.

For security tasks, consider where relevant:

-   valid request;
-   missing credential;
-   malformed credential;
-   expired credential;
-   invalid signature;
-   unsupported algorithm;
-   wrong role;
-   wrong resource owner;
-   tampered claims;
-   replay;
-   bypass route;
-   direct service access;
-   proxy access;
-   malformed input;
-   concurrency;
-   repeated request behavior.

For data-integrity tasks, consider where relevant:

-   partial failure;
-   transaction rollback;
-   duplicate request;
-   concurrent mutation;
-   invalid state transition;
-   foreign-key behavior;
-   stale data;
-   retry behavior.

For reliability tasks, consider where relevant:

-   service startup failure;
-   dependency failure;
-   shutdown;
-   timeout;
-   retry;
-   resource exhaustion;
-   logging and observability.

Only tests relevant to the current task are mandatory. Do not inflate
task scope by attempting to solve every adjacent weakness.

### Phase 6 --- Regression validation

Confirm that previously valid behavior required by the current project
still works.

At minimum:

-   affected services build;
-   affected existing tests run;
-   targeted happy paths still succeed;
-   known API contracts are not unintentionally changed;
-   unrelated routes are not unintentionally blocked or exposed.

Any known regression must block closure unless explicitly accepted by
the user as a deliberate behavior change.

### Phase 7 --- Acceptance review

Every canonical completion criterion must be evaluated individually.

Use:

``` text
ACCEPTANCE_CRITERION_1: PASS / FAIL / NOT_VERIFIED
EVIDENCE:
...

ACCEPTANCE_CRITERION_2: PASS / FAIL / NOT_VERIFIED
EVIDENCE:
...
```

A task is not COMPLETE if a required criterion is `FAIL` or
`NOT_VERIFIED`.

"Code added", "build passes", or "agent says done" are not completion
criteria.

### Phase 8 --- Closure

After all acceptance criteria pass:

-   complete the task validation artifact;
-   complete the implementation record;
-   update `IMPLEMENTATION_STATE.md`;
-   update `CHANGELOG.md`;
-   update `IMPLEMENTATION_ROADMAP.md` only for execution-state facts;
-   record discovered implementation constraints;
-   identify the next eligible task;
-   review Git diff and status;
-   create a task-scoped commit only after the patch is accepted.

Then and only then may the next task enter reconnaissance.

------------------------------------------------------------------------

## 6. Modernization workspace structure

Canonical execution workspace:

``` text
docs/backend-modernization/
│
├── MODERNIZATION_PROCESS_PLAYBOOK.md
├── IMPLEMENTATION_ROADMAP.md
├── IMPLEMENTATION_STATE.md
├── CHANGELOG.md
├── IMPLEMENTATION_RULES.md
│
├── plans/
│   └── BACKEND-CODEX-P0-001-plan.md
│
├── tasks/
│   └── BACKEND-CODEX-P0-001/
│       ├── TASK.md
│       └── IMPLEMENTATION_RECORD.md
│
└── validation/
    └── BACKEND-CODEX-P0-001-validation.md
```

Do not pre-create all 30 task workspaces merely for appearance.

Create or activate the next task workspace when that task becomes the
selected implementation unit.

------------------------------------------------------------------------

## 7. Document responsibilities

### `MODERNIZATION_PROCESS_PLAYBOOK.md`

This file.

Defines the stable modernization process.

It should change only when the execution methodology itself is
intentionally revised.

### `IMPLEMENTATION_ROADMAP.md`

Tracks the high-level execution program.

It may contain:

-   canonical 30-task reference;
-   completed tasks;
-   active task;
-   next eligible tasks;
-   blocked tasks;
-   implementation-order notes;
-   major implementation discoveries that affect future planning.

It must not invent replacement audit scores.

### `IMPLEMENTATION_STATE.md`

Machine- and human-readable current state.

Recommended structure:

``` text
CURRENT_TASK:
CURRENT_PHASE:
STATUS:

COMPLETED_TASKS:
IN_PROGRESS_TASKS:
BLOCKED_TASKS:

LAST_COMPLETED_TASK:
NEXT_ELIGIBLE_TASKS:

LAST_VALIDATION_RESULT:
LAST_ACCEPTED_COMMIT:

OPEN_IMPLEMENTATION_DISCOVERIES:
```

This is the first file a new implementation session should inspect after
this playbook.

### `CHANGELOG.md`

Records accepted implementation changes only.

Do not record every AI prompt, failed command, or exploratory thought.

Each accepted task entry should include:

-   task ID;
-   completion status;
-   concise behavior change;
-   files changed;
-   tests added/updated;
-   validation status;
-   commit identifier when available.

### `IMPLEMENTATION_RULES.md`

Contains concise agent-operating restrictions derived from this
playbook.

It may be used as a short operational contract in coding-agent sessions.

It must not contradict this playbook.

### `tasks/<TASK_ID>/TASK.md`

Contains or references the frozen canonical task definition.

It should identify:

-   task ID;
-   task title;
-   priority class;
-   canonical implementation position;
-   HARD prerequisites;
-   linked findings;
-   linked parameters;
-   current-state problem;
-   target-state capability;
-   completion criteria.

The frozen task identity must not be silently changed.

### `plans/<TASK_ID>-plan.md`

Reconnaissance and approved file-level change design.

This file is created before implementation.

### `validation/<TASK_ID>-validation.md`

Contains commands, test evidence, adversarial checks, regression checks,
and criterion-by-criterion acceptance results.

### `tasks/<TASK_ID>/IMPLEMENTATION_RECORD.md`

Final closure record.

Recommended fields:

``` text
TASK_ID:
STATUS:
STARTED_AT:
COMPLETED_AT:

CANONICAL_TASK:
IMPLEMENTATION_SUMMARY:

FILES_CREATED:
FILES_MODIFIED:
FILES_DELETED:

TESTS_ADDED:
TESTS_MODIFIED:

VALIDATION_SUMMARY:
ACCEPTANCE_CRITERIA_PASSED:

KNOWN_LIMITATIONS:
DEFERRED_ISSUES:
NEW_IMPLEMENTATION_DISCOVERIES:

DEPENDENCY_IMPACT:
NEXT_TASK_ELIGIBILITY_IMPACT:

COMMIT:
```

------------------------------------------------------------------------

## 8. Git discipline

Modernization changes should be isolated from unrelated pre-existing
repository changes.

Before task implementation:

1.  run `git status --short`;
2.  identify pre-existing changes;
3.  do not reset, clean, stash, delete, or commit them blindly;
4.  establish the task's baseline working-tree state;
5.  record unrelated pre-existing changes when necessary.

Before task closure:

1.  run `git diff --stat`;
2.  inspect `git diff`;
3.  run `git status --short`;
4.  confirm only approved task-scope source changes and modernization
    records are being attributed to the task;
5.  ensure frozen audit artifacts were not modified;
6.  ensure unrelated pre-existing changes were not accidentally
    included.

Preferred commit principle:

> One accepted canonical modernization task should map to one
> task-scoped commit when repository state permits safe isolation.

Do not claim a clean task commit if unrelated pre-existing modifications
are mixed into the same commit.

------------------------------------------------------------------------

## 9. AI coding-agent operating protocol

The coding agent is an implementation assistant, not the owner of
project scope.

For each task, use separate control points.

### Prompt A --- Reconnaissance only

Agent reads audit/task/source and writes the plan.

No source edits.

### Human/ChatGPT review gate

Review:

-   source-impact map;
-   proposed files;
-   task boundary;
-   security/domain assumptions;
-   test plan;
-   risk of accidental adjacent-task implementation.

### Prompt B --- Surgical implementation

Authorize implementation of the approved plan only.

Agent modifies source and task-specific records as instructed.

### Prompt C --- Adversarial validation

Agent tests the patch against completion criteria and failure modes.

The validation phase must be willing to return FAIL.

### Human/ChatGPT acceptance gate

Review evidence and Git diff.

If defects exist, issue a narrowly scoped surgical correction prompt.

### Prompt D --- Closure

Only after acceptance:

-   finalize implementation record;
-   update implementation state;
-   update changelog;
-   identify next eligible tasks.

Do not combine reconnaissance, implementation, validation, and closure
into one unconstrained prompt by default.

------------------------------------------------------------------------

## 10. Divergence checks

Before every new task, ask:

1.  Is the frozen audit still unmodified?
2.  Are we implementing exactly one canonical task?
3.  Are all HARD prerequisites complete?
4.  Did we select the task using canonical implementation ordering among
    eligible tasks?
5.  Is reconnaissance complete before source editing?
6.  Is there a file-level approved plan?
7.  Does every proposed source change map to the current task?
8.  Are we avoiding adjacent backlog tasks?
9.  Are acceptance criteria explicit?
10. Are targeted failure-mode tests defined?
11. Are regressions checked?
12. Is Git scope understood?
13. Are implementation discoveries recorded outside the frozen audit?
14. Is task closure based on evidence rather than agent assertion?
15. Has the next task remained unopened until the current task is
    closed?

If any answer is NO, stop and reconcile the process before continuing.

------------------------------------------------------------------------

## 11. Handling newly discovered facts

Implementation will reveal facts the audit could not fully predict.

Use this rule:

### Source fact changes implementation mechanics

Example:

-   JWT utility exists in a different package than expected;
-   route grouping differs;
-   a shared helper already implements part of the capability.

Action:

-   update the current task plan;
-   preserve task identity;
-   implement using actual source truth.

### Source fact reveals a blocker

Example:

-   current task cannot be verified because required test infrastructure
    is absent;
-   schema cannot support the required invariant without a prerequisite
    change.

Action:

-   document exact blocker;
-   do not fabricate completion;
-   determine whether the blocker is a required sub-change or creates a
    dependency impact;
-   obtain review before scope expansion.

### Source fact reveals an unrelated defect

Action:

-   record it under `DEFERRED_ISSUES` or implementation discoveries;
-   do not fix it opportunistically;
-   continue the current task if safe.

### Source fact contradicts a frozen audit claim

Action:

-   do not silently edit the audit;
-   record the contradiction with source references;
-   pause the affected decision;
-   obtain explicit review.

The modernization process may learn. It may not rewrite history
invisibly.

------------------------------------------------------------------------

## 12. Definition of COMPLETE

A modernization task is COMPLETE only when all of the following are
true:

-   exact canonical task identified;
-   HARD prerequisites satisfied;
-   reconnaissance completed;
-   approved implementation plan exists;
-   source changes remain within approved scope;
-   affected code builds;
-   targeted tests/checks executed;
-   adversarial failure-mode validation executed where relevant;
-   regression validation executed;
-   every completion criterion is PASS;
-   no required criterion is NOT_VERIFIED;
-   task validation artifact completed;
-   implementation record completed;
-   implementation state updated;
-   changelog updated;
-   Git diff/status reviewed;
-   frozen audit remains unmodified;
-   next task eligibility is evaluated.

If any required item is missing, status remains `IN_PROGRESS`,
`BLOCKED`, or `VALIDATION_FAILED`.

------------------------------------------------------------------------

## 13. Current program state

At the time this playbook was created:

``` text
AUDIT_PHASE: FROZEN
MODERNIZATION_PHASE: STARTING
CURRENT_TASK: BACKEND-CODEX-P0-001
CURRENT_PHASE: REPOSITORY_SETUP
TASK_STATUS: NOT_YET_IMPLEMENTED

COMPLETED_MODERNIZATION_TASKS: 0
ACTIVE_IMPLEMENTATION_PATCHES: 0

FIRST_TARGET:
BACKEND-CODEX-P0-001
Enforce JWT authentication middleware on protected services

NEXT_REQUIRED_ACTION:
Safely reconcile the existing dirty Git working tree before branch/commit isolation,
then execute P0-001 reconnaissance without modifying application source.
```

The repository currently has pre-existing tracked
modifications/deletions and untracked files that predate modernization.
These must not be blindly reset, cleaned, stashed, or attributed to
P0-001.

------------------------------------------------------------------------

## 14. Non-negotiable rules

1.  Freeze `docs/backend-audit-codex/`.
2.  One canonical task at a time.
3.  HARD prerequisites control eligibility.
4.  Reconnaissance before implementation.
5.  Plan before source edits.
6.  Source truth controls implementation mechanics.
7.  No opportunistic adjacent-task fixes.
8.  Build success is not task acceptance.
9.  Validate the actual failure mode.
10. Every completion criterion requires evidence.
11. Preserve API/domain behavior unless the task intentionally changes
    it.
12. Record implementation discoveries.
13. Review Git scope before closure.
14. Do not claim COMPLETE with `NOT_VERIFIED` acceptance criteria.
15. Close the current task before activating the next task.

------------------------------------------------------------------------

## 15. Session handoff instruction

When this file is attached to a new ChatGPT or coding-planning
conversation, use the following instruction:

> Read the attached AgriSompu Backend Modernization Execution Playbook
> as the controlling process document. We are executing the frozen
> canonical backend audit one task at a time. Do not restart the audit
> and do not propose a broad backend rewrite. First identify the current
> modernization state and active canonical task, then continue from the
> exact lifecycle phase recorded in the modernization workspace.
> Challenge any requested action that violates the playbook's task
> isolation, HARD dependency, reconnaissance, validation, closure, or
> frozen-audit rules.

------------------------------------------------------------------------

**END OF AGRISOMPU BACKEND MODERNIZATION EXECUTION PLAYBOOK**
