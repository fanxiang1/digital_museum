# Quickstart Validation: Redis + MySQL Storage Migration

This guide validates end-to-end behavior after migrating storage to MySQL (persistence) and Redis (cache).

## 1. Prerequisites

- Go 1.23 runtime available for backend
- Node.js toolchain available for frontend regression checks
- Reachable MySQL instance for metadata persistence
- Reachable Redis instance for cache layer
- Existing object storage configuration for media assets

## 2. Environment Setup

1. Configure backend environment values:
   - `DB_DSN` for MySQL
   - Redis connection settings (host/port/password/database, per project config conventions)
   - Existing owner token and object storage settings
2. Start MySQL and Redis services.
3. Apply migration baseline from `backend/internal/repository/migrations/`.
4. Start backend service.
5. Start frontend service (for compatibility checks).
6. Confirm contract file exists at `specs/002-redis-mysql-storage/contracts/storage-migration.openapi.yaml`.

## 3. Validation Scenarios

### Scenario A: Cache miss -> persistence fallback -> cache warm

1. Clear Redis keys for one target `siteId`.
2. Request `GET /api/public/showcase?siteId=<siteId>`.
3. Repeat the same request several times.

**Expected outcome**:
- First request succeeds from persistence (miss/fallback path).
- Subsequent requests return equivalent payload and are served from cache path where available.

### Scenario B: Owner write invalidates affected cache keys

1. Prime cache by calling the public listing endpoint.
2. As owner, update or publish one material.
3. Call public listing again.

**Expected outcome**:
- Response includes latest persisted material state.
- No stale published/draft visibility appears after write.

### Scenario C: Cache unavailable degradation

1. Temporarily disable Redis connectivity.
2. Execute public and owner read flows.

**Expected outcome**:
- Read requests still succeed from MySQL for valid data.
- Service reports fallback events; no contract-breaking response shape changes.

### Scenario D: Persistence guarantees

1. Perform owner create/update/publish operations.
2. Restart backend process.
3. Re-run owner/public read flows.

**Expected outcome**:
- Latest committed data remains available after restart.
- Behavior matches pre-migration API semantics.

### Scenario E: Success-criteria sampling and baseline artifacts

1. Run SC-001, SC-002, and SC-003 sampling suites from backend integration tests.
2. Record pass/fail outcomes and sample sizes in release evidence.
3. Update `specs/002-redis-mysql-storage/release-validation.md` with SC-004 baseline and post-release counters.

**Expected outcome**:
- Sampling suites execute with defined minimum sample sizes.
- SC-004 baseline comparison fields are prepared for release and post-release review.

## 4. Verification Commands

- Backend full suite: run `go test ./...` in `backend/`
- Frontend regression suite: run lint/type/test scripts in `frontend/`
- Optional focused storage regression: run integration tests covering cache hit/miss/fallback/invalidation paths
- SC sampling suites:
  - `go test ./tests/integration -run TestSC001ReadSamplingProcedure`
  - `go test ./tests/integration -run TestSC002WriteDurabilitySamplingProcedure`
  - `go test ./tests/integration -run TestSC003FallbackSamplingProcedure`

## 5. Exit Criteria

- Cache hit ratio and fallback metrics can be observed in logs/metrics output.
- Public/owner contract tests remain passing with unchanged response shapes.
- No draft data is exposed in public listing due to cache staleness.
- Persistence behavior remains correct across process restart and cache outages.

## 6. Implementation Validation Log (2026-06-13)

- Backend test suite: PASS (`go test ./...` under `backend/`)
- Frontend quality suite: PASS (`npm run lint`, `npm run typecheck`, `npm run test` under `frontend/`)
- SC sampling suites: PASS (`TestSC001ReadSamplingProcedure`, `TestSC002WriteDurabilitySamplingProcedure`, `TestSC003FallbackSamplingProcedure`)
