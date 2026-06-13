# Feature Specification: Storage Tier Split

**Feature Branch**: `[002-redis-mysql-storage]`

**Created**: 2026-06-13

**Status**: Draft

**Input**: User description: "将本项目的数据存储改为redis+mysql，redis用来做缓存，mysql用来持久化数据"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Stable Public Read Experience (Priority: P1)

As a visitor, I can view personal profile and showcase content with consistent and fast load behavior even when request volume increases.

**Why this priority**: Public read experience is the primary user-facing value of this project; performance and availability regressions directly impact all visitors.

**Independent Test**: Generate repeated read requests for the same profile/showcase data and verify response stability and data correctness under normal and burst traffic.

**Acceptance Scenarios**:

1. **Given** published profile data exists, **When** a visitor repeatedly opens the same page, **Then** the system returns identical content without visible degradation.
2. **Given** multiple visitors request the same content in a short window, **When** the system serves those requests, **Then** response quality remains consistent and no data corruption is observed.

---

### User Story 2 - Authoritative Data Persistence for Owner Updates (Priority: P2)

As the site owner, when I create or update profile/showcase data, my changes are durably stored and later reads reflect the latest published state according to publish workflow rules.

**Why this priority**: Owner content management must remain trustworthy; any data-loss or stale-state issue breaks core business confidence.

**Independent Test**: Perform create/update/publish actions, restart dependent services, then verify data still exists and read paths return the expected latest published data.

**Acceptance Scenarios**:

1. **Given** the owner updates profile/showcase content, **When** the save operation succeeds, **Then** the updated content remains available after service restarts.
2. **Given** draft content is not yet published, **When** public visitors read the page, **Then** only the last published content is visible.

---

### User Story 3 - Graceful Read Fallback During Cache Issues (Priority: P3)

As an operator, I need read traffic to continue with correct data when the high-speed cache layer is unavailable or has missing entries.

**Why this priority**: Fault tolerance reduces outage impact and preserves user trust during partial infrastructure failures.

**Independent Test**: Simulate cache miss and cache-layer unavailability; verify reads still succeed from persistent data source and system recovers without manual data repair.

**Acceptance Scenarios**:

1. **Given** cached data is missing, **When** a visitor requests content, **Then** the system serves data from persistent storage and restores cache for subsequent reads.
2. **Given** cache service is temporarily unavailable, **When** visitors request content, **Then** reads continue from persistent storage with correct results.

---

### Edge Cases

- What happens when a write succeeds in persistent storage but cache refresh fails?
- How does the system handle cache entries that become stale after publish/unpublish operations?
- What happens when persistent storage is temporarily unavailable during owner save operations?
- How does the system prevent returning draft data to public users through cached reads?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST separate read acceleration storage from authoritative persistent storage.
- **FR-002**: System MUST treat persistent storage as the source of truth for all owner write operations.
- **FR-003**: System MUST serve repeat read requests through the acceleration layer when valid cached data exists.
- **FR-004**: System MUST fall back to persistent storage when cached data is missing, invalid, or unavailable.
- **FR-005**: System MUST synchronize or invalidate related cached data after create, update, publish, and unpublish operations.
- **FR-006**: System MUST ensure draft workflow visibility rules remain unchanged after storage architecture migration.
- **FR-007**: System MUST provide observable signals for cache hit ratio, fallback events, and storage-layer errors.
- **FR-008**: System MUST preserve existing externally visible API behavior for callers that rely on current contracts.

### Key Entities *(include if feature involves data)*

- **Profile Content**: Owner-managed profile data and published display fields served to visitors.
- **Showcase Material**: Owner-managed personal style items (text/media metadata) with draft and published state.
- **Cache Record**: Short-lived read model keyed by public-facing query patterns for fast retrieval.
- **Persistence Record**: Durable canonical record used for writes, recovery, and consistency checks.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For repeat public reads of identical content, at least 80% of requests are served by the acceleration layer during normal operation, measured over a minimum sample of 1,000 public-read requests per validation run.
- **SC-002**: 99% of successful owner save actions remain retrievable after service restart and operational recovery checks, measured over at least 300 owner write-read verification cycles.
- **SC-003**: In cache-miss scenarios, 95% of read requests still return correct content without manual intervention, measured over at least 500 forced cache-miss or cache-unavailable requests.
- **SC-004**: Public data visibility defects (including draft leakage) in the 14 days after release do not exceed the pre-migration baseline defect count measured over the 14 days before release.

### Measurement Baseline Definition

- The pre-migration baseline window for SC-004 is the 14-day period immediately before production rollout of this feature.
- The post-migration comparison window for SC-004 is the first 14 days immediately after production rollout.
- A visibility defect means any confirmed case where unpublished draft content is shown in public responses or public pages.
- Validation records for SC-001 to SC-004 must be captured in release verification artifacts so pass/fail decisions are reproducible.

## Assumptions

- The existing profile/showcase domain model and publish workflow remain in scope without redesign.
- Existing external API contracts and consumer integrations must remain backward compatible.
- Operational environment supports adding and monitoring a dedicated read-acceleration layer and a dedicated persistent layer.
- Current authentication/authorization behavior remains unchanged; only storage behavior is adjusted.

## Constitution Alignment *(mandatory)*

- **Backend Impact**: Backend repository, storage access, and runtime configuration modules are impacted; all changes remain compatible with Go 1.23.
- **Frontend Impact**: No mandatory UI workflow changes; frontend continues with React 18+ and TypeScript and consumes stable contracts.
- **Quality Gates**: `go test` for affected backend packages; API integration tests for read/write/fallback paths; frontend type-check and regression checks against unchanged contracts.
- **Branch Strategy**: Feature MUST use a newly created branch; direct commits to `main`/`master` are prohibited.
