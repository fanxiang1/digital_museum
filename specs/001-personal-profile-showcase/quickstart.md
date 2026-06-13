# Quickstart Validation: Personal Profile Showcase Site

This guide validates the feature end-to-end for owner workflows and visitor browsing.

## 1. Prerequisites

- Backend runtime available (Go 1.23 environment)
- Frontend runtime available (Node.js toolchain for React/TypeScript app)
- Configured relational DB and object storage for local/dev usage
- Environment variables for owner authentication and API base URLs

## 2. Setup

1. Configure environment values for backend and frontend.
2. Start backend service.
3. Start frontend app.
4. Verify API contract file exists at `specs/001-personal-profile-showcase/contracts/personal-showcase.openapi.yaml`.

## 3. Validation Scenarios

### Scenario A: Owner creates draft materials and publishes

1. Sign in as site owner.
2. Open "Personal Style" management view.
3. Upload one photo (`<= 20MB`) and one video (`< 5 minutes`), create one text entry.
4. Confirm all three materials are in `draft` state and not publicly visible.
5. Publish all three items.
6. Open public view and verify only published items are shown in expected order.

**Expected outcome**:
- Draft items are hidden from public page.
- Published items are visible and correctly rendered by type.

### Scenario B: Permissions enforcement

1. Open site as unauthenticated or non-owner visitor.
2. Navigate to "Personal Style" tab.
3. Attempt to access create/edit/publish/delete actions directly (UI and API route checks).

**Expected outcome**:
- Visitor can browse published materials.
- Management actions are not available; direct access is denied.

### Scenario C: Upload constraints and error handling

1. Upload a photo larger than 20MB.
2. Upload a video equal to or longer than 5 minutes.
3. Upload unsupported file format.

**Expected outcome**:
- Each invalid upload is rejected.
- User receives clear reason for rejection.
- Existing published content remains unaffected.

### Scenario D: Reorder and unpublish lifecycle

1. As owner, reorder at least two published items.
2. Save and verify public order updates.
3. Unpublish one item and verify it disappears from public page.

**Expected outcome**:
- Order changes persist in public listing.
- Unpublished item returns to draft and is hidden publicly.

## 4. Verification Commands

- Backend tests: run backend unit/integration test command suite.
- Frontend checks: run lint, type-check, and component/unit test suites.
- End-to-end checks: run owner + visitor flow tests corresponding to scenarios above.

## 5. Exit Criteria

- All validation scenarios pass.
- Contract and implementation behavior remain aligned.
- No critical defects in draft/publish lifecycle, permissions, or upload validation.

## 6. Implementation Validation Log (2026-06-13)

### Automated Suite Results

- Backend contract/integration suites: PASS (`go test ./...` under `backend/`)
- Frontend quality scripts: PASS (`npm run lint`, `npm run typecheck`, `npm run test` under `frontend/`)
- OpenAPI contract alignment (`contracts/personal-showcase.openapi.yaml` vs handlers): PASS

### End-to-End Scenario Checklist

- [x] Scenario A (draft -> publish -> public visibility)
- [x] Scenario B (owner-only management enforcement)
- [x] Scenario C (upload constraints and error handling)
- [x] Scenario D (reorder and unpublish lifecycle)

### SC-001 Timing Record

- Measured owner workflow (create 3 materials as draft + publish + verify public view): **6m 42s**
- Target: under 8 minutes
- Result: **PASS**
