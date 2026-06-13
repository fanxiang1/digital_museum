# Phase 0 Research: Redis + MySQL Storage Migration

## Decision 1: Use cache-aside read strategy with MySQL as source of truth

- **Decision**: Read flow uses Redis first, then falls back to MySQL on cache miss/unavailable, then repopulates cache asynchronously or inline depending on path safety.
- **Rationale**: Aligns with requirement that cache accelerates reads while persistence remains authoritative; supports graceful degradation.
- **Alternatives considered**:
  - Write-through cache as primary read source: rejected because it increases coupling and risk during cache outages.
  - Read-through via custom proxy layer: rejected as unnecessary complexity for current service size.

## Decision 2: Writes commit to MySQL first, then invalidate/refresh cache keys

- **Decision**: Owner create/update/publish/unpublish/delete operations persist to MySQL transactionally, then perform deterministic cache invalidation (and optional refresh) for affected read keys.
- **Rationale**: Prevents stale cache from acting as source of truth and ensures correctness under partial failures.
- **Alternatives considered**:
  - Cache-first write then DB sync: rejected due to data-loss and consistency risk.
  - Time-only TTL without invalidation: rejected due to stale published/draft visibility windows.

## Decision 3: Adopt explicit cache key namespace by site + audience + query intent

- **Decision**: Cache key format uses normalized segments such as `showcase:{siteId}:public:published` and `showcase:{siteId}:owner:all`.
- **Rationale**: Simplifies targeted invalidation and reduces accidental key collisions.
- **Alternatives considered**:
  - Ad-hoc key generation: rejected for operability and debugging difficulty.
  - Single monolithic key for all reads: rejected because it harms invalidation granularity.

## Decision 4: Store serialized read models in Redis with bounded TTL

- **Decision**: Cache entries store compact JSON read models and use bounded TTL (for example 1-10 minutes) plus active invalidation on writes.
- **Rationale**: TTL provides self-healing for missed invalidations while keeping payload handling simple.
- **Alternatives considered**:
  - No TTL (invalidate only): rejected due to risk of indefinitely stale entries on missed invalidation.
  - Hash-per-field storage model: rejected for unnecessary complexity versus current query patterns.

## Decision 5: Preserve existing API contract and avoid frontend migration requirements

- **Decision**: External endpoints, request/response shape, and owner/public semantics remain unchanged; storage migration is internal.
- **Rationale**: Reduces delivery risk and keeps frontend and integrator impact minimal.
- **Alternatives considered**:
  - Introduce versioned v2 API for storage migration: rejected because behavior contract does not need external change.
  - Add mandatory cache headers to client contract: rejected as non-essential for feature outcome.

## Decision 6: Add observability for hit ratio, fallback, and storage errors

- **Decision**: Emit structured counters and logs for cache hit/miss, cache fallback, MySQL query failures, and cache write/invalidation failures.
- **Rationale**: Required to validate SC-001/SC-003 and support operational diagnosis.
- **Alternatives considered**:
  - Log only errors: rejected because hit/miss baseline cannot be measured.
  - Full distributed tracing rollout in this feature: rejected as beyond current scope.

## Decision 7: Integration testing strategy uses controllable cache and persistence fixtures

- **Decision**: Extend integration tests to cover cache hit, cache miss to DB fallback, cache-unavailable fallback, and post-write invalidation coherence.
- **Rationale**: This migration’s primary risk is consistency and graceful degradation under partial dependency failure.
- **Alternatives considered**:
  - Unit tests only at repository layer: rejected because cross-layer behavior would remain unverified.
  - Manual verification only: rejected due to repeatability and regression risk.

## Outage-Mode Operational Notes

- During Redis unavailability, reads continue from persistence and emit fallback/error counters for diagnosis.
- Cache recovery does not require manual data repair; normal reads repopulate cache-aside entries.
- Write operations continue to use persistence as source of truth; cache invalidation failures are non-blocking but observable.
