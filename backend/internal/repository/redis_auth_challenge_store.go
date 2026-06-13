package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"digital_museum/backend/internal/domain/auth"
)

type RedisAuthChallengeStore struct {
	mu         sync.RWMutex
	challenges map[string]auth.VerificationChallenge
}

func NewRedisAuthChallengeStore() *RedisAuthChallengeStore {
	return &RedisAuthChallengeStore{challenges: map[string]auth.VerificationChallenge{}}
}

func (s *RedisAuthChallengeStore) SaveChallenge(_ context.Context, challenge auth.VerificationChallenge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.challenges[challenge.ChallengeID] = challenge
	return nil
}

func (s *RedisAuthChallengeStore) GetChallenge(_ context.Context, challengeID string) (auth.VerificationChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	challenge, ok := s.challenges[challengeID]
	if !ok {
		return auth.VerificationChallenge{}, errors.New("challenge not found")
	}
	return challenge, nil
}

func (s *RedisAuthChallengeStore) ConsumeChallenge(_ context.Context, challengeID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	challenge, ok := s.challenges[challengeID]
	if !ok {
		return errors.New("challenge not found")
	}
	now := time.Now().UTC()
	challenge.ConsumedAt = &now
	s.challenges[challengeID] = challenge
	return nil
}
