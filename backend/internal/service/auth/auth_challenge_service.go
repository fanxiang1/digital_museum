package auth

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	domain "digital_museum/backend/internal/domain/auth"
)

type SendCodeInput struct {
	Purpose      domain.ChallengePurpose
	Channel      domain.Channel
	ContactValue string
}

type SendCodeResult struct {
	ChallengeID           string `json:"challengeId"`
	ExpiresInSeconds      int    `json:"expiresInSeconds"`
	ResendCooldownSeconds int    `json:"resendCooldownSeconds"`
	DebugCode             string `json:"debugCode,omitempty"`
}

func (s *Service) SendCode(ctx context.Context, in SendCodeInput) (SendCodeResult, error) {
	if err := validateChannel(in.Channel); err != nil {
		return SendCodeResult{}, err
	}
	if in.Purpose != domain.PurposeRegister && in.Purpose != domain.PurposeLogin {
		return SendCodeResult{}, errors.New("invalid purpose")
	}
	normalizedContact := normalizeContact(in.Channel, in.ContactValue)
	if normalizedContact == "" {
		return SendCodeResult{}, errors.New("contact required")
	}
	rawCode := fmt.Sprintf("%06d", rand.Intn(1000000))
	now := time.Now().UTC()
	challenge := domain.VerificationChallenge{
		ChallengeID:      generateID("ch"),
		Purpose:          in.Purpose,
		Channel:          in.Channel,
		ContactValue:     normalizedContact,
		CodeDigest:       hashValue(rawCode),
		IssuedAt:         now,
		ExpiresAt:        now.Add(challengeTTL),
		ResendAllowedAt:  now.Add(challengeCooldown),
		LastIssuedRawOTP: rawCode,
	}
	if err := s.challenges.SaveChallenge(ctx, challenge); err != nil {
		return SendCodeResult{}, err
	}
	return SendCodeResult{
		ChallengeID:           challenge.ChallengeID,
		ExpiresInSeconds:      int(challengeTTL.Seconds()),
		ResendCooldownSeconds: int(challengeCooldown.Seconds()),
		DebugCode:             rawCode,
	}, nil
}

func (s *Service) verifyChallenge(ctx context.Context, challengeID string, purpose domain.ChallengePurpose, channel domain.Channel, contactValue string, code string) (domain.VerificationChallenge, error) {
	challenge, err := s.challenges.GetChallenge(ctx, challengeID)
	if err != nil {
		return domain.VerificationChallenge{}, err
	}
	now := time.Now().UTC()
	if challenge.ConsumedAt != nil {
		return domain.VerificationChallenge{}, errors.New("code already used")
	}
	if challenge.ExpiresAt.Before(now) {
		return domain.VerificationChallenge{}, errors.New("code expired")
	}
	if challenge.Purpose != purpose || challenge.Channel != channel {
		return domain.VerificationChallenge{}, errors.New("challenge mismatch")
	}
	if challenge.ContactValue != normalizeContact(channel, contactValue) {
		return domain.VerificationChallenge{}, errors.New("contact mismatch")
	}
	if challenge.CodeDigest != hashValue(code) {
		return domain.VerificationChallenge{}, errors.New("invalid code")
	}
	if err := s.challenges.ConsumeChallenge(ctx, challengeID); err != nil {
		return domain.VerificationChallenge{}, err
	}
	return challenge, nil
}
