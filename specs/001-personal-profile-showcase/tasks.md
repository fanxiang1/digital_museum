# Tasks: Personal Profile Showcase Site

**Input**: Design documents from `specs/001-personal-profile-showcase/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/personal-showcase.openapi.yaml`, `quickstart.md`

**Tests**: Included, because the specification and constitution require backend/frontend automated quality gates.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no direct dependency)
- **[Story]**: User story mapping (`[US1]`, `[US2]`, `[US3]`)
- Every task includes concrete file path(s)

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize project structure and baseline tooling for split web delivery.

- [x] T000 Create and switch to feature branch `001-personal-profile-showcase` before any implementation work
- [x] T001 Initialize backend module and dependencies in `backend/go.mod`
- [x] T002 Initialize frontend app package and scripts in `frontend/package.json`
- [x] T003 [P] Create backend entrypoint and bootstrap wiring in `backend/cmd/server/main.go`
- [x] T004 [P] Create frontend entrypoint and router shell in `frontend/src/main.tsx`
- [x] T005 [P] Add environment variable templates for backend and frontend in `backend/.env.example` and `frontend/.env.example`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core capabilities required before implementing any user story.

**⚠️ CRITICAL**: No user story work starts before this phase is complete.

- [x] T006 Create backend config loader for DB/storage/auth settings in `backend/internal/config/config.go`
- [x] T007 [P] Implement shared API error model and middleware in `backend/internal/transport/http/middleware/error_middleware.go`
- [x] T008 [P] Implement owner authentication middleware in `backend/internal/transport/http/middleware/owner_auth.go`
- [x] T009 Create core domain entities (`ProfileSite`, `ShowcaseMaterial`, `MediaAsset`) in `backend/internal/domain/showcase/entities.go`
- [x] T010 Create repository interfaces for showcase and media persistence in `backend/internal/domain/showcase/repository.go`
- [x] T045 Create database schema and migrations for profile, materials, and media assets in `backend/internal/repository/migrations/001_init_showcase.sql`
- [x] T046 Implement concrete repository persistence layer for showcase and media in `backend/internal/repository/showcase_repository.go`
- [x] T011 [P] Implement object storage client abstraction for media assets in `backend/internal/service/media/storage_client.go`
- [x] T012 [P] Register HTTP router groups and route skeletons from contract in `backend/internal/transport/http/router.go`
- [x] T013 [P] Create frontend typed API client and error adapter in `frontend/src/services/apiClient.ts`
- [x] T014 [P] Create frontend auth state guard for owner-only actions in `frontend/src/features/personal-style/auth/useOwnerGuard.ts`

**Checkpoint**: Foundation ready - user story implementation can now begin.

---

## Phase 3: User Story 1 - Build Personal Showcase Content (Priority: P1) 🎯 MVP

**Goal**: Owner uploads photo/video/text as draft and explicitly publishes to public view.

**Independent Test**: Upload one photo, one video, one text as draft; publish all; verify only published items appear publicly in expected order.

### Tests for User Story 1

- [x] T015 [P] [US1] Add backend contract tests for create draft and publish endpoints in `backend/tests/contract/showcase_owner_create_publish_test.go`
- [x] T016 [P] [US1] Add backend integration tests for media upload validation (`<=20MB`, `<5min`) in `backend/tests/integration/media_upload_validation_test.go`
- [x] T017 [P] [US1] Add frontend integration test for draft-to-publish owner flow in `frontend/tests/integration/personalStyleDraftPublish.test.tsx`

### Implementation for User Story 1

- [x] T018 [P] [US1] Implement media upload service with type/size/duration validation in `backend/internal/service/media/upload_service.go`
- [x] T019 [P] [US1] Implement showcase create and publish domain service in `backend/internal/service/showcase/material_lifecycle_service.go`
- [x] T020 [US1] Implement owner endpoints (`POST /api/owner/media/upload`, `POST /api/owner/showcase`, `POST /publish`) in `backend/internal/transport/http/handlers/owner_showcase_handler.go`
- [x] T021 [P] [US1] Implement frontend owner uploader and draft composer UI in `frontend/src/features/personal-style/owner/MaterialUploader.tsx`
- [x] T022 [P] [US1] Implement frontend draft list and publish action UI in `frontend/src/features/personal-style/owner/DraftMaterialList.tsx`
- [x] T023 [US1] Implement public published-material list page and API wiring in `frontend/src/pages/PersonalStylePage.tsx`
- [x] T047 [US1] Implement backend public listing handler (`GET /api/public/showcase`) with published-only filter and ordering in `backend/internal/transport/http/handlers/public_showcase_handler.go`

