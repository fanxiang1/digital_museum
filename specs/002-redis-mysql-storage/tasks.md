# Tasks: Redis + MySQL Storage Migration

**Input**: Design documents from `/specs/002-redis-mysql-storage/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/, quickstart.md

**Tests**: Include backend contract/integration and frontend regression tasks because plan/spec explicitly require quality gates and migration behavior validation.

**Organization**: Tasks are grouped by user story so each story can be implemented and validated independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: User story label (`[US1]`, `[US2]`, `[US3]`) for story-phase tasks only
- All tasks include exact file paths

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare migration workspace and dependency baseline.

- [X] T001 Record active feature branch and planning kickoff timestamp in specs/002-redis-mysql-storage/plan.md
- [X] T002 Add Redis and MySQL client dependencies in backend/go.mod
- [X] T003 [P] Add Redis/MySQL environment variable examples in backend/.env.example
- [X] T004 [P] Document migration validation commands and prerequisites in specs/002-redis-mysql-storage/quickstart.md

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build shared storage infrastructure used by all user stories.

**⚠️ CRITICAL**: No user-story implementation starts before this phase completes.

- [X] T005 Extend runtime storage configuration fields and loader defaults in backend/internal/config/config.go
- [X] T006 [P] Define cache abstraction and key strategy helpers in backend/internal/repository/showcase_cache.go
- [X] T007 [P] Implement Redis cache client and serialization behavior in backend/internal/repository/redis_showcase_cache.go
- [X] T008 Implement MySQL-backed showcase repository for materials/assets in backend/internal/repository/mysql_showcase_repository.go
- [X] T009 Add SQL migration updates for indexes needed by cache-aside query patterns in backend/internal/repository/migrations/001_init_showcase.sql
- [X] T010 Compose cache-aside repository wrapper (Redis + MySQL fallback/invalidation hooks) in backend/internal/repository/cached_showcase_repository.go
- [X] T011 Update repository contracts for cache-aware read and write invalidation support in backend/internal/domain/showcase/repository.go
- [X] T012 Wire MySQL/Redis/cached repository into HTTP router bootstrap in backend/internal/transport/http/router.go
- [X] T013 [P] Add structured storage observability helpers (hit/miss/fallback/error counters/log fields) in backend/internal/repository/storage_metrics.go

**Checkpoint**: Foundation ready — user stories can now be implemented and tested.

---

## Phase 3: User Story 1 - Stable Public Read Experience (Priority: P1) 🎯 MVP

**Goal**: Visitors get fast and stable published-content reads through Redis cache with MySQL-backed correctness.

**Independent Test**: Repeated `GET /api/public/showcase` for a hot `siteId` returns consistent data and demonstrates cache-hit behavior without contract changes.

### Tests for User Story 1

- [X] T014 [P] [US1] Add contract test for unchanged public response shape in backend/tests/contract/showcase_public_list_test.go
- [X] T015 [P] [US1] Add integration test for cache miss then cache hit read path in backend/tests/integration/showcase_cache_read_path_test.go

### Implementation for User Story 1

- [X] T016 [US1] Implement public-list cache lookup and MySQL fallback flow in backend/internal/transport/http/handlers/public_showcase_handler.go
- [X] T017 [US1] Add read-model mapping and cache payload schema helpers for public materials in backend/internal/repository/showcase_public_cache_model.go
- [X] T018 [US1] Emit public-read storage metrics/log markers for hit/miss/fallback in backend/internal/transport/http/handlers/public_showcase_handler.go
- [X] T019 [US1] Add diagnostic response header integration for data source reporting in backend/internal/transport/http/handlers/public_showcase_handler.go
- [X] T020 [US1] Align API contract notes for public-read compatibility and diagnostic header in specs/002-redis-mysql-storage/contracts/storage-migration.openapi.yaml

**Checkpoint**: User Story 1 is independently functional and testable as MVP.

---

## Phase 4: User Story 2 - Authoritative Data Persistence for Owner Updates (Priority: P2)

**Goal**: Owner writes are durably committed to MySQL and reflected correctly after cache invalidation/refresh.

**Independent Test**: Owner create/update/publish/unpublish operations remain durable across service restart, and public reads reflect latest published state.

### Tests for User Story 2

- [X] T021 [P] [US2] Add contract regression for owner create/update/publish/unpublish behavior in backend/tests/contract/showcase_owner_create_publish_test.go
- [X] T022 [P] [US2] Add integration test for post-write cache invalidation coherence in backend/tests/integration/showcase_cache_invalidation_test.go
- [X] T023 [P] [US2] Add integration test for persistence durability across restart fixture in backend/tests/integration/showcase_persistence_durability_test.go

### Implementation for User Story 2

- [X] T024 [US2] Route owner lifecycle writes through MySQL-backed repository in backend/internal/service/showcase/material_lifecycle_service.go
- [X] T025 [US2] Route owner material management writes through MySQL-backed repository in backend/internal/service/showcase/material_management_service.go
- [X] T026 [US2] Trigger deterministic cache invalidation/refresh after owner write paths in backend/internal/transport/http/handlers/owner_showcase_handler.go
- [X] T027 [US2] Add write-path storage error handling and fallback-safe responses in backend/internal/transport/http/handlers/owner_showcase_handler.go
- [X] T028 [US2] Update migration quickstart scenarios and expected outcomes for durability checks in specs/002-redis-mysql-storage/quickstart.md

**Checkpoint**: User Story 2 works independently and preserves authoritative persistence guarantees.

---

## Phase 5: User Story 3 - Graceful Read Fallback During Cache Issues (Priority: P3)

**Goal**: Service continues returning correct reads from MySQL when Redis is unavailable or entries are missing/stale.

**Independent Test**: Simulated Redis outage and forced cache misses still return correct content with observable fallback events.

### Tests for User Story 3

- [X] T029 [P] [US3] Add integration test for Redis-unavailable graceful degradation in backend/tests/integration/showcase_cache_unavailable_fallback_test.go
- [X] T030 [P] [US3] Add integration test for stale-cache safety against draft leakage in backend/tests/integration/showcase_stale_cache_visibility_test.go

### Implementation for User Story 3

- [X] T031 [US3] Implement cache-client failure tolerance and fallback-safe behavior in backend/internal/repository/redis_showcase_cache.go
- [X] T032 [US3] Harden cache-aside repository with stale payload rejection and MySQL fallback in backend/internal/repository/cached_showcase_repository.go
- [X] T033 [US3] Emit fallback and cache-error telemetry for operator diagnosis in backend/internal/repository/storage_metrics.go
- [X] T034 [US3] Document outage-mode behavior and expected telemetry in specs/002-redis-mysql-storage/research.md

**Checkpoint**: User Story 3 is independently functional and validates resilience requirements.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final alignment, documentation, and full-suite verification across stories.

- [X] T035 [P] Run full backend test suite and stabilize failures in backend/tests/
- [X] T036 [P] Run frontend regression checks and stabilize failures in frontend/tests/integration/
- [X] T037 Reconcile implementation details with migration contract in specs/002-redis-mysql-storage/contracts/storage-migration.openapi.yaml
- [X] T038 Update implementation notes and traceability mapping in specs/002-redis-mysql-storage/plan.md
- [X] T039 Execute end-to-end validation checklist and record completion evidence in specs/002-redis-mysql-storage/quickstart.md
- [X] T040 Define and implement SC-001 sampling procedure (>=1000 public reads) in backend/tests/integration/showcase_read_sampling_test.go
- [X] T041 Define and implement SC-002 verification procedure (>=300 owner write-read cycles) in backend/tests/integration/showcase_write_durability_sampling_test.go
- [X] T042 Define and implement SC-003 fallback procedure (>=500 forced miss/unavailable reads) in backend/tests/integration/showcase_fallback_sampling_test.go
- [X] T043 Capture SC-004 pre/post 14-day visibility defect baseline and comparison log in specs/002-redis-mysql-storage/release-validation.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: starts immediately
- **Phase 2 (Foundational)**: depends on Phase 1; blocks all user stories
- **Phase 3 (US1)**: depends on Phase 2 completion
- **Phase 4 (US2)**: depends on Phase 2 completion; can start after US1 or in parallel if capacity allows
- **Phase 5 (US3)**: depends on Phase 2 completion; should run after core cache/repo behavior exists (T016-T027)
- **Phase 6 (Polish)**: depends on all selected user stories being complete

### User Story Dependencies

- **US1 (P1)**: no dependency on other user stories; defines MVP
- **US2 (P2)**: depends on foundational storage wiring, not on US3
- **US3 (P3)**: depends on foundational storage wiring and benefits from US1 read path implementation

### Within Each User Story

- Tests first (contract/integration), then implementation tasks
- Repository/service changes before handler/contract/docs updates
- Story checkpoint must pass before advancing priority

### Parallel Opportunities

- Phase 1: T003 and T004 can run in parallel
- Phase 2: T006, T007, and T013 can run in parallel after T005
- US1: T014 and T015 parallel; T017 can run alongside T016 once cache model shape is defined
- US2: T021, T022, T023 parallel; T024 and T025 parallel before handler integration T026
- US3: T029 and T030 parallel; T031 and T033 parallel before T032 integration
- Polish: T035 and T036 parallel; T040, T041, and T042 can run in parallel after core story paths stabilize

---

## Parallel Example: User Story 1

```bash
# Run US1 verification tasks in parallel:
Task: "T014 [US1] Contract regression in backend/tests/contract/showcase_public_list_test.go"
Task: "T015 [US1] Cache read path integration in backend/tests/integration/showcase_cache_read_path_test.go"

