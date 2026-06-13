package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestCreateDraftAndPublishContract(t *testing.T) {
	_ = os.Setenv("OWNER_TOKEN", "test-token")
	handler := router.NewRouter()

	createBody := map[string]any{
		"siteId":       "site-1",
		"materialType": "text",
		"title":        "hello",
		"textBody":     "body",
	}
	payload, _ := json.Marshal(createBody)
	req := httptest.NewRequest(http.MethodPost, "/api/owner/showcase", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer test-token")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d", res.Code)
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created id")
	}

	publishReq := httptest.NewRequest(http.MethodPost, "/api/owner/showcase/"+created.ID+"/publish", nil)
	publishReq.Header.Set("Authorization", "Bearer test-token")
	publishRes := httptest.NewRecorder()
	handler.ServeHTTP(publishRes, publishReq)
	if publishRes.Code != http.StatusOK {
		t.Fatalf("expected publish 200 got %d", publishRes.Code)
	}
}
