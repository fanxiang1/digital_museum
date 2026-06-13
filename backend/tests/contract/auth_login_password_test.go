package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestAuthPasswordLoginContract(t *testing.T) {
	handler := router.NewRouter()
	account := createTestAccount(t, handler, "pwd-user", "pwd@example.com", "secret-123")

	loginBody := map[string]any{
		"username": account.Username,
		"password": "secret-123",
	}
	loginPayload, _ := json.Marshal(loginBody)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login/password", bytes.NewReader(loginPayload))
	loginRes := httptest.NewRecorder()
	handler.ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("password login failed: %d body=%s", loginRes.Code, loginRes.Body.String())
	}
}

type testAccountResult struct {
	Username string
}

func createTestAccount(t *testing.T, handler http.Handler, username string, email string, password string) testAccountResult {
	t.Helper()
	sendReqBody := map[string]any{
		"purpose":      "register",
		"channel":      "email",
		"contactValue": email,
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
	if err := json.Unmarshal(sendRes.Body.Bytes(), &sendResp); err != nil {
		t.Fatalf("decode send response: %v", err)
	}

	registerBody := map[string]any{
		"channel":          "email",
		"contactValue":     email,
		"challengeId":      sendResp.ChallengeID,
		"verificationCode": sendResp.DebugCode,
		"username":         username,
		"password":         password,
	}
	registerPayload, _ := json.Marshal(registerBody)
	registerReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(registerPayload))
	registerRes := httptest.NewRecorder()
	handler.ServeHTTP(registerRes, registerReq)
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("register failed: %d body=%s", registerRes.Code, registerRes.Body.String())
	}
	return testAccountResult{Username: username}
}
