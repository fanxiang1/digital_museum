package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	domain "digital_museum/backend/internal/domain/auth"
)

const (
	challengeTTL        = 5 * time.Minute
	challengeCooldown   = 60 * time.Second
	lockoutDuration     = 15 * time.Minute
	maxPasswordFailures = 5
	sessionDuration     = 24 * time.Hour
	defaultRedirectTo   = "/"
)

type Service struct {
	accounts   domain.AccountRepository
	sessions   domain.SessionRepository
	challenges domain.ChallengeStore
	lockouts   domain.LockoutStore
}

func NewService(
	accounts domain.AccountRepository,
	sessions domain.SessionRepository,
	challenges domain.ChallengeStore,
	lockouts domain.LockoutStore,
) *Service {
	return &Service{
		accounts:   accounts,
		sessions:   sessions,
		challenges: challenges,
		lockouts:   lockouts,
	}
}

func hashValue(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d_%04d", prefix, time.Now().UTC().UnixNano(), rand.Intn(10000))
}

func normalizeContact(channel domain.Channel, value string) string {
	switch channel {
	case domain.ChannelEmail:
		return NormalizeEmail(value)
	case domain.ChannelMobile:
		return NormalizeMobile(value)
	default:
		return strings.TrimSpace(value)
	}
}

func validateChannel(channel domain.Channel) error {
	if channel != domain.ChannelEmail && channel != domain.ChannelMobile {
		return errors.New("invalid channel")
	}
	return nil
}

func (s *Service) createSession(ctx context.Context, account domain.UserAccount) (domain.AuthSession, error) {
	now := time.Now().UTC()
	session := domain.AuthSession{
		SessionID:  generateID("sess"),
		AccountID:  account.ID,
		IssuedAt:   now,
		ExpiresAt:  now.Add(sessionDuration),
		Status:     domain.SessionStatusActive,
		TokenValue: generateID("token"),
	}
	return s.sessions.CreateSession(ctx, session)
}

func (s *Service) ResolveSession(ctx context.Context, token string) (domain.AuthSession, domain.UserAccount, error) {
	session, err := s.sessions.GetSession(ctx, token)
	if err != nil {
		return domain.AuthSession{}, domain.UserAccount{}, err
	}
	if session.Status != domain.SessionStatusActive || session.ExpiresAt.Before(time.Now().UTC()) {
		return domain.AuthSession{}, domain.UserAccount{}, errors.New("session expired")
	}
	account, err := s.accounts.GetAccountByID(ctx, session.AccountID)
	if err != nil {
		return domain.AuthSession{}, domain.UserAccount{}, err
	}
	return session, account, nil
}
