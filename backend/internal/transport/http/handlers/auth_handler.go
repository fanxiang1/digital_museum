package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	domain "digital_museum/backend/internal/domain/auth"
	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/transport/http/middleware"
)

type AuthHandler struct {
	Service *authsvc.Service
}

type sendCodeRequest struct {
	Purpose      string `json:"purpose"`
	Channel      string `json:"channel"`
	ContactValue string `json:"contactValue"`
}

type registerRequest struct {
	Channel          string `json:"channel"`
	ContactValue     string `json:"contactValue"`
	ChallengeID      string `json:"challengeId"`
	VerificationCode string `json:"verificationCode"`
	Username         string `json:"username"`
	Password         string `json:"password"`
}

type passwordLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type codeLoginRequest struct {
	Channel          string `json:"channel"`
	ContactValue     string `json:"contactValue"`
	ChallengeID      string `json:"challengeId"`
	VerificationCode string `json:"verificationCode"`
}

func parseChannel(raw string) (domain.Channel, error) {
	channel := domain.Channel(strings.ToLower(strings.TrimSpace(raw)))
	if channel != domain.ChannelEmail && channel != domain.ChannelMobile {
		return "", http.ErrNotSupported
	}
	return channel, nil
}

func parsePurpose(raw string) (domain.ChallengePurpose, error) {
	purpose := domain.ChallengePurpose(strings.ToLower(strings.TrimSpace(raw)))
	if purpose != domain.PurposeRegister && purpose != domain.PurposeLogin {
		return "", http.ErrNotSupported
	}
	return purpose, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
