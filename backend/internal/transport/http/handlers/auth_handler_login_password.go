package handlers

import (
	"net/http"

	authsvc "digital_museum/backend/internal/service/auth"
	"digital_museum/backend/internal/transport/http/middleware"
)

func (h *AuthHandler) LoginWithPassword(w http.ResponseWriter, r *http.Request) {
	var req passwordLoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := h.Service.LoginWithPassword(r.Context(), authsvc.PasswordLoginInput{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		if err.Error() == "password locked temp" {
			middleware.WriteError(w, http.StatusTooManyRequests, "PASSWORD_LOCKED_TEMP", "password login temporarily locked")
			return
		}
		middleware.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid credentials")
		return
	}
	writeJSON(w, http.StatusOK, result)
}
