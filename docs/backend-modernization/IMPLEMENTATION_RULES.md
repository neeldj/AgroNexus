# AgriSompu Backend Modernization — Implementation Rules

**Derived from:** MODERNIZATION_PROCESS_PLAYBOOK.md

## Frozen audit integrity

- `docs/backend-audit-codex/` is READ ONLY. Never modify.
- `docs/backend-audit/` is READ ONLY. Never modify.
- Audit evidence, findings, scores, task definitions, and dependencies remain frozen.
- Source facts that contradict the audit must be recorded as implementation discoveries, not silently edited in audit artifacts.

## Task isolation

- Exactly one canonical modernization task may be active at any time.
- HARD prerequisites control task eligibility. A task with incomplete HARD prerequisites must not be selected.
- No unrelated refactoring. No opportunistic adjacent-task fixes.
- No dependency upgrades unless required by the active task's acceptance criteria.
- No broad formatting passes. No naming cleanup outside task scope.
- No framework migration, architecture redesign, or database cleanup outside task scope.
- Newly discovered unrelated defects must be recorded under DEFERRED_ISSUES, not fixed.

## Phased execution

- Reconnaissance must complete before implementation.
- An approved file-level plan is required before any source edit.
- Source truth controls implementation mechanics (not assumptions from the audit alone).

## Completion rigor

- Build success alone does not close a task.
- Every canonical completion criterion requires explicit PASS evidence.
- Any criterion with NOT_VERIFIED status prevents COMPLETE status.
- Git diff and Git status must be reviewed before closure.
- Untracked pre-existing files must not be attributed to the active task.
- Only task-scoped accepted changes may be recorded in CHANGELOG.md.

## Violation handling

If any divergence check returns NO, stop and reconcile before continuing.
