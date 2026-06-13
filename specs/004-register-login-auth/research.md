# Phase 0 Research: Register & Multi-Method Login

## Decision 1: Channel verification must happen before account creation

- **Decision**: Require successful OTP verification on the selected registration channel (mobile or email) before persisting a new user account.
- **Rationale**: Matches clarified requirement, reduces fake/throwaway account creation, and ensures login identifiers are truly controlled by the registrant.
- **Alternatives considered**:
  - Create account first and mark unverified: rejected because it creates inconsistent account states and higher abuse risk.
  - Require verification only for one channel type: rejected because behavior divergence adds user confusion and validation complexity.

## Decision 2: Use a unified account identity that can bind both mobile and email

- **Decision**: Model one user account with optional dual contact bindings; require at least one bound contact at all times.
- **Rationale**: Prevents account fragmentation and allows future account-recovery and method-switch flows without duplicating identities.
- **Alternatives considered**:
  - Separate account per contact channel: rejected due to duplicate profiles and difficult merge semantics.
  - Single-channel-only account forever: rejected because it blocks later contact enrichment and flexibility.

## Decision 3: Apply short lockout on repeated password failures

- **Decision**: Introduce account-scoped temporary lockout for username+password login after a configured consecutive-failure threshold, with 15-minute lock duration from clarifications.
- **Rationale**: Mitigates password brute-force attempts while preserving account recoverability through cooldown.
- **Alternatives considered**:
  - No lockout: rejected for weak abuse protection.
  - CAPTCHA-only fallback: rejected because it increases UX complexity and is outside current scope.

## Decision 4: Keep verification challenges in Redis and account records in MySQL

- **Decision**: Persist long-lived account identity and credential metadata in MySQL; store OTP challenges, resend cooldown state, and lockout counters/windows in Redis.
- **Rationale**: Aligns TTL-heavy ephemeral data with Redis strengths and preserves durable user records in relational storage.
- **Alternatives considered**:
  - Store everything in MySQL: rejected because OTP TTL cleanup and high-frequency updates are less efficient.
  - Store everything in Redis: rejected because durable identity data requires stronger relational persistence guarantees.

## Decision 5: Expose explicit auth API contracts for three login modes plus registration

- **Decision**: Define backend contracts for registration, password login, OTP request, OTP login, and current-session introspection/logout boundaries needed by frontend UX.
- **Rationale**: Contract-first planning reduces integration mismatch between frontend and backend and supports contract test design.
- **Alternatives considered**:
  - Implicit contract through handler code only: rejected because it increases alignment risk during implementation.
  - Single overloaded endpoint for all modes: rejected due to ambiguous validation/error behavior.

## Decision 6: Preserve museum-themed UX in frontend scope without coupling style into backend

- **Decision**: Keep theme-consistent page composition, visual language, and interaction states in frontend auth feature modules only.
- **Rationale**: Preserves architecture split and allows independent evolution of backend auth domain logic.
- **Alternatives considered**:
  - Backend-driven presentation hints: rejected as cross-layer coupling.
  - Generic unthemed auth screens: rejected because it misses explicit product requirement for digital museum coherence.