**Checkpoint**: User Story 1 is independently functional and MVP-ready.

---

## Phase 4: User Story 2 - Curate and Maintain Materials (Priority: P2)

**Goal**: Owner edits, reorders, deletes, publishes/unpublishes materials while preserving public consistency.

**Independent Test**: Edit one item, reorder two items, delete one item, unpublish one item; verify management and public views stay consistent.

### Tests for User Story 2

- [x] T024 [P] [US2] Add backend contract tests for update/reorder/delete/unpublish endpoints in `backend/tests/contract/showcase_owner_manage_test.go`
- [x] T025 [P] [US2] Add backend integration test for display-order uniqueness and persistence in `backend/tests/integration/showcase_ordering_test.go`
- [x] T026 [P] [US2] Add frontend integration test for owner edit/reorder/delete workflow in `frontend/tests/integration/personalStyleManageMaterials.test.tsx`

### Implementation for User Story 2

- [x] T027 [P] [US2] Implement showcase update/reorder/delete/unpublish service logic in `backend/internal/service/showcase/material_management_service.go`
- [x] T028 [US2] Extend owner showcase handler for patch/delete/unpublish routes in `backend/internal/transport/http/handlers/owner_showcase_handler.go`
- [x] T029 [P] [US2] Implement owner material editor panel in `frontend/src/features/personal-style/owner/MaterialEditorPanel.tsx`
- [x] T030 [P] [US2] Implement owner reorder list interactions with optimistic updates in `frontend/src/features/personal-style/owner/MaterialOrderList.tsx`
- [x] T031 [US2] Implement owner deletion confirmation and unpublish controls in `frontend/src/features/personal-style/owner/MaterialActions.tsx`

**Checkpoint**: User Stories 1 and 2 are independently testable and can be demonstrated separately.

---

## Phase 5: User Story 3 - Enjoy an Attractive and Interactive Experience (Priority: P3)

**Goal**: Visitors get smooth, visually coherent browsing with responsive layout and media preview interactions.

**Independent Test**: Visitor navigates tabs, opens/ closes media previews, and browses on narrow viewport with no blocking UX defects.

### Tests for User Story 3

- [x] T032 [P] [US3] Add frontend integration test for visitor tab navigation and media preview in `frontend/tests/integration/personalStyleVisitorExperience.test.tsx`
- [x] T033 [P] [US3] Add frontend responsive layout test coverage for mobile viewport in `frontend/tests/integration/personalStyleResponsiveLayout.test.tsx`
- [x] T034 [P] [US3] Add backend contract test for public listing endpoint filtering published-only materials in `backend/tests/contract/showcase_public_list_test.go`

### Implementation for User Story 3

- [x] T035 [P] [US3] Implement tab navigation and transition behavior for profile sections in `frontend/src/components/navigation/ProfileTabs.tsx`
- [x] T036 [P] [US3] Implement photo/video preview modal with fallback rendering in `frontend/src/features/personal-style/public/MediaPreviewModal.tsx`
- [x] T037 [P] [US3] Implement responsive layout and style tokens for personal-style section in `frontend/src/features/personal-style/public/personalStyle.css`
- [x] T038 [US3] Enhance public listing experience with preview-focused response shaping in `backend/internal/transport/http/handlers/public_showcase_handler.go`
- [x] T039 [US3] Refine public listing hook with skeleton/error/empty states in `frontend/src/features/personal-style/public/usePublishedMaterials.ts`

**Checkpoint**: All three user stories are independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final hardening, quality gates, and release readiness.

