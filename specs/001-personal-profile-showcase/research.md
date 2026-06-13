# Phase 0 Research: Personal Profile Showcase Site

## Decision 1: Split frontend/backend with API contract boundary

- **Decision**: Implement as separate backend and frontend modules with contract-first endpoint definitions.
- **Rationale**: Matches constitution architecture split, allows independent testing and reduces coupling during iteration.
- **Alternatives considered**:
  - Monolithic server-rendered app: rejected due to weaker frontend/backend ownership boundaries.
  - Frontend-only static approach: rejected because owner media management and lifecycle require backend workflows.

## Decision 2: Material lifecycle uses draft and published states

- **Decision**: Every new or edited material is persisted in draft and becomes public only after explicit publish action.
- **Rationale**: Aligns with clarified requirement and prevents accidental public exposure.
- **Alternatives considered**:
  - Save-and-immediate-publish: rejected because it conflicts with clarified workflow.
  - Scheduled publishing: rejected for v1 complexity.

## Decision 3: Owner-only management authorization

- **Decision**: Restrict create/edit/reorder/publish/delete actions to a single site-owner role; visitors are read-only.
- **Rationale**: Reduces security surface and aligns with v1 scope.
- **Alternatives considered**:
  - Multi-collaborator roles: rejected as out-of-scope for initial release.
  - Public submission + moderation: rejected due to higher abuse and moderation complexity.

## Decision 4: Media limits are hard validation gates

- **Decision**: Enforce fixed constraints at validation boundary (photo <= 20MB, video duration < 5 minutes); reject invalid uploads with explicit reason.
- **Rationale**: Keeps performance predictable and avoids expensive processing paths in v1.
- **Alternatives considered**:
  - No explicit limit: rejected due to unstable operational behavior.
  - Auto-compress oversized media: rejected for initial complexity and unpredictable quality outcomes.

## Decision 5: Metadata in relational storage, binaries in object storage

- **Decision**: Store material metadata/state/order in relational storage and media files in object storage.
- **Rationale**: Provides durable metadata queries and efficient binary handling with clear separation.
- **Alternatives considered**:
  - Filesystem-only storage: rejected due to weak metadata querying and portability.
  - Store binary in relational DB: rejected due to poor scaling/cost profile for media payloads.

## Decision 6: Validation strategy with layered automated checks

- **Decision**: Use backend unit/integration tests, frontend type/unit tests, and end-to-end journey checks for owner and visitor flows.
- **Rationale**: Satisfies constitution quality gates and verifies lifecycle + UX expectations end-to-end.
- **Alternatives considered**:
  - Unit tests only: rejected because draft/publish and permissions need integration confidence.
  - Manual-only QA: rejected due to low repeatability and regression risk.

## Implementation Notes (2026-06-13)

- Completed split backend/frontend scaffolding with Go 1.23 and TypeScript-compatible frontend structure.
- Implemented owner-only management paths for create/update/delete/publish/unpublish and public published-list path.
- Added migration baseline for profile/material/media tables and in-memory repository implementation for executable development flow.
- Validated key requirements through backend contract/integration tests and frontend quality script execution.
- Synced API contract with implemented endpoints, including published-only public listing behavior and owner media upload workflow.
