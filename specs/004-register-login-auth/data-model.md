# Data Model: Register & Multi-Method Login

## Entity: UserAccount

Represents one unique user identity used across registration and all login methods.

### Fields
- `id` (string/uuid, required, immutable)
- `username` (string, required, unique, normalized)
- `passwordHash` (string, required)
- `passwordUpdatedAt` (datetime, required)
- `status` (enum: `active` | `locked-temp`, required)
- `createdAt` (datetime, required)
- `updatedAt` (datetime, required)

### Validation Rules
- `username` must be unique after normalization.
- `passwordHash` must never store plain text password.
- `status=locked-temp` only valid while lock window is active.

## Entity: UserContactBinding

Represents channel bindings attached to a user account.

### Fields
- `accountId` (string/uuid, required, foreign key -> `UserAccount.id`)
- `channel` (enum: `mobile` | `email`, required)
- `contactValue` (string, required, unique per channel, normalized)
- `verifiedAt` (datetime, required)
- `isPrimary` (boolean, optional)

### Validation Rules
- Each account must have at least one active binding.
- Same `contactValue` cannot be bound to different accounts in the same `channel`.
- Registration channel must be verified before binding is persisted.

## Entity: VerificationChallenge

Represents a one-time challenge for registration or OTP login.

### Fields
- `challengeId` (string, required, unique)
- `purpose` (enum: `register` | `login`, required)
- `channel` (enum: `mobile` | `email`, required)
- `contactValue` (string, required)
- `codeDigest` (string, required)
- `issuedAt` (datetime, required)
- `expiresAt` (datetime, required; fixed at issued + 5 minutes)
- `resendAllowedAt` (datetime, required; fixed at issued + 60 seconds)
- `consumedAt` (datetime, optional)

### Validation Rules
- Challenge cannot be consumed after `expiresAt`.
- Challenge cannot be reused after `consumedAt` is set.
- New challenge issuance must respect `resendAllowedAt`.

## Entity: PasswordLoginGuard

Tracks password-attempt state for temporary lockout behavior.

### Fields
- `accountId` (string/uuid, required)
- `failedAttempts` (integer, required, non-negative)
- `lastFailedAt` (datetime, optional)
- `lockedUntil` (datetime, optional)

### Validation Rules
- Password login is rejected when `lockedUntil` is in the future.
- Successful password login resets `failedAttempts` and clears `lockedUntil`.
- Consecutive failure threshold crossing sets `lockedUntil` to now + 15 minutes.

## Entity: AuthSession

Represents authenticated state after successful login or post-registration auto-login.

### Fields
- `sessionId` (string, required, unique)
- `accountId` (string/uuid, required, foreign key -> `UserAccount.id`)
- `issuedAt` (datetime, required)
- `expiresAt` (datetime, required)
- `status` (enum: `active` | `revoked` | `expired`, required)

### Validation Rules
- Only `active` sessions can authorize authenticated requests.
- Registration success creates an `active` session immediately (auto-login behavior).

## Relationships

- `UserAccount (1) -> (N) UserContactBinding`
- `UserAccount (1) -> (0..1) PasswordLoginGuard`
- `UserAccount (1) -> (N) AuthSession`
- `VerificationChallenge` references `contactValue` and may resolve to `UserContactBinding` during login flows.

## State Transitions

- Registration flow:
  - `challenge-issued -> challenge-verified -> account-created -> session-active`
- Password lock flow:
  - `active -> failed-attempts-incremented -> locked-temp -> active` (after cooldown or successful later login)
- OTP login flow:
  - `challenge-issued -> challenge-verified -> session-active`

