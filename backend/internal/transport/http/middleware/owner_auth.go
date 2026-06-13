package middleware

import "net/http"

func RequireOwner(next http.Handler, ownerToken string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token != "Bearer "+ownerToken {
			WriteError(w, http.StatusUnauthorized, "unauthorized", "owner token required")
			return
		}
		next.ServeHTTP(w, r)
	})
}
