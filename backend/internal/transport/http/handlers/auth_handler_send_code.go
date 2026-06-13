package handlers

import (
	"net/http"

	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/transport/http/middleware"
)

func (h *AuthHandler) SendCode(w http.ResponseWriter, r *http.Request) {
	var req sendCodeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	channel, err := parseChannel(req.Channel)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_CHANNEL", "invalid channel")
		return
	}
	purpose, err := parsePurpose(req.Purpose)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "VALIDATION_FAILED", "invalid purpose")
		return
	}
	result, err := h.Service.SendCode(r.Context(), authsvc.SendCodeInput{
		Purpose:      purpose,
		Channel:      channel,
		ContactValue: req.ContactValue,
	})
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
