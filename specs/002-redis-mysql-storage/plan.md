# Implementation Plan: Redis + MySQL Storage Migration

**Branch**: `[002-redis-mysql-storage]` | **Date**: 2026-06-13 | **Spec**: [`specs/002-redis-mysql-storage/spec.md`](./spec.md)

**Input**: Feature specification from `specs/002-redis-mysql-storage/spec.md`

**Branch Rule**: Create a new branch for this requirement before implementation.
Direct commits to `main`/`master` are prohibited.

## Summary

Migrate showcase storage from the current in-memory repository to a two-tier model where MySQL is the authoritative persistence layer and Redis is the read cache. Keep owner/public API behavior backward-compatible while adding cache-aside read paths, write-through persistence to MySQL with cache invalidation/refresh, and observability for hit ratio and fallback events.

## Technical Context

**Language/Version**: Backend Go 1.23; Frontend React 18+ with TypeScript (no mandatory feature-level UI redesign)

**Primary Dependencies**:
- Backend HTTP stack: Go stdlib `net/http` with existing handler/service layering
- MySQL access: `database/sql` + MySQL driver (`go-sql-driver/mysql`)
- Redis access: Go Redis client (`github.com/redis/go-redis/v9`)
- Existing media/object-storage abstractions remain in use for file binaries

**Storage**:
- Persistent store: MySQL for profile/material/media metadata and authoritative reads/writes
- Cache store: Redis for public and owner read-model acceleration with TTL + explicit invalidation
- Object storage remains for media binary payloads (unchanged)

**Testing**:
- Backend: `go test ./...` for unit, contract, integration
- Backend integration additions: cache-hit path, cache-miss fallback, cache-unavailable fallback, cache-invalidation-after-write
- Frontend: lint/type/test regressions to verify unchanged API usage

**Target Platform**: Linux-based backend runtime and modern web browsers for frontend consumption

**Project Type**: Split web application (Go backend service + React frontend)

**Performance Goals**:
- >=80% cache hit ratio on repeated public read traffic for hot content
- No visible latency regression for public reads compared to in-memory baseline
- Fallback read path succeeds for >=95% requests during cache-miss/unavailable scenarios

**Constraints**:
- Public API behavior and payload contract must remain backward-compatible
- Draft/published visibility rules must remain unchanged
- Cache must never become an authoritative source for owner writes
- Branch-based workflow and constitution quality gates are mandatory

**Scale/Scope**:
- Single owner site in v1 scope
- Hundreds of materials, read-heavy access pattern
- Migration focused on storage/repository/config/observability and corresponding tests

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] Architecture split preserved (backend and frontend responsibilities are not mixed)
- [x] Backend changes target Go 1.23 compatibility
- [x] Frontend changes target React 18+ with TypeScript typing
- [x] Required lint/type/test checks are identified for changed modules
- [x] Work is scoped to a newly created branch; no direct commits to `main`/`master`

**Post-Design Re-check**: Pass. Phase 1 artifacts keep API contracts stable, isolate storage concerns to backend modules, and define explicit quality gates for cache + persistence behaviors.

## Project Structure

### Documentation (this feature)

```text
specs/002-redis-mysql-storage/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── storage-migration.openapi.yaml
└── tasks.md             # created later by /speckit-tasks
```

### Source Code (repository root)

```text
backend/
├── cmd/
├── internal/
│   ├── config/
│   ├── domain/
│   ├── repository/
│   ├── service/
│   └── transport/http/
└── tests/
    ├── contract/
    └── integration/

frontend/
├── src/
└── tests/
```

**Structure Decision**: Keep existing split web architecture. Implement migration in backend repository/config layers and preserve frontend compatibility through unchanged API contracts.

## Complexity Tracking

No constitution violations identified; no complexity exemptions required.

## Implementation Notes

- Active feature branch: `002-redis-mysql-storage`
- Implementation kickoff: 2026-06-13
