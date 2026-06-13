# Tasks: Register & Multi-Method Login

**Input**: Design documents from `specs/004-register-login-auth/`

**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/, quickstart.md

**Tests**: Include backend contract/integration and frontend integration tasks because constitution quality gates require automated validation.

**Organization**: Tasks are grouped by user story so each story can be implemented and validated independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no blocking dependency)
- **[Story]**: User story label (`[US1]`, `[US2]`, `[US3]`) for story-phase tasks only
- Every task includes exact file path(s)

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare repo and feature scaffolding for auth implementation.

- [ ] T001 Create and switch to feature branch `004-register-login-auth` from repository root `./`
- [ ] T002 Add auth-related environment placeholders in `backend/.env.example`
- [ ] T003 Create frontend auth feature barrel and directory scaffold in `frontend/src/features/auth/index.ts`
- [ ] T004 [P] Add auth contract reference note in `specs/004-register-login-auth/quickstart.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core backend/frontend auth foundation required before user stories.

**⚠️ CRITICAL**: Complete this phase before starting user-story phases.

- [ ] T005 Create auth schema migration for accounts, contact bindings, and sessions in `backend/internal/repository/migrations/002_init_auth.sql`
- [ ] T006 [P] Define auth domain entities in `backend/internal/domain/auth/entities.go`
- [ ] T007 [P] Define auth repository interfaces in `backend/internal/domain/auth/repository.go`
- [ ] T008 Implement MySQL auth repository for account/contact/session persistence in `backend/internal/repository/mysql_auth_repository.go`
- [ ] T009 [P] Implement Redis verification challenge store in `backend/internal/repository/redis_auth_challenge_store.go`
- [ ] T010 [P] Implement Redis password lockout store in `backend/internal/repository/redis_auth_lockout_store.go`
- [ ] T011 Implement shared auth service orchestration and dependency wiring in `backend/internal/service/auth/auth_service.go`
- [ ] T012 Add auth HTTP handler entry and route mounting in `backend/internal/transport/http/handlers/auth_handler.go` and `backend/internal/transport/http/router.go`
- [ ] T013 [P] Add frontend auth API client wrappers in `frontend/src/services/authApi.ts`
- [ ] T014 [P] Add frontend auth session bootstrap hook in `frontend/src/features/auth/useAuthSession.ts`

**Checkpoint**: Foundation complete; user-story execution can begin.

---

## Phase 3: User Story 1 - 新用户完成注册 (Priority: P1) 🎯 MVP

**Goal**: Allow mobile/email registration with pre-create verification, uniqueness checks, and auto-login redirect.

**Independent Test**: New user can register with mobile or email only after valid verification and is automatically signed in and redirected.

### Tests for User Story 1

- [ ] T015 [P] [US1] Add backend contract test for verified registration flow in `backend/tests/contract/auth_register_test.go`
- [ ] T016 [P] [US1] Add frontend integration test for registration success/error paths in `frontend/tests/integration/authRegistrationFlow.test.ts`

### Implementation for User Story 1

- [ ] T017 [P] [US1] Implement registration challenge issuance and verification rules (purpose=register) in `backend/internal/service/auth/auth_challenge_service.go`
- [ ] T018 [US1] Implement register service for username/password + verified contact creation in `backend/internal/service/auth/register_service.go`
- [ ] T019 [US1] Implement register HTTP endpoint and response mapping in `backend/internal/transport/http/handlers/auth_handler_register.go`
- [ ] T020 [P] [US1] Build registration page and form layout in `frontend/src/features/auth/RegisterPage.tsx`
- [ ] T021 [US1] Implement registration submit actions and auto-login redirect behavior in `frontend/src/features/auth/registerActions.ts`
- [ ] T022 [US1] Wire registration route rendering and navigation entry in `frontend/src/main.tsx`
- [ ] T023 [US1] Implement uniqueness and verification error state rendering in `frontend/src/features/auth/RegisterPage.tsx`

**Checkpoint**: US1 is independently functional and testable (MVP scope).

---

## Phase 4: User Story 2 - 默认账号密码登录 (Priority: P1)

**Goal**: Provide default username+password login with temporary lockout after repeated failures.

**Independent Test**: Existing user logs in by default password method; repeated wrong password attempts trigger lockout and clear lockout feedback.

### Tests for User Story 2

- [ ] T024 [P] [US2] Add backend contract test for password login and lockout behavior in `backend/tests/contract/auth_login_password_test.go`
- [ ] T025 [P] [US2] Add frontend integration test for default password login mode in `frontend/tests/integration/authPasswordLogin.test.ts`

### Implementation for User Story 2

- [ ] T026 [US2] Implement password login service with failed-attempt threshold logic in `backend/internal/service/auth/password_login_service.go`
- [ ] T027 [US2] Enforce and reset lockout state through Redis lock store integration in `backend/internal/repository/redis_auth_lockout_store.go`
- [ ] T028 [US2] Implement username+password login endpoint with lockout error contract in `backend/internal/transport/http/handlers/auth_handler_login_password.go`
- [ ] T029 [P] [US2] Build login page default mode UI in `frontend/src/features/auth/LoginPage.tsx`
- [ ] T030 [US2] Implement lockout remaining-time messaging component in `frontend/src/features/auth/components/LockoutNotice.tsx`
- [ ] T031 [US2] Implement post-login redirect helper for authenticated home navigation in `frontend/src/features/auth/usePostAuthRedirect.ts`

**Checkpoint**: US2 works independently on top of account data and passes lockout acceptance criteria.

---

## Phase 5: User Story 3 - 验证码快捷登录与主题化体验 (Priority: P2)

**Goal**: Provide email/mobile code login plus museum-themed, responsive auth UX.

**Independent Test**: User can switch to email/mobile code login and complete login; auth pages remain theme-consistent and responsive.

### Tests for User Story 3

- [ ] T032 [P] [US3] Add backend contract test for code send + code login endpoints in `backend/tests/contract/auth_login_code_test.go`
- [ ] T033 [P] [US3] Add frontend integration test for code-login switching and themed rendering in `frontend/tests/integration/authCodeLoginTheme.test.ts`

### Implementation for User Story 3

- [ ] T034 [US3] Implement OTP send endpoint with 5-minute TTL and 60-second resend cooldown in `backend/internal/transport/http/handlers/auth_handler_send_code.go`
- [ ] T035 [US3] Implement email/mobile OTP login endpoint and challenge validation in `backend/internal/transport/http/handlers/auth_handler_login_code.go`
- [ ] T036 [P] [US3] Implement login-method switcher (password/email code/mobile code) in `frontend/src/features/auth/components/LoginMethodSwitcher.tsx`
- [ ] T037 [US3] Implement code-login request/submit actions in `frontend/src/features/auth/codeLoginActions.ts`
- [ ] T038 [P] [US3] Add digital museum themed auth styles in `frontend/src/features/auth/auth.css`
- [ ] T039 [US3] Implement responsive and accessible auth layout wrapper in `frontend/src/features/auth/AuthLayout.tsx`
- [ ] T040 [US3] Integrate themed auth pages with personal style entry flow in `frontend/src/pages/PersonalStylePage.tsx`

**Checkpoint**: US3 is independently testable and satisfies OTP + UI theme/responsive acceptance scenarios.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final hardening, consistency, and full validation.

- [ ] T041 [P] Add input normalization utility for username/email/mobile in `backend/internal/service/auth/input_normalizer.go`
- [ ] T042 [P] Add backend integration tests for session bootstrap semantics in `backend/tests/integration/auth_session_bootstrap_test.go`
- [ ] T043 [P] Add frontend integration test for authenticated session bootstrap behavior in `frontend/tests/integration/authSessionBootstrap.test.ts`
- [ ] T044 Align API error mapping and shared auth response helpers in `backend/internal/transport/http/handlers/auth_handler.go`
- [ ] T045 Run full validation commands and record outcomes in `specs/004-register-login-auth/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: Starts immediately
- **Phase 2 (Foundational)**: Depends on Phase 1; blocks all user stories
- **Phase 3 (US1)**: Depends on Phase 2; recommended MVP delivery point
- **Phase 4 (US2)**: Depends on Phase 2 and reusable account base from US1 test data
- **Phase 5 (US3)**: Depends on Phase 2; can proceed after US1 or in parallel with US2 if staffed
- **Phase 6 (Polish)**: Depends on completion of target user stories

