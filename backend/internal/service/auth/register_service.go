package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "digital_museum/backend/internal/domain/auth"
)

type RegisterInput struct {
	Channel          domain.Channel
	ContactValue     string
	ChallengeID      string
	VerificationCode string
	Username         string
	Password         string
}

type RegisterResult struct {
	AccountID  string `json:"accountId"`
	Username   string `json:"username"`
	Session    string `json:"session"`
	RedirectTo string `json:"redirectTo"`
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (RegisterResult, error) {
	if err := validateChannel(in.Channel); err != nil {
		return RegisterResult{}, err
	}
	username := NormalizeUsername(in.Username)
	if username == "" {
		return RegisterResult{}, errors.New("username required")
	}
	if len(strings.TrimSpace(in.Password)) < 8 {
		return RegisterResult{}, errors.New("password too short")
	}
	if _, err := s.accounts.GetAccountByUsername(ctx, username); err == nil {
		return RegisterResult{}, errors.New("username taken")
	}
	normalizedContact := normalizeContact(in.Channel, in.ContactValue)
	if _, err := s.accounts.GetContact(ctx, in.Channel, normalizedContact); err == nil {
		return RegisterResult{}, errors.New("contact taken")
	}
	_, err := s.verifyChallenge(ctx, in.ChallengeID, domain.PurposeRegister, in.Channel, normalizedContact, in.VerificationCode)
	if err != nil {
		return RegisterResult{}, err
	}

	now := time.Now().UTC()
	account, err := s.accounts.CreateAccount(ctx, domain.UserAccount{
		ID:                generateID("acct"),
		Username:          username,
		PasswordHash:      hashValue(strings.TrimSpace(in.Password)),
		PasswordUpdatedAt: now,
		Status:            domain.AccountStatusActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	})
	if err != nil {
		return RegisterResult{}, err
	}

	_, err = s.accounts.BindContact(ctx, domain.UserContactBinding{
		AccountID:    account.ID,
		Channel:      in.Channel,
		ContactValue: normalizedContact,
		VerifiedAt:   now,
		IsPrimary:    true,
	})
	if err != nil {
		return RegisterResult{}, err
	}

	session, err := s.createSession(ctx, account)
	if err != nil {
		return RegisterResult{}, err
	}
	return RegisterResult{
		AccountID:  account.ID,
		Username:   account.Username,
		Session:    session.TokenValue,
		RedirectTo: defaultRedirectTo,
	}, nil
}
