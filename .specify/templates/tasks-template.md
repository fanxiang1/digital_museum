---

description: "Task list template for feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: The examples below include test tasks. Tests are OPTIONAL - only include them if explicitly requested in the feature specification.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Single project**: `src/`, `tests/` at repository root
- **Web app**: `backend/src/`, `frontend/src/`
- **Mobile**: `api/src/`, `ios/src/` or `android/src/`
- Paths shown below assume single project - adjust based on plan.md structure
- In this repository, backend task examples SHOULD use Go file paths (`.go`) and frontend
  task examples SHOULD use TypeScript/TSX file paths (`.ts` / `.tsx`).

<!--
  ============================================================================
  IMPORTANT: The tasks below are SAMPLE TASKS for illustration purposes only.

  The /speckit-tasks command MUST replace these with actual tasks based on:
  - User stories from spec.md (with their priorities P1, P2, P3...)
  - Feature requirements from plan.md
  - Entities from data-model.md
  - Endpoints from contracts/

  Tasks MUST be organized by user story so each story can be:
  - Implemented independently
  - Tested independently
  - Delivered as an MVP increment

  DO NOT keep these sample tasks in the generated tasks.md file.
  ============================================================================
-->

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Create a new feature branch for this requirement (never commit directly to `main`/`master`)
- [ ] T002 Create project structure per implementation plan
- [ ] T003 Initialize [language] project with [framework] dependencies
- [ ] T004 [P] Configure linting and formatting tools
- [ ] T005 Define Simplified Chinese default copy and glossary baseline for user-facing text

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

Examples of foundational tasks (adjust based on your project):

- [ ] T006 Setup database schema and migrations framework
- [ ] T007 [P] Implement authentication/authorization framework
- [ ] T008 [P] Setup API routing and middleware structure
- [ ] T009 Create base models/entities that all stories depend on
- [ ] T010 Configure error handling and logging infrastructure
- [ ] T011 Setup environment configuration management

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - [Title] (Priority: P1) 🎯 MVP

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 1 (OPTIONAL - only if tests requested) ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T012 [P] [US1] Backend contract test for [endpoint] in backend/tests/contract/[name]_test.go
- [ ] T013 [P] [US1] Frontend integration test for [user journey] in frontend/tests/integration/[name].test.tsx

### Implementation for User Story 1

- [ ] T014 [P] [US1] Create backend [Entity1] model in backend/src/models/[entity1].go
- [ ] T015 [P] [US1] Create frontend [Entity2] model/type in frontend/src/types/[entity2].ts
- [ ] T016 [US1] Implement backend [Service] in backend/src/services/[service].go (depends on T014)
- [ ] T017 [US1] Implement frontend [endpoint/feature] in frontend/src/[location]/[file].tsx
- [ ] T018 [US1] Add validation and error handling
- [ ] T019 [US1] Add logging for user story 1 operations
- [ ] T020 [US1] Ensure all new user-facing copy is Simplified Chinese in frontend/src/[location]/[file].tsx

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - [Title] (Priority: P2)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 2 (OPTIONAL - only if tests requested) ⚠️

- [ ] T021 [P] [US2] Backend contract test for [endpoint] in backend/tests/contract/[name]_test.go
- [ ] T022 [P] [US2] Frontend integration test for [user journey] in frontend/tests/integration/[name].test.tsx

### Implementation for User Story 2

- [ ] T023 [P] [US2] Create backend [Entity] model in backend/src/models/[entity].go
- [ ] T024 [US2] Implement backend [Service] in backend/src/services/[service].go
- [ ] T025 [US2] Implement frontend [endpoint/feature] in frontend/src/[location]/[file].tsx
- [ ] T026 [US2] Integrate with User Story 1 components (if needed)
- [ ] T027 [US2] Verify user-facing copy remains Simplified Chinese across affected flows

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - [Title] (Priority: P3)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 3 (OPTIONAL - only if tests requested) ⚠️

- [ ] T028 [P] [US3] Backend contract test for [endpoint] in backend/tests/contract/[name]_test.go
- [ ] T029 [P] [US3] Frontend integration test for [user journey] in frontend/tests/integration/[name].test.tsx

### Implementation for User Story 3

- [ ] T030 [P] [US3] Create backend [Entity] model in backend/src/models/[entity].go
- [ ] T031 [US3] Implement backend [Service] in backend/src/services/[service].go
- [ ] T032 [US3] Implement frontend [endpoint/feature] in frontend/src/[location]/[file].tsx
- [ ] T033 [US3] Validate Simplified Chinese consistency for all newly introduced UI copy

**Checkpoint**: All user stories should now be independently functional

---

[Add more user story phases as needed, following the same pattern]

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] TXXX [P] Documentation updates in docs/
- [ ] TXXX Code cleanup and refactoring
- [ ] TXXX Performance optimization across all stories
- [ ] TXXX [P] Additional unit tests (if requested) in tests/unit/
- [ ] TXXX Security hardening
- [ ] TXXX Cross-story language QA pass for Simplified Chinese terminology consistency
- [ ] TXXX Run quickstart.md validation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - May integrate with US1 but should be independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - May integrate with US1/US2 but should be independently testable

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Models before services
- Services before endpoints
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together (if tests requested):
Task: "Backend contract test for [endpoint] in backend/tests/contract/[name]_test.go"
Task: "Frontend integration test for [user journey] in frontend/tests/integration/[name].test.tsx"

# Launch all models for User Story 1 together:
Task: "Create backend [Entity1] model in backend/src/models/[entity1].go"
Task: "Create frontend [Entity2] type in frontend/src/types/[entity2].ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group on the feature branch (never directly on `main`/`master`)
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
