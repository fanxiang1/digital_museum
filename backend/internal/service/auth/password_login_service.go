package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "digital_museum/backend/internal/domain/auth"
)

type PasswordLoginInput struct {
	Username string
	Password string
}

type PasswordLoginResult struct {
	AccountID string `json:"accountId"`
	Session   string `json:"session"`
}

type CodeLoginInput struct {
	Channel          domain.Channel
	ContactValue     string
	ChallengeID      string
	VerificationCode string
}

type CodeLoginResult struct {
	AccountID string `json:"accountId"`
	Session   string `json:"session"`
}

func (s *Service) LoginWithPassword(ctx context.Context, in PasswordLoginInput) (PasswordLoginResult, error) {
	username := NormalizeUsername(in.Username)
	account, err := s.accounts.GetAccountByUsername(ctx, username)
	if err != nil {
		return PasswordLoginResult{}, errors.New("invalid credentials")
	}
	guard, err := s.lockouts.GetGuard(ctx, account.ID)
	if err == nil && guard.LockedUntil != nil && guard.LockedUntil.After(time.Now().UTC()) {
		return PasswordLoginResult{}, errors.New("password locked temp")
	}
	if hashValue(strings.TrimSpace(in.Password)) != account.PasswordHash {
		now := time.Now().UTC()
		if err != nil {
			guard = domain.PasswordLoginGuard{AccountID: account.ID}
		}
		guard.FailedAttempts++
		guard.LastFailedAt = &now
		if guard.FailedAttempts >= maxPasswordFailures {
			lockedUntil := now.Add(lockoutDuration)
			guard.LockedUntil = &lockedUntil
		}
		_ = s.lockouts.SaveGuard(ctx, guard)
		if guard.LockedUntil != nil && guard.LockedUntil.After(now) {
			return PasswordLoginResult{}, errors.New("password locked temp")
		}
		return PasswordLoginResult{}, errors.New("invalid credentials")
	}

	_ = s.lockouts.ClearGuard(ctx, account.ID)
	session, err := s.createSession(ctx, account)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	return PasswordLoginResult{AccountID: account.ID, Session: session.TokenValue}, nil
}

func (s *Service) LoginWithCode(ctx context.Context, in CodeLoginInput) (CodeLoginResult, error) {
	if err := validateChannel(in.Channel); err != nil {
		return CodeLoginResult{}, err
	}
	normalizedContact := normalizeContact(in.Channel, in.ContactValue)
	if _, err := s.verifyChallenge(ctx, in.ChallengeID, domain.PurposeLogin, in.Channel, normalizedContact, in.VerificationCode); err != nil {
		return CodeLoginResult{}, err
	}
	binding, err := s.accounts.GetContact(ctx, in.Channel, normalizedContact)
	if err != nil {
		return CodeLoginResult{}, errors.New("account not found")
	}
	account, err := s.accounts.GetAccountByID(ctx, binding.AccountID)
	if err != nil {
		return CodeLoginResult{}, errors.New("account not found")
	}
	session, err := s.createSession(ctx, account)
	if err != nil {
		return CodeLoginResult{}, err
	}
	return CodeLoginResult{AccountID: account.ID, Session: session.TokenValue}, nil
}
