package repository

import (
	"context"
	"errors"
	"strings"
	"sync"

	"digital_museum/backend/internal/domain/auth"
)

var (
	errAccountNotFound = errors.New("account not found")
	errContactNotFound = errors.New("contact not found")
)

type MySQLAuthRepository struct {
	mu             sync.RWMutex
	accountsByID   map[string]auth.UserAccount
	accountByName  map[string]string
	contactToAccID map[string]string
	contactsByAcc  map[string][]auth.UserContactBinding
	sessionsByTok  map[string]auth.AuthSession
}

func NewMySQLAuthRepository() *MySQLAuthRepository {
	return &MySQLAuthRepository{
		accountsByID:   map[string]auth.UserAccount{},
		accountByName:  map[string]string{},
		contactToAccID: map[string]string{},
		contactsByAcc:  map[string][]auth.UserContactBinding{},
		sessionsByTok:  map[string]auth.AuthSession{},
	}
}

func contactKey(channel auth.Channel, value string) string {
	return string(channel) + ":" + strings.TrimSpace(strings.ToLower(value))
}

func (r *MySQLAuthRepository) CreateAccount(_ context.Context, account auth.UserAccount) (auth.UserAccount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := strings.TrimSpace(strings.ToLower(account.Username))
	if key == "" {
		return auth.UserAccount{}, errors.New("username required")
	}
	if _, exists := r.accountByName[key]; exists {
		return auth.UserAccount{}, errors.New("username taken")
	}
	r.accountByName[key] = account.ID
	r.accountsByID[account.ID] = account
	return account, nil
}

func (r *MySQLAuthRepository) UpdateAccount(_ context.Context, account auth.UserAccount) (auth.UserAccount, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.accountsByID[account.ID]; !ok {
		return auth.UserAccount{}, errAccountNotFound
	}
	r.accountsByID[account.ID] = account
	return account, nil
}

func (r *MySQLAuthRepository) GetAccountByUsername(_ context.Context, username string) (auth.UserAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.accountByName[strings.TrimSpace(strings.ToLower(username))]
	if !ok {
		return auth.UserAccount{}, errAccountNotFound
	}
	account, ok := r.accountsByID[id]
	if !ok {
		return auth.UserAccount{}, errAccountNotFound
	}
	return account, nil
}

func (r *MySQLAuthRepository) GetAccountByID(_ context.Context, id string) (auth.UserAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	account, ok := r.accountsByID[id]
	if !ok {
		return auth.UserAccount{}, errAccountNotFound
	}
	return account, nil
}

func (r *MySQLAuthRepository) BindContact(_ context.Context, binding auth.UserContactBinding) (auth.UserContactBinding, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.accountsByID[binding.AccountID]; !ok {
		return auth.UserContactBinding{}, errAccountNotFound
	}
	key := contactKey(binding.Channel, binding.ContactValue)
	if accID, exists := r.contactToAccID[key]; exists && accID != binding.AccountID {
		return auth.UserContactBinding{}, errors.New("contact taken")
	}
	r.contactToAccID[key] = binding.AccountID
	list := r.contactsByAcc[binding.AccountID]
	for _, item := range list {
		if contactKey(item.Channel, item.ContactValue) == key {
			return binding, nil
		}
	}
	r.contactsByAcc[binding.AccountID] = append(r.contactsByAcc[binding.AccountID], binding)
	return binding, nil
}

func (r *MySQLAuthRepository) ListContactsByAccountID(_ context.Context, accountID string) ([]auth.UserContactBinding, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.contactsByAcc[accountID]
	out := make([]auth.UserContactBinding, len(list))
	copy(out, list)
	return out, nil
}

func (r *MySQLAuthRepository) GetContact(_ context.Context, channel auth.Channel, contactValue string) (auth.UserContactBinding, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	accID, ok := r.contactToAccID[contactKey(channel, contactValue)]
	if !ok {
		return auth.UserContactBinding{}, errContactNotFound
	}
	for _, item := range r.contactsByAcc[accID] {
		if item.Channel == channel && strings.EqualFold(strings.TrimSpace(item.ContactValue), strings.TrimSpace(contactValue)) {
			return item, nil
		}
	}
	return auth.UserContactBinding{}, errContactNotFound
}

func (r *MySQLAuthRepository) CreateSession(_ context.Context, session auth.AuthSession) (auth.AuthSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessionsByTok[session.TokenValue] = session
	return session, nil
}

func (r *MySQLAuthRepository) GetSession(_ context.Context, token string) (auth.AuthSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	session, ok := r.sessionsByTok[token]
	if !ok {
		return auth.AuthSession{}, errors.New("session not found")
	}
	return session, nil
}
