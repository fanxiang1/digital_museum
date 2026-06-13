<!--
Sync Impact Report
- Version change: 1.1.0 -> 1.2.0
- Modified principles:
  - Added VII. Chinese-First User Experience
- Added sections:
  - None
- Removed sections:
  - None
- Templates requiring updates:
  - ✅ updated `.specify/templates/plan-template.md`
  - ✅ updated `.specify/templates/spec-template.md`
  - ✅ updated `.specify/templates/tasks-template.md`
  - ✅ no command templates found under `.specify/templates/commands/`
- Deferred TODOs:
  - None
-->
# Digital Museum Constitution

## Core Principles

### I. Architecture Split
All feature work MUST preserve the web split architecture: backend and frontend are
independent deployable parts with clear API contracts. Backend business logic MUST
stay in backend modules, and frontend presentation/state logic MUST stay in frontend
modules. Rationale: this separation keeps ownership clear and prevents cross-layer
coupling that slows delivery.

### II. Backend Standard (Go 1.23)
All backend services, jobs, and shared backend libraries MUST use Go 1.23.
New backend code MUST compile and test under Go 1.23, and dependency choices MUST
remain compatible with that version baseline. Rationale: one backend runtime version
reduces build drift and production inconsistencies.

### III. Frontend Standard (React 18+ + TypeScript)
All frontend UI work MUST use React 18 or newer and TypeScript. New UI components,
state modules, and frontend utilities MUST be typed and follow React functional
component patterns by default. Rationale: typed React code improves maintainability,
refactor safety, and team-wide consistency.

### IV. Test and Quality Gates
Every delivered change MUST include automated validation proportional to risk.
Backend changes MUST include Go tests for affected logic; frontend changes MUST include
TypeScript checks and applicable UI/unit tests. Pull requests MUST pass linting,
type checking, and test gates before merge. Rationale: predictable quality gates keep
defect rates low while allowing fast iteration.

### V. Simplicity and Traceability
Implementations MUST prefer the simplest design that satisfies explicit requirements,
and each non-trivial decision MUST be traceable to a requirement, issue, or spec.
Unnecessary abstraction and speculative patterns are prohibited unless justified in
writing. Rationale: simplicity lowers maintenance cost and traceability improves
review and onboarding speed.

### VI. Branch-Based Delivery Discipline
Direct commits to `main` or `master` are prohibited. Every new requirement, feature,
or fix MUST start by creating a new branch dedicated to that change scope before any
code or documentation edits are committed. Integration into protected branches MUST
occur through reviewed pull requests that pass required checks. Rationale: branch
isolation reduces integration risk, preserves reviewability, and prevents accidental
production-impacting changes.

### VII. Chinese-First User Experience
All user-facing website content MUST default to Simplified Chinese, including
navigation labels, headings, buttons, forms, validation messages, and key content
copy. Introducing non-Chinese user-facing text requires explicit product justification
in the corresponding spec or issue, plus a fallback Chinese copy path before release.
Rationale: a Chinese-first UX keeps language consistency and aligns the site with its
target audience expectations.

## Technology Baseline

- Backend runtime MUST be Go 1.23.
- Frontend stack MUST be React 18+ with TypeScript.
- User-facing website language MUST default to Simplified Chinese.
- Any proposal to add a second backend or frontend framework requires a constitution
  amendment and migration plan before implementation.

## Delivery Workflow

- Work MUST be performed on a freshly created branch per requirement/change request.
- Direct local commits and direct remote pushes to `main`/`master` are disallowed.
- Planning artifacts MUST state backend/frontend impact and identify affected contracts.
- Planning artifacts MUST state how user-facing copy is delivered in Simplified Chinese.
- Tasks MUST be grouped so backend and frontend work can be independently validated.
- Reviews MUST verify compliance with this constitution, not only feature correctness.

## Governance

This constitution overrides conflicting local conventions for this repository.
Amendments require: (1) explicit change rationale, (2) impact review of templates and
guidance files, and (3) semantic version update under this policy:
- MAJOR: breaking governance or principle removals/redefinitions.
- MINOR: new principle/section or materially expanded requirements.
- PATCH: clarifications, wording, or non-semantic refinements.

Compliance review is mandatory for each plan and pull request. Reviewers MUST verify
that work originated from a dedicated feature branch and that protected branches were
not directly committed. Non-compliant work MUST be corrected before merge or
documented with approved exception notes.

**Version**: 1.2.0 | **Ratified**: 2026-06-13 | **Last Amended**: 2026-06-13
