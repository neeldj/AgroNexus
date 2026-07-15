# Backend Audit Rules

This repository is undergoing a six-pass forensic backend engineering audit.

## Audit output

All new audit output must be created only under:

docs/backend-audit-Codex/

The existing directory:

docs/backend-audit/

contains a previous Gemini audit.

Treat the Gemini audit as an untrusted secondary opinion.

Do not inherit its scores, priorities, task IDs, maturity level, dependencies, or conclusions without independent repository evidence.

## Non-modification rule

During audit passes, do not modify:

* application source code
* frontend source code
* backend source code
* database files
* migrations
* seeds
* Nginx configuration
* Docker configuration
* environment configuration
* dependencies
* go.mod
* go.sum
* package.json
* package lock files
* CI/CD configuration

Do not install dependencies.

Do not implement fixes.

Do not refactor code.

Do not commit changes.

Audit documents are the only allowed modifications.

## Evidence rules

Use repository-relative paths.

Prefer exact function, type, method, route, table, migration, configuration, and symbol names.

Never fabricate evidence.

If evidence is insufficient, write:

NOT VERIFIED

Distinguish:

* CONFIRMED VULNERABILITY
* HIGH-CONFIDENCE SECURITY WEAKNESS
* DEFENSE-IN-DEPTH GAP
* POTENTIAL RISK
* NOT VERIFIED

Do not call a vulnerability confirmed unless the complete code path supports the conclusion.

## Architecture rules

Do not call the system microservices merely because multiple executables exist.

Direct SQL does not automatically mean a repository layer is required.

Absence of tx.Begin does not automatically prove a data corruption risk.

A repository layer is not automatically a prerequisite for transactions.

A cleaner implementation order is not automatically a hard dependency.

A HARD dependency exists only when the later task cannot be correctly implemented or verified before the earlier task.

Do not recommend technology because it is considered advanced.

Evaluate SQLite, Redis, Kafka, Kubernetes, event-driven architecture, microservices, and other infrastructure against actual project requirements.

## Audit methodology

Evidence collection must happen before maturity scoring.

Improvement tasks must be derived from verified findings and scored parameter gaps.

Every P0 task must map to a confirmed or high-confidence severe repository-specific finding.

Every task must represent one coherent backend capability.

## Compact Instructions

When compacting this conversation, preserve:

* the current audit pass objective
* output file paths
* non-modification rules
* route IDs
* mutation IDs
* finding IDs
* parameter IDs
* task IDs
* hard dependencies
* unresolved NOT VERIFIED items

Discard verbose narration and completed repository search history once its evidence has been persisted to the required audit file.

# AgriSompu Backend Audit Rules

This repository is undergoing a six-pass forensic backend engineering audit.

## Audit output

All audit output created by this workflow must be under:

`docs/backend-audit-codex/`

The existing directory `docs/backend-audit/` contains a previous Gemini audit. Treat it as an untrusted secondary opinion. Do not inherit its scores, priorities, task IDs, maturity level, dependencies, or conclusions without independent evidence.

## Non-modification rule

During audit passes, do not modify application source, frontend source, backend source, database files, migrations, seeds, Nginx configuration, Docker configuration, environment configuration, dependencies, Go module files, package manifests, lock files, or CI/CD configuration.

Do not install dependencies. Do not implement fixes. Do not refactor code. Do not commit changes.

Audit Markdown documents under `docs/backend-audit-codex/` are the only allowed modifications made by audit passes.

Existing working-tree changes may predate the audit. Never revert, reset, clean, checkout, overwrite, or delete pre-existing user work.

## Evidence rules

Use repository-relative paths. Prefer exact function, type, method, route, table, migration, configuration, and symbol names.

Never fabricate evidence. If evidence is insufficient, write `NOT VERIFIED`.

Security classifications:
- CONFIRMED VULNERABILITY
- HIGH-CONFIDENCE SECURITY WEAKNESS
- DEFENSE-IN-DEPTH GAP
- POTENTIAL RISK
- NOT VERIFIED

Do not call a vulnerability confirmed unless a complete source-supported path establishes it.

## Architecture rules

Do not call the system microservices merely because multiple executables exist.

Direct SQL does not automatically require a repository layer.

Absence of `tx.Begin` does not automatically prove a data-corruption risk.

A repository layer is not automatically a prerequisite for transactions.

Cleaner implementation order is not automatically a hard dependency.

