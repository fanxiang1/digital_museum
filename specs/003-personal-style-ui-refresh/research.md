# Phase 0 Research: Personal Style UI Refresh

## Decision 1: Use a stable page-shell layout for both data and no-data states

- **Decision**: Render the same high-level structure (navigation region + content region) regardless of content availability.
- **Rationale**: Prevents blank-page perception, keeps navigation discoverable, and reduces layout shift between states.
- **Alternatives considered**:
  - Render only content message when empty: rejected because orientation and future-tab affordance are lost.
  - Separate pages for empty/ready: rejected due to duplicate layout logic and higher regression risk.

## Decision 2: Apply role-aware empty-state CTA policy

- **Decision**: Show empty-state explanation to all users, but show "go create personal style" CTA only for owner users.
- **Rationale**: Aligns with clarified requirement while preventing unauthorized action prompts for visitors.
- **Alternatives considered**:
  - CTA for all users: rejected due to permission confusion.
  - No CTA at all: rejected because owner task completion flow becomes unclear.

## Decision 3: Adopt responsive navigation variants with one shared tab model

- **Decision**: Desktop uses left rail navigation; small screens use collapsed or top-entry navigation, both driven by the same tab definitions and active-state semantics.
- **Rationale**: Preserves information architecture consistency and supports expansion without duplicating state logic.
- **Alternatives considered**:
  - Force left rail on all devices: rejected for poor small-screen usability.
  - Hide navigation when only one tab exists: rejected because it delays expansion readiness and weakens orientation.

## Decision 4: Keep API contracts unchanged for this feature

- **Decision**: Reuse existing public/owner showcase endpoints and response structures; implement the refresh purely in presentation/state layers.
- **Rationale**: The feature target is UI clarity and no-data behavior, not domain workflow or storage semantics.
- **Alternatives considered**:
  - Add new API payload fields for UI state: rejected as unnecessary coupling.
  - Introduce versioned endpoints: rejected as scope inflation with no user-value gain.

## Decision 5: Validate with UI-centric integration tests plus backend regression smoke

- **Decision**: Use frontend integration tests for empty-state rendering, responsive nav behavior, and active-tab semantics; keep backend `go test` as compatibility safety net.
- **Rationale**: Highest risk is user-facing UI behavior regression, while backend behavior is intentionally unchanged.
- **Alternatives considered**:
  - Manual QA only: rejected due to repeatability and regression coverage gaps.
  - Backend-heavy tests for UI contract: rejected since no backend contract change is planned.