- [x] T040 [P] Run backend unit/integration/contract suites and document results in `specs/001-personal-profile-showcase/quickstart.md`
- [x] T041 [P] Run frontend lint/type/unit/integration suites and document results in `specs/001-personal-profile-showcase/quickstart.md`
- [x] T042 Validate OpenAPI contract against implemented handlers and sync updates in `specs/001-personal-profile-showcase/contracts/personal-showcase.openapi.yaml`
- [x] T043 [P] Update implementation notes and usage guidance in `specs/001-personal-profile-showcase/research.md`
- [x] T044 Execute end-to-end quickstart scenarios and capture pass/fail checklist in `specs/001-personal-profile-showcase/quickstart.md`
- [x] T048 Measure and record SC-001 timed workflow (3 materials draft-to-publish under 8 minutes) in `specs/001-personal-profile-showcase/quickstart.md`
- [x] T049 Add visual consistency verification checklist (typography/spacing/alignment) with measurable pass criteria in `frontend/tests/integration/personalStyleVisualConsistency.test.tsx`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: Start immediately.
- **Phase 2 (Foundational)**: Depends on Phase 1 completion; blocks all user stories.
- **Phase 3-5 (User Stories)**: Depend on Phase 2 completion.
- **Phase 6 (Polish)**: Depends on completion of selected user stories.

### User Story Dependencies

- **US1 (P1)**: Starts after Phase 2; no dependency on US2/US3 and includes public read path baseline.
- **US2 (P2)**: Starts after Phase 2 and builds on shared material lifecycle, but remains independently testable.
- **US3 (P3)**: Starts after Phase 2 and reads published data contracts; independent from owner-management internals.

### Within Each User Story

- Tests first, then model/service/handler implementation.
- Backend contract alignment before frontend integration sign-off.
- Story-specific checkpoint must pass before marking story complete.

### Parallel Opportunities

- All `[P]` tasks in Phase 1 and Phase 2 can run concurrently.
- For each user story, backend tests and frontend integration tests marked `[P]` can run in parallel.
- Backend and frontend implementation tasks within the same story marked `[P]` can be split across team members.

---

## Parallel Example: User Story 1

```bash
Task: "T015 [US1] backend contract tests in backend/tests/contract/showcase_owner_create_publish_test.go"
Task: "T017 [US1] frontend integration test in frontend/tests/integration/personalStyleDraftPublish.test.tsx"
Task: "T018 [US1] media upload service in backend/internal/service/media/upload_service.go"
Task: "T021 [US1] owner uploader UI in frontend/src/features/personal-style/owner/MaterialUploader.tsx"
```

## Parallel Example: User Story 2

```bash
Task: "T024 [US2] backend contract tests in backend/tests/contract/showcase_owner_manage_test.go"
Task: "T026 [US2] frontend integration test in frontend/tests/integration/personalStyleManageMaterials.test.tsx"
Task: "T029 [US2] owner material editor in frontend/src/features/personal-style/owner/MaterialEditorPanel.tsx"
Task: "T030 [US2] owner reorder list in frontend/src/features/personal-style/owner/MaterialOrderList.tsx"
```

## Parallel Example: User Story 3

```bash
Task: "T032 [US3] visitor interaction test in frontend/tests/integration/personalStyleVisitorExperience.test.tsx"
Task: "T035 [US3] tab navigation component in frontend/src/components/navigation/ProfileTabs.tsx"
Task: "T036 [US3] media preview modal in frontend/src/features/personal-style/public/MediaPreviewModal.tsx"
Task: "T038 [US3] public listing handler in backend/internal/transport/http/handlers/public_showcase_handler.go"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Complete Phase 1 + Phase 2.
2. Deliver Phase 3 (US1) end-to-end.
3. Validate US1 independently using T015-T023, T047 and quickstart Scenario A.
4. Demo/deploy MVP before taking US2/US3.

### Incremental Delivery

1. Foundation complete -> US1 (publishable MVP)
2. Add US2 (curation lifecycle)
3. Add US3 (visual/interactive quality)
4. Run Phase 6 hardening before release cut

### Parallel Team Strategy

1. Team completes setup/foundation jointly.
2. After Phase 2:
   - Engineer A: backend lifecycle and contracts (US1/US2)
   - Engineer B: owner management UI (US1/US2)
   - Engineer C: public browsing UX (US3)
3. Integrate by story checkpoint, not by arbitrary file completion.

---

## Notes

- All tasks follow strict checklist format: `- [ ] Txxx [P?] [US?] Description with path`.
- `[USx]` labels only appear in user story phases.
- Each user story has independent test criteria and executable validation tasks.
- Branch rule remains mandatory: do not commit directly to `main`/`master`.
