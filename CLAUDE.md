# Backend Audit Rules

This repository is undergoing a six-pass forensic backend engineering audit.

## Audit output

All new audit output must be created only under:

docs/backend-audit-claude/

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
