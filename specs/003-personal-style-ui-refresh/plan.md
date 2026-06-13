# Implementation Plan: Personal Style UI Refresh

**Branch**: `[003-personal-style-ui-refresh]` | **Date**: 2026-06-13 | **Spec**: [`specs/003-personal-style-ui-refresh/spec.md`](./spec.md)

**Input**: Feature specification from `specs/003-personal-style-ui-refresh/spec.md`

**Branch Rule**: Create a new branch for this requirement before implementation.
Direct commits to `main`/`master` are prohibited.

## Summary

Refresh the personal style page into a stable page shell that always renders navigation + content frame, even with no materials. Introduce a responsive navigation pattern (desktop left rail, small-screen top entry), keep current API contracts unchanged, and add owner-only empty-state CTA behavior to support future tab expansion.

## Technical Context

**Language/Version**: Backend Go 1.23 (unchanged APIs), Frontend TypeScript with React 18+

**Primary Dependencies**:
- Frontend runtime/build: Vite + React + TypeScript
- Existing data access helper: `frontend/src/services/apiClient.ts`
- Existing personal-style feature modules and CSS under `frontend/src/features/personal-style/`
- Backend public/owner showcase endpoints remain reused as-is

**Storage**: Existing MySQL + Redis storage model from prior feature remains unchanged for this UI-focused scope

**Testing**:
- Frontend: `npm run lint`, `npm run typecheck`, `npm run test`
- Targeted integration checks: personal-style visitor, responsive layout, visual consistency
- Backend regression smoke: `go test ./...` (contract compatibility confidence)

**Target Platform**: Modern web browsers (desktop + small-screen responsive behavior)

**Project Type**: Split web application (Go backend + React frontend)

**Performance Goals**:
- No blank-page rendering in no-data state (SC-001)
- Navigation active-state recognition within 5 seconds for >=90% participants (SC-002)
- Layout defects between data/no-data states reduced by >=80% vs baseline (SC-003)

**Constraints**:
- Keep existing API behavior and request/response shapes stable
- Owner-only CTA in empty state must not leak to non-owner visitors
- Maintain expansion-ready tab structure without over-engineering full multi-tab business logic now

**Scale/Scope**:
- Current functional tab count in this release: 1 (`personal-style`)
- Layout architecture must support adding tabs in future releases
- Changes concentrated in frontend page composition/navigation/state presentation layers

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] Architecture split preserved (backend and frontend responsibilities are not mixed)
- [x] Backend changes target Go 1.23 compatibility
- [x] Frontend changes target React 18+ with TypeScript typing
- [x] Required lint/type/test checks are identified for changed modules
- [x] Work is scoped to a newly created branch; no direct commits to `main`/`master`

**Post-Design Re-check**: Pass. Design artifacts keep storage/API untouched, scope UI logic to frontend modules, and define explicit validation commands aligned with constitution gates.

## Project Structure

### Documentation (this feature)

```text
specs/003-personal-style-ui-refresh/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── personal-style-page.contract.yaml
└── tasks.md             # created later by /speckit-tasks
```

### Source Code (repository root)

```text
frontend/
├── src/
│   ├── pages/
│   │   └── PersonalStylePage.tsx
│   ├── components/navigation/
│   │   └── ProfileTabs.tsx
│   ├── features/personal-style/
│   │   ├── public/
│   │   ├── owner/
│   │   └── auth/
│   └── services/
└── tests/integration/

backend/
├── internal/transport/http/
└── tests/contract/
```

**Structure Decision**: Keep existing split architecture. Implement all new behavior in frontend page/navigation/state modules, while relying on unchanged backend contracts and keeping backend tests as regression verification only.

## Complexity Tracking

No constitution violations identified; no complexity exemptions required.

## Implementation Notes

- Active feature branch: `003-personal-style-ui-refresh`
- Planning artifacts generated before `/speckit-tasks`
- SC-003 baseline comparison is tracked in `quickstart.md` with evidence updates during implementation closure.
- End-to-end quickstart validation scenarios A-D were executed and recorded in `quickstart.md` implementation log.
