package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestAuthSessionBootstrap(t *testing.T) {
	handler := router.NewRouter()

	sendReqBody := map[string]any{
		"purpose":      "register",
		"channel":      "email",
		"contactValue": "bootstrap@example.com",
	}
	sendPayload, _ := json.Marshal(sendReqBody)
	sendReq := httptest.NewRequest(http.MethodPost, "/api/auth/code/send", bytes.NewReader(sendPayload))
	sendRes := httptest.NewRecorder()
	handler.ServeHTTP(sendRes, sendReq)
	if sendRes.Code != http.StatusOK {
		t.Fatalf("send code failed: %d", sendRes.Code)
	}

	var sendResp struct {
		ChallengeID string `json:"challengeId"`
		DebugCode   string `json:"debugCode"`
	}
	_ = json.Unmarshal(sendRes.Body.Bytes(), &sendResp)

	registerBody := map[string]any{
		"channel":          "email",
		"contactValue":     "bootstrap@example.com",
		"challengeId":      sendResp.ChallengeID,
		"verificationCode": sendResp.DebugCode,
		"username":         "bootstrap-user",
		"password":         "bootstrap-pass-123",
	}
	registerPayload, _ := json.Marshal(registerBody)
	registerReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(registerPayload))
	registerRes := httptest.NewRecorder()
	handler.ServeHTTP(registerRes, registerReq)
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("register failed: %d", registerRes.Code)
	}

	var registerResp struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(registerRes.Body.Bytes(), &registerResp)

	sessionReq := httptest.NewRequest(http.MethodGet, "/api/auth/session", nil)
	sessionReq.Header.Set("Authorization", "Bearer "+registerResp.Session)
	sessionRes := httptest.NewRecorder()
	handler.ServeHTTP(sessionRes, sessionReq)
	if sessionRes.Code != http.StatusOK {
		t.Fatalf("session failed: %d", sessionRes.Code)
	}
	var payload map[string]any
	_ = json.Unmarshal(sessionRes.Body.Bytes(), &payload)
	if payload["authenticated"] != true {
		t.Fatalf("expected authenticated session, got %+v", payload)
	}
}
