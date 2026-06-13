package handlers

import (
	"net/http"
	"strings"

	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/transport/http/middleware"
)

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	channel, err := parseChannel(req.Channel)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_CHANNEL", "invalid channel")
		return
	}
	result, err := h.Service.Register(r.Context(), authsvc.RegisterInput{
		Channel:          channel,
		ContactValue:     req.ContactValue,
		ChallengeID:      req.ChallengeID,
		VerificationCode: req.VerificationCode,
		Username:         req.Username,
		Password:         req.Password,
	})
	if err != nil {
		code := "VALIDATION_FAILED"
		switch err.Error() {
		case "username taken":
			code = "USERNAME_TAKEN"
		case "contact taken":
			code = "CONTACT_TAKEN"
		case "invalid code", "code expired", "challenge mismatch", "contact mismatch", "code already used":
			code = "CODE_INVALID_OR_EXPIRED"
		}
		middleware.WriteError(w, http.StatusBadRequest, code, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *AuthHandler) Session(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	token = strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	if token == "" {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}
	_, account, err := h.Service.ResolveSession(r.Context(), token)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"accountId":     account.ID,
		"username":      account.Username,
	})
}
