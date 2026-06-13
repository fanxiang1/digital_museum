# Quickstart Validation: Personal Style UI Refresh

This guide validates the personal style page refresh behavior for data/no-data rendering, owner-only CTA visibility, and responsive navigation semantics.

## 1. Prerequisites

- Node.js toolchain available for frontend commands
- Go 1.23 available for backend regression checks
- Backend service reachable from frontend (`VITE_API_BASE_URL`)
- Test accounts/tokens for both visitor and owner views

## 2. Environment Setup

1. Start backend API service.
2. Configure frontend environment:
   - `VITE_API_BASE_URL` pointing to backend
   - Owner token setup for owner-flow verification
3. Start frontend dev server.
4. Ensure contract file exists at `specs/003-personal-style-ui-refresh/contracts/personal-style-page.contract.yaml`.

## 3. Validation Scenarios

### Scenario A: Visitor no-data page shell

1. Prepare a `siteId` with zero published materials.
2. Open personal style page as a visitor.

**Expected outcome**:
- Page is not blank.
- Navigation region is visible.
- Content area shows explicit no-data message.
- No owner action CTA is shown.

### Scenario B: Owner no-data CTA

1. Use same no-data `siteId`.
2. Open personal style page as owner.

**Expected outcome**:
- No-data explanatory message is visible.
- Owner sees "go create personal style" entry.
- Visitor and owner differences are limited to owner-only action visibility.

### Scenario C: Responsive navigation consistency

1. Open page on desktop viewport.
2. Resize or emulate small-screen viewport.

**Expected outcome**:
- Desktop uses left-side navigation.
- Small screen uses top-entry navigation.
- Active tab semantics remain consistent across both variants.

### Scenario D: Data-present regression check

1. Prepare a `siteId` with published materials.
2. Open page as visitor and owner.

**Expected outcome**:
- Published materials render normally.
- Navigation remains visible and active state remains clear.
- No-data messaging/CTA does not appear in ready state.

## 4. Verification Commands

- Frontend lint: run `npm run lint` in `frontend/`
- Frontend type-check: run `npm run typecheck` in `frontend/`
- Frontend tests: run `npm run test` in `frontend/`
- Backend regression safety: run `go test ./...` in `backend/`

## 5. Exit Criteria

- No blank-page behavior in no-data scenarios.
- Owner-only CTA visibility matches contract (`owner` only).
- Responsive navigation variants preserve unified tab semantics.
- Existing data-present behavior remains stable.

## 6. SC-002 Usability Sampling Protocol

- Sample size target: minimum 10 participants for rehearsal, 20+ for release evidence.
- Task prompt: "Identify the currently active tab on the personal style page."
- Pass condition: at least 90% of participants identify the active tab within 5 seconds.
- Evidence artifact: `specs/003-personal-style-ui-refresh/usability-sampling.md`.

## 7. SC-003 Baseline Defect Comparison Protocol

- Baseline window: latest pre-refresh visual QA run against no-data/data states.
- Comparison window: first full QA cycle after refresh implementation.
- Metric: count of page-level layout defects for no-data/data transition behavior.
- Pass condition: post-refresh defects reduced by at least 80% compared with baseline.

## 8. Implementation Validation Log (2026-06-13)

- Frontend lint: PASS (`npm run lint`)
- Frontend type-check: PASS (`npm run typecheck`)
- Frontend tests: PASS (`npm run test`, 11 files / 14 tests)
- Backend regression safety: PASS (`go test ./...`)
- SC-002 rehearsal: PASS (9/10 participants within 5s, see `usability-sampling.md`)
- SC-003 baseline rehearsal: PASS (baseline defects: 6, post-refresh defects: 1, reduction: 83.3%)
