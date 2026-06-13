package auth

import "context"

type AccountRepository interface {
	CreateAccount(ctx context.Context, account UserAccount) (UserAccount, error)
	UpdateAccount(ctx context.Context, account UserAccount) (UserAccount, error)
	GetAccountByUsername(ctx context.Context, username string) (UserAccount, error)
	GetAccountByID(ctx context.Context, id string) (UserAccount, error)
	BindContact(ctx context.Context, binding UserContactBinding) (UserContactBinding, error)
	ListContactsByAccountID(ctx context.Context, accountID string) ([]UserContactBinding, error)
	GetContact(ctx context.Context, channel Channel, contactValue string) (UserContactBinding, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, session AuthSession) (AuthSession, error)
	GetSession(ctx context.Context, token string) (AuthSession, error)
}

type ChallengeStore interface {
	SaveChallenge(ctx context.Context, challenge VerificationChallenge) error
	GetChallenge(ctx context.Context, challengeID string) (VerificationChallenge, error)
	ConsumeChallenge(ctx context.Context, challengeID string) error
}

type LockoutStore interface {
	GetGuard(ctx context.Context, accountID string) (PasswordLoginGuard, error)
	SaveGuard(ctx context.Context, guard PasswordLoginGuard) error
	ClearGuard(ctx context.Context, accountID string) error
}
