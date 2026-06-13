package handlers

import (
	"net/http"

	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/transport/http/middleware"
)

func (h *AuthHandler) LoginWithCode(w http.ResponseWriter, r *http.Request) {
	var req codeLoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	channel, err := parseChannel(req.Channel)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_CHANNEL", "invalid channel")
		return
	}
	result, err := h.Service.LoginWithCode(r.Context(), authsvc.CodeLoginInput{
		Channel:          channel,
		ContactValue:     req.ContactValue,
		ChallengeID:      req.ChallengeID,
		VerificationCode: req.VerificationCode,
	})
	if err != nil {
		code := "VALIDATION_FAILED"
		if err.Error() == "account not found" {
			code = "ACCOUNT_NOT_FOUND"
		} else if err.Error() == "invalid code" || err.Error() == "code expired" || err.Error() == "challenge mismatch" || err.Error() == "contact mismatch" || err.Error() == "code already used" {
			code = "CODE_INVALID_OR_EXPIRED"
		}
		middleware.WriteError(w, http.StatusBadRequest, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
