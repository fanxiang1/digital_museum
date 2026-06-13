# Tasks: Personal Style UI Refresh

**Input**: Design documents from `specs/003-personal-style-ui-refresh/`

**Prerequisites**: `plan.md` (required), `spec.md` (required), `research.md`, `data-model.md`, `contracts/personal-style-page.contract.yaml`, `quickstart.md`

**Tests**: Include test tasks because specification and plan explicitly require frontend lint/type/test validation and integration checks.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`US1`, `US2`, `US3`)
- All tasks include concrete file paths

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Align branch, task scaffolding, and baseline documentation for this feature.

- [X] T001 Confirm active branch is `003-personal-style-ui-refresh` and keep feature pointer in `.specify/feature.json`
- [X] T002 Create implementation run-log scaffold in `specs/003-personal-style-ui-refresh/implementation-log.md`
- [X] T003 [P] Sync plan context reference in `CLAUDE.md` to `specs/003-personal-style-ui-refresh/plan.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Create shared UI state and navigation primitives required by all stories.

**⚠️ CRITICAL**: No user story work should start before this phase is complete.

- [X] T004 Create shared page-state types from data model in `frontend/src/features/personal-style/public/pageViewModel.ts`
- [X] T005 Extract tab catalog and active-tab helpers into `frontend/src/components/navigation/ProfileTabs.tsx`
- [X] T006 Add responsive navigation container skeleton in `frontend/src/components/navigation/ProfileNavigation.tsx`
- [X] T007 Normalize owner-role detection for frontend runtime in `frontend/src/features/personal-style/auth/useOwnerGuard.ts`
- [X] T008 [P] Extend base personal-style layout tokens for shell + nav regions in `frontend/src/features/personal-style/public/personalStyle.css`

**Checkpoint**: Foundation ready; user story implementation can now proceed.

---

## Phase 3: User Story 1 - Complete Page in No-Data State (Priority: P1) 🎯 MVP

**Goal**: Visitors always see a complete personal style page shell in no-data state; owners additionally see create-entry CTA.

**Independent Test**: Open personal style page with no published materials and verify nav + content shell is visible, visitor sees message, owner sees CTA.

### Tests for User Story 1

- [X] T009 [P] [US1] Add visitor no-data page-shell integration test in `frontend/tests/integration/personalStyleNoDataShell.test.tsx`
- [X] T010 [P] [US1] Add owner-only CTA visibility integration test in `frontend/tests/integration/personalStyleOwnerEmptyCta.test.tsx`

### Implementation for User Story 1

- [X] T011 [US1] Implement no-data state mapping with role-aware CTA flags in `frontend/src/features/personal-style/public/usePublishedMaterials.ts`
- [X] T012 [US1] Implement no-data content panel renderer in `frontend/src/features/personal-style/public/NoDataStatePanel.tsx`
- [X] T013 [US1] Refactor page composition to always render shell + no-data panel in `frontend/src/pages/PersonalStylePage.tsx`
- [X] T014 [US1] Wire owner-only create-entry action in page flow using `frontend/src/features/personal-style/auth/useOwnerGuard.ts` and `frontend/src/pages/PersonalStylePage.tsx`
- [X] T015 [US1] Add no-data visual styles for message and owner CTA in `frontend/src/features/personal-style/public/personalStyle.css`

**Checkpoint**: User Story 1 fully functional and independently testable.

---

## Phase 4: User Story 2 - Consistent Left Navigation Experience (Priority: P2)

**Goal**: Navigation is always present with clear active-tab indicator, and adapts responsively while preserving tab semantics.

**Independent Test**: Validate desktop left-rail and small-screen top-entry behavior with consistent active-tab highlighting and keyboard-accessible navigation.

### Tests for User Story 2

- [X] T016 [P] [US2] Expand responsive-layout integration assertions in `frontend/tests/integration/personalStyleResponsiveLayout.test.tsx`
- [X] T017 [P] [US2] Add active-tab visibility integration test in `frontend/tests/integration/personalStyleActiveTabState.test.tsx`

### Implementation for User Story 2

- [X] T018 [US2] Implement desktop left-rail navigation rendering in `frontend/src/components/navigation/ProfileNavigation.tsx`
- [X] T019 [US2] Implement small-screen top-entry navigation behavior in `frontend/src/components/navigation/ProfileNavigation.tsx`
- [X] T020 [US2] Connect active-tab semantics from tab model to navigation UI in `frontend/src/components/navigation/ProfileTabs.tsx`
- [X] T021 [US2] Integrate navigation container into page layout in `frontend/src/pages/PersonalStylePage.tsx`
- [X] T022 [US2] Add responsive and active-state styling rules in `frontend/src/features/personal-style/public/personalStyle.css`
- [X] T023 [US2] Add accessibility integration tests for keyboard traversal and semantic navigation labels in `frontend/tests/integration/personalStyleAccessibility.test.tsx`
- [X] T024 [US2] Implement navigation accessibility semantics and focus handling in `frontend/src/components/navigation/ProfileNavigation.tsx` and `frontend/src/pages/PersonalStylePage.tsx`

**Checkpoint**: User Stories 1 and 2 both work independently.

---

## Phase 5: User Story 3 - Expansion-Ready Information Architecture (Priority: P3)

**Goal**: Navigation and page model support future profile tabs without redesigning current personal-style behavior.

**Independent Test**: Inject additional tab configuration in tests and verify structure still works while current personal-style flow remains stable.

### Tests for User Story 3

- [X] T025 [P] [US3] Add future-tab configuration regression test in `frontend/tests/integration/personalStyleFutureTabsConfig.test.tsx`
- [X] T026 [P] [US3] Add tab-order stability test for shared tab model in `frontend/tests/integration/personalStyleTabOrderStability.test.tsx`

### Implementation for User Story 3

- [X] T027 [US3] Introduce extensible tab-definition source for profile areas in `frontend/src/components/navigation/profileTabConfig.ts`
- [X] T028 [US3] Refactor navigation consumer to read dynamic tab configuration in `frontend/src/components/navigation/ProfileNavigation.tsx`
- [X] T029 [US3] Update page model wiring for future-tab compatibility in `frontend/src/features/personal-style/public/pageViewModel.ts`
- [X] T030 [US3] Preserve current personal-style behavior while enabling future tab stubs in `frontend/src/pages/PersonalStylePage.tsx`

**Checkpoint**: All user stories independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final validation, contract alignment, and quality gate closure across stories.

- [X] T031 [P] Update UI contract assertions to match implemented behavior in `specs/003-personal-style-ui-refresh/contracts/personal-style-page.contract.yaml`
- [X] T032 [P] Update validation run steps and expected outcomes in `specs/003-personal-style-ui-refresh/quickstart.md`
- [X] T033 Define SC-002 usability sampling protocol and capture template in `specs/003-personal-style-ui-refresh/usability-sampling.md`
- [X] T034 Define SC-003 baseline defect comparison protocol in `specs/003-personal-style-ui-refresh/quickstart.md` and `specs/003-personal-style-ui-refresh/plan.md`
- [X] T035 Run frontend quality gates (`lint/typecheck/test`) from `frontend/package.json` and record outcomes in `specs/003-personal-style-ui-refresh/quickstart.md`
- [X] T036 Run backend regression safety tests from `backend/go.mod` context and record outcomes in `specs/003-personal-style-ui-refresh/quickstart.md`
- [X] T037 Execute SC-002 sampling rehearsal and record preliminary observations in `specs/003-personal-style-ui-refresh/usability-sampling.md`
- [X] T038 Execute end-to-end quickstart scenarios and finalize readiness notes in `specs/003-personal-style-ui-refresh/plan.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: Can start immediately.
- **Phase 2 (Foundational)**: Depends on Phase 1; blocks all user stories.
- **Phase 3 (US1)**: Depends on Phase 2; defines MVP.
- **Phase 4 (US2)**: Depends on Phase 2 and integrates with US1 layout shell.
- **Phase 5 (US3)**: Depends on Phase 2; should preserve US1/US2 behaviors.
- **Phase 6 (Polish)**: Depends on all targeted user stories.

