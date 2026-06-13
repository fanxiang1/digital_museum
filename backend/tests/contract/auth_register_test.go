package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestAuthRegisterContract(t *testing.T) {
	handler := router.NewRouter()

	sendReqBody := map[string]any{
		"purpose":      "register",
		"channel":      "email",
		"contactValue": "new@example.com",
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
	if sendResp.ChallengeID == "" || sendResp.DebugCode == "" {
		t.Fatalf("expected challenge and debug code, got %+v", sendResp)
	}

	registerBody := map[string]any{
		"channel":          "email",
		"contactValue":     "new@example.com",
		"challengeId":      sendResp.ChallengeID,
		"verificationCode": sendResp.DebugCode,
		"username":         "museum-user",
		"password":         "strong-pass-123",
	}
	registerPayload, _ := json.Marshal(registerBody)
	registerReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(registerPayload))
	registerRes := httptest.NewRecorder()
	handler.ServeHTTP(registerRes, registerReq)
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("register failed: %d body=%s", registerRes.Code, registerRes.Body.String())
	}
}