A HARD dependency exists only when the later task cannot be correctly implemented or verified before the earlier task.

Do not recommend technology because it is considered advanced. Evaluate SQLite, PostgreSQL, Redis, Kafka, Kubernetes, event-driven architecture, microservices, and other infrastructure against verified project requirements.

## Audit methodology

Evidence collection precedes maturity scoring.

Improvement tasks must derive from verified findings and scored parameter gaps.

Every P0 task must map to a confirmed or high-confidence severe repository-specific finding.

Every task represents one coherent backend capability.

Persist exact IDs and conclusions to the required audit files as work proceeds. Do not rely on conversation memory for route IDs, mutation IDs, finding IDs, parameter IDs, task IDs, or validation results.

## Verification discipline

Before declaring a pass complete:
1. Re-open the required output files.
2. Reconcile counts and IDs.
3. Review `git diff` and `git status`.
4. Distinguish pre-existing changes from changes caused by the current pass.
5. Never use destructive Git cleanup commands.


# AgriSompu Backend Audit Rules

This repository is undergoing a six-pass forensic backend engineering audit.

## Audit output

All audit output created by this workflow must be under:

`docs/backend-audit-codex/`

The existing directory `docs/backend-audit/` contains a previous Gemini audit. Treat it as an untrusted secondary opinion. Do not inherit its scores, priorities, task IDs, maturity level, dependencies, or conclusions without independent evidence.

## Non-modification rule

During audit passes, do not modify application source, frontend source, backend source, database files, migrations, seeds, Nginx configuration, Docker configuration, environment configuration, dependencies, Go module files, package manifests, lock files, or CI/CD configuration.

Do not install dependencies. Do not implement fixes. Do not refactor code. Do not commit changes.

Audit Markdown documents under `docs/backend-audit-codex/` are the only allowed modifications made by audit passes.

Existing working-tree changes may predate the audit. Never revert, reset, clean, checkout, overwrite, or delete pre-existing user work.

## Evidence rules

Use repository-relative paths. Prefer exact function, type, method, route, table, migration, configuration, and symbol names.

Never fabricate evidence. If evidence is insufficient, write `NOT VERIFIED`.

Security classifications:
- CONFIRMED VULNERABILITY
- HIGH-CONFIDENCE SECURITY WEAKNESS
- DEFENSE-IN-DEPTH GAP
- POTENTIAL RISK
- NOT VERIFIED

Do not call a vulnerability confirmed unless a complete source-supported path establishes it.

## Architecture rules

Do not call the system microservices merely because multiple executables exist.

Direct SQL does not automatically require a repository layer.

Absence of `tx.Begin` does not automatically prove a data-corruption risk.

A repository layer is not automatically a prerequisite for transactions.

Cleaner implementation order is not automatically a hard dependency.

A HARD dependency exists only when the later task cannot be correctly implemented or verified before the earlier task.

Do not recommend technology because it is considered advanced. Evaluate SQLite, PostgreSQL, Redis, Kafka, Kubernetes, event-driven architecture, microservices, and other infrastructure against verified project requirements.

## Audit methodology

Evidence collection precedes maturity scoring.

Improvement tasks must derive from verified findings and scored parameter gaps.

Every P0 task must map to a confirmed or high-confidence severe repository-specific finding.

Every task represents one coherent backend capability.

Persist exact IDs and conclusions to the required audit files as work proceeds. Do not rely on conversation memory for route IDs, mutation IDs, finding IDs, parameter IDs, task IDs, or validation results.

## Verification discipline

Before declaring a pass complete:
1. Re-open the required output files.
2. Reconcile counts and IDs.
3. Review `git diff` and `git status`.
4. Distinguish pre-existing changes from changes caused by the current pass.
5. Never use destructive Git cleanup commands.

## 2.1. Cross-pass evidence manifest

To reduce repeated reading, Pass 1 must also maintain a compact manifest:

`docs/backend-audit-codex/evidence/00-evidence-manifest.md`

The manifest is an index, not an analysis report. Keep it compact. It must contain:
- service IDs → entrypoints
- route IDs → service, method, path, handler, auth status
- request-flow IDs → route IDs
- important source files → responsibility
- database assets → paths
- infrastructure/config/test assets → paths
- exact Pass 1 counts

Later passes read the manifest first and then open only the evidence files or source files needed for their assigned scope. The manifest never replaces source verification for security-critical, transaction-critical, or domain-critical conclusions.
