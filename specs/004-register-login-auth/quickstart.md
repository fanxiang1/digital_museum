# Quickstart Validation: Register & Multi-Method Login

This guide validates the registration and login feature end-to-end, including channel verification, password lockout, and themed auth page behavior.

## 1. Prerequisites

- Go 1.23 installed for backend checks
- Node.js toolchain available for frontend commands
- MySQL and Redis available for local/development execution
- Test-capable email and mobile channels (or approved mock/stub providers in non-prod environment)

## 2. Setup

1. Start infrastructure dependencies (MySQL + Redis).
2. Configure backend env for DB/cache and auth-code delivery settings.
3. Run backend service from `backend/`.
4. Configure frontend `VITE_API_BASE_URL` to backend address.
5. Start frontend from `frontend/`.
6. Confirm contract reference exists at `specs/004-register-login-auth/contracts/auth-api.contract.yaml`.

## 3. Validation Scenarios

### Scenario A: Mobile registration with pre-create verification

1. Request registration verification code for a new mobile number.
2. Submit registration with username, password, challenge, and code.

**Expected**:
- Account is created only after valid code verification.
- User becomes authenticated immediately after successful registration.
- Frontend redirects to authenticated home entry.

### Scenario B: Email registration path parity

1. Repeat Scenario A using email channel.

**Expected**:
- Same validation and outcome semantics as mobile registration.
- No channel-specific behavior drift except contact format rules.

### Scenario C: Default password login and lockout

1. Open login page and verify default method is username+password.
2. Attempt repeated wrong password submissions until lock threshold is reached.
3. Attempt login during lock window.

**Expected**:
- Password login is blocked during lock window with clear remaining-time feedback.
- Correct password works again after lock window expires.

### Scenario D: Email/SMS code login

1. Switch login method to email code, then to mobile code.
2. Request and use valid code for each method.

**Expected**:
- Both code-login methods succeed with valid challenges.
- Expired/invalid codes are rejected with clear feedback.
- Resend attempts before 60 seconds are rate-limited.

### Scenario E: Theme and responsive UX checks

1. Navigate between register and login views on desktop and small screens.

**Expected**:
- Visual language remains aligned with digital museum style.
- Form switching behavior remains stable without field corruption.
- Accessibility/responsive behavior supports task completion across common viewports.

## 4. Verification Commands

- Backend tests: run `go test ./...` in `backend/`
- Frontend lint: run `npm run lint` in `frontend/`
- Frontend type-check: run `npm run typecheck` in `frontend/`
- Frontend tests: run `npm run test` in `frontend/`

## 5. Exit Criteria

- Registration succeeds only with verified selected channel.
- All three login methods are functional with expected failure handling.
- Password lockout and code resend cooldown behave per contract.
- Registration auto-login and redirect behavior is confirmed.
- Theme consistency and responsive usability expectations are met.

## 6. Validation Record

- 2026-06-13: `backend` ran `go test ./...` successfully (contract + integration tests passed).
- 2026-06-13: `frontend` ran `npm run lint`, `npm run typecheck`, `npm run test` successfully (all integration tests passed).

