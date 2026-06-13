package auth

import "time"

type Channel string
type ChallengePurpose string
type AccountStatus string
type SessionStatus string

const (
	ChannelEmail  Channel = "email"
	ChannelMobile Channel = "mobile"

	PurposeRegister ChallengePurpose = "register"
	PurposeLogin    ChallengePurpose = "login"

	AccountStatusActive     AccountStatus = "active"
	AccountStatusLockedTemp AccountStatus = "locked-temp"

	SessionStatusActive  SessionStatus = "active"
	SessionStatusRevoked SessionStatus = "revoked"
	SessionStatusExpired SessionStatus = "expired"
)

type UserAccount struct {
	ID                string
	Username          string
	PasswordHash      string
	PasswordUpdatedAt time.Time
	Status            AccountStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UserContactBinding struct {
	AccountID    string
	Channel      Channel
	ContactValue string
	VerifiedAt   time.Time
	IsPrimary    bool
}

type VerificationChallenge struct {
	ChallengeID      string
	Purpose          ChallengePurpose
	Channel          Channel
	ContactValue     string
	CodeDigest       string
	IssuedAt         time.Time
	ExpiresAt        time.Time
	ResendAllowedAt  time.Time
	ConsumedAt       *time.Time
	LastIssuedRawOTP string
}

type PasswordLoginGuard struct {
	AccountID      string
	FailedAttempts int
	LastFailedAt   *time.Time
	LockedUntil    *time.Time
}

type AuthSession struct {
	SessionID  string
	AccountID  string
	IssuedAt   time.Time
	ExpiresAt  time.Time
	Status     SessionStatus
	TokenValue string
}