# Then parallel implementation tasks:
Task: "T016 [US1] Public handler cache-aside flow in backend/internal/transport/http/handlers/public_showcase_handler.go"
Task: "T017 [US1] Cache model helpers in backend/internal/repository/showcase_public_cache_model.go"
```

## Parallel Example: User Story 2

```bash
# Start US2 tests in parallel:
Task: "T021 [US2] Owner contract regression in backend/tests/contract/showcase_owner_create_publish_test.go"
Task: "T022 [US2] Cache invalidation integration in backend/tests/integration/showcase_cache_invalidation_test.go"
Task: "T023 [US2] Durability integration in backend/tests/integration/showcase_persistence_durability_test.go"

# Parallel core implementation:
Task: "T024 [US2] Lifecycle write path in backend/internal/service/showcase/material_lifecycle_service.go"
Task: "T025 [US2] Management write path in backend/internal/service/showcase/material_management_service.go"
```

## Parallel Example: User Story 3

```bash
# Run resilience tests in parallel:
Task: "T029 [US3] Redis outage fallback in backend/tests/integration/showcase_cache_unavailable_fallback_test.go"
Task: "T030 [US3] Stale-cache visibility safety in backend/tests/integration/showcase_stale_cache_visibility_test.go"

# Parallel resilience implementation:
Task: "T031 [US3] Cache failure tolerance in backend/internal/repository/redis_showcase_cache.go"
Task: "T033 [US3] Fallback telemetry in backend/internal/repository/storage_metrics.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2.
2. Deliver Phase 3 (US1) end-to-end.
3. Validate SC-001/SC-002/SC-003 sampling thresholds and SC-004 baseline comparison artifacts.
4. Demo/deploy MVP before expanding to owner-write and resilience enhancements.

### Incremental Delivery

1. Foundation (Phases 1-2)
2. US1 (public read acceleration)
3. US2 (authoritative persistence + write invalidation)
4. US3 (graceful degradation under cache failure)
5. Polish and full validation

### Parallel Team Strategy

1. One developer handles repository/cache core (Phase 2).
2. One developer handles public read path (US1) once Phase 2 lands.
3. One developer handles owner write durability (US2) in parallel after foundational merge.
4. Resilience and observability tasks (US3) proceed after US1/US2 core paths are stable.

---

## Notes

- Every task follows required checklist format: checkbox + Task ID + optional `[P]` + optional `[USx]` + exact file path.
- Keep API contract behavior stable for consumers; storage changes are internal.
- Do not commit to `main`/`master`; keep delivery on feature branch and PR workflow.