### User Story Dependencies

- **US1 (P1)**: Independent after foundational phase; no dependency on other stories.
- **US2 (P2)**: Independent after foundational phase; can reuse US1 shell but remains independently testable.
- **US3 (P3)**: Independent after foundational phase; validates expansion without blocking US1/US2.

### Within Each User Story

- Write story tests first and confirm failures before implementation.
- Implement shared types/config before page wiring in that story.
- Complete rendering behavior before style polish.
- Validate independent test criteria before moving on.

### Parallel Opportunities

- Setup/Foundational tasks marked `[P]` can run in parallel.
- In US1, T009 and T010 can run in parallel.
- In US2, T016 and T017 can run in parallel.
- In US3, T025 and T026 can run in parallel.
- Polish tasks T031 and T032 can run in parallel.

---

## Parallel Example: User Story 1

```bash
# Run US1 tests in parallel:
Task: "T009 [US1] visitor no-data shell test in frontend/tests/integration/personalStyleNoDataShell.test.tsx"
Task: "T010 [US1] owner CTA visibility test in frontend/tests/integration/personalStyleOwnerEmptyCta.test.tsx"

# Then implement separate-file changes in parallel:
Task: "T011 [US1] state mapping in frontend/src/features/personal-style/public/usePublishedMaterials.ts"
Task: "T012 [US1] no-data panel in frontend/src/features/personal-style/public/NoDataStatePanel.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2.
2. Complete Phase 3 (US1).
3. Validate US1 independently via T009/T010 plus quickstart Scenario A/B.
4. Demo/deploy MVP behavior if needed.

### Incremental Delivery

1. Build foundation once (Phase 1-2).
2. Deliver US1 (no-data complete page + owner CTA).
3. Deliver US2 (responsive nav + active tab clarity).
4. Deliver US3 (future-tab extensibility).
5. Finish with Phase 6 quality gates, SC-002/SC-003 evidence capture, and quickstart verification.

### Parallel Team Strategy

1. Team aligns on Phase 1-2.
2. After Phase 2:
   - Engineer A drives US1.
   - Engineer B drives US2.
   - Engineer C prepares US3 tab-config work.
3. Merge back through Phase 6 verification.

---

## Notes

- All tasks follow checklist format with ID, optional `[P]`, story label for story phases, and explicit file paths.
- Avoid starting story implementation before foundational tasks complete.
- Keep API contracts stable; feature scope is UI behavior and page architecture.
- Commit logically grouped changes on feature branch only (never on `main`/`master`).
