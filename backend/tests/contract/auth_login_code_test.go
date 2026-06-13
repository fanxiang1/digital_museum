package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestAuthCodeLoginContract(t *testing.T) {
	handler := router.NewRouter()
	_ = createTestAccount(t, handler, "code-user", "code@example.com", "code-pass-123")

	sendReqBody := map[string]any{
		"purpose":      "login",
		"channel":      "email",
		"contactValue": "code@example.com",
	}
	sendPayload, _ := json.Marshal(sendReqBody)
	sendReq := httptest.NewRequest(http.MethodPost, "/api/auth/code/send", bytes.NewReader(sendPayload))
	sendRes := httptest.NewRecorder()
	handler.ServeHTTP(sendRes, sendReq)
	if sendRes.Code != http.StatusOK {
		t.Fatalf("send login code failed: %d", sendRes.Code)
	}

	var sendResp struct {
		ChallengeID string `json:"challengeId"`
		DebugCode   string `json:"debugCode"`
	}
	if err := json.Unmarshal(sendRes.Body.Bytes(), &sendResp); err != nil {
		t.Fatalf("decode send response: %v", err)
	}

	loginBody := map[string]any{
		"channel":          "email",
		"contactValue":     "code@example.com",
		"challengeId":      sendResp.ChallengeID,
		"verificationCode": sendResp.DebugCode,
	}
	loginPayload, _ := json.Marshal(loginBody)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login/code", bytes.NewReader(loginPayload))
	loginRes := httptest.NewRecorder()
	handler.ServeHTTP(loginRes, loginReq)
	if loginRes.Code != http.StatusOK {
		t.Fatalf("code login failed: %d body=%s", loginRes.Code, loginRes.Body.String())
	}
}
