# Implementation Plan: Register & Multi-Method Login

**Branch**: `[004-register-login-auth]` | **Date**: 2026-06-13 | **Spec**: [`specs/004-register-login-auth/spec.md`](./spec.md)

**Input**: Feature specification from `specs/004-register-login-auth/spec.md`

**Branch Rule**: Create a new branch for this requirement before implementation.
Direct commits to `main`/`master` are prohibited.

## Summary

Add a complete account entry flow for the digital museum: registration by mobile or email (both requiring channel verification before account creation), default username+password login, optional email/SMS verification-code login, temporary lock after repeated password failures, and auto-login redirect after successful registration. Keep backend and frontend responsibilities separated while introducing theme-consistent login/register pages aligned with the personal digital museum experience.

## Technical Context

**Language/Version**:
- Backend: Go 1.23
- Frontend: TypeScript (React 18+ target per constitution)

**Primary Dependencies**:
- Backend standard library `net/http` router and middleware pattern already used in `backend/internal/transport/http`
- MySQL persistence via `github.com/go-sql-driver/mysql`
- Redis via `github.com/redis/go-redis/v9` for ephemeral verification challenge and lockout state
- Frontend Vite + TypeScript app structure under `frontend/src`

**Storage**:
- MySQL for durable user accounts and credential metadata
- Redis for short-lived verification challenges and temporary lockout counters/windows

**Testing**:
- Backend: `go test ./...` with new contract + integration coverage for auth APIs
- Frontend: `npm run lint`, `npm run typecheck`, `npm run test`
- End-to-end validation through quickstart scenarios (registration, three login modes, lockout behavior)

**Target Platform**:
- Web application deployed as split frontend/backend services
- Modern desktop and mobile browsers for auth pages

**Project Type**:
- Split web application (Go backend + TypeScript frontend)

**Performance Goals**:
- Registration completion success target >=90% within 2 minutes (SC-001)
- Login completion success target >=95% within 60 seconds across supported methods (SC-002)
- Verification code issuance usability target >=95% within 30 seconds (SC-003)

**Constraints**:
- Registration must verify selected channel before account creation
- Verification code validity fixed to 5 minutes with 60-second resend cooldown
- Password login requires temporary lockout after consecutive failures (15-minute lock window from clarification)
- Preserve compatibility with existing architecture and quality gates

**Scale/Scope**:
- Initial scope: one authentication domain serving registration + 3 login methods
- No password reset, third-party SSO, or account deletion in this feature
- Includes visual/theming consistency for login/register UX with digital museum style

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] Architecture split preserved (backend and frontend responsibilities are not mixed)
- [x] Backend changes target Go 1.23 compatibility
- [x] Frontend changes target React 18+ with TypeScript typing
- [x] Required lint/type/test checks are identified for changed modules
- [x] Work is scoped to a newly created branch; no direct commits to `main`/`master`

**Post-Design Re-check**: Pass. Design artifacts keep auth domain logic in backend modules, constrain frontend to interaction and themed presentation, and define explicit backend/frontend validation commands required by constitution quality gates.

## Project Structure

### Documentation (this feature)

```text
specs/004-register-login-auth/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── auth-api.contract.yaml
└── tasks.md             # created later by /speckit-tasks
```

### Source Code (repository root)

```text
backend/
├── cmd/server/main.go
├── internal/
│   ├── domain/
│   │   └── auth/
│   ├── repository/
│   │   ├── migrations/
│   │   ├── mysql_*.go
│   │   └── redis_*.go
│   ├── service/
│   │   └── auth/
│   └── transport/http/
│       ├── handlers/
│       ├── middleware/
│       └── router.go
└── tests/
    ├── contract/
    └── integration/

frontend/
├── src/
│   ├── pages/
│   ├── features/
│   │   └── auth/
│   ├── components/
│   └── services/
└── tests/
    └── integration/
```

**Structure Decision**: Continue with the existing split web-app layout. Introduce a dedicated auth feature slice in both backend and frontend without altering unrelated showcase modules, and keep contract/integration test directories consistent with current repository conventions.

## Complexity Tracking

No constitution violations identified; no complexity exemptions required.

## Implementation Notes

- Active planning feature: `004-register-login-auth`
- Planning artifacts generated before `/speckit-tasks`
