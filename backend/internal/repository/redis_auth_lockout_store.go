package repository

import (
	"context"
	"errors"
	"sync"

	"digital_museum/backend/internal/domain/auth"
)

type RedisAuthLockoutStore struct {
	mu     sync.RWMutex
	guards map[string]auth.PasswordLoginGuard
}

func NewRedisAuthLockoutStore() *RedisAuthLockoutStore {
	return &RedisAuthLockoutStore{guards: map[string]auth.PasswordLoginGuard{}}
}

func (s *RedisAuthLockoutStore) GetGuard(_ context.Context, accountID string) (auth.PasswordLoginGuard, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	guard, ok := s.guards[accountID]
	if !ok {
		return auth.PasswordLoginGuard{}, errors.New("guard not found")
	}
	return guard, nil
}

func (s *RedisAuthLockoutStore) SaveGuard(_ context.Context, guard auth.PasswordLoginGuard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.guards[guard.AccountID] = guard
	return nil
}

func (s *RedisAuthLockoutStore) ClearGuard(_ context.Context, accountID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.guards, accountID)
	return nil
}