### User Story Dependencies

- **US1 (P1)**: First functional increment (registration + auto-login)
- **US2 (P1)**: Uses existing accounts; safest after US1 baseline
- **US3 (P2)**: Reuses shared challenge/session foundations; can proceed once foundational APIs are stable

### Within Each User Story

- Contract/integration tests first (expected to fail before implementation)
- Backend service/domain updates before endpoint wiring
- Frontend action/state wiring before final UI behavior refinements
- Story-specific checkpoint validation before moving on

### Parallel Opportunities

- Setup/Foundational tasks marked `[P]` can execute in parallel across backend/frontend files
- In each story, test tasks marked `[P]` can run concurrently
- UI component/style tasks (`[P]`) can run while backend endpoint tasks are in progress
- Cross-cutting polish tests and normalization tasks can run concurrently

---

## Parallel Example: User Story 1

```bash
# Parallel test setup (US1)
Task: "T015 [US1] backend/tests/contract/auth_register_test.go"
Task: "T016 [US1] frontend/tests/integration/authRegistrationFlow.test.ts"

# Parallel implementation slices (US1)
Task: "T017 [US1] backend/internal/service/auth/auth_challenge_service.go"
Task: "T020 [US1] frontend/src/features/auth/RegisterPage.tsx"
```

---

## Implementation Strategy

### MVP First (US1)

1. Complete Phase 1 and Phase 2
2. Deliver Phase 3 (US1) fully
3. Validate US1 independently via contract + integration tests
4. Demo/deploy MVP increment

### Incremental Delivery

1. Add US2 (default password login + lockout) and validate
2. Add US3 (OTP login + themed UX) and validate
3. Finish polish phase and run full quickstart validation

### Parallel Team Strategy

1. Shared effort on Setup + Foundational phases
2. After foundation:
   - Backend-focused developer: T026/T027/T028/T034/T035
   - Frontend-focused developer: T029/T030/T036/T037/T038/T039/T040
   - QA/automation-focused developer: T024/T025/T032/T033/T042/T043

---

## Notes

- All tasks follow required checklist format with Task ID, optional `[P]`, optional `[USx]`, and explicit file path.
- Keep commits scoped per logical task group on feature branch only.
- Do not merge to `main`/`master` directly; use reviewed PR flow per constitution.
