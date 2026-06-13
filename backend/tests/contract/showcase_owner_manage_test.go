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

func TestUpdateEndpointContract(t *testing.T) {
	_ = os.Setenv("OWNER_TOKEN", "test-token")
	handler := router.NewRouter()

	createBody := map[string]any{
		"siteId":       "site-1",
		"materialType": "text",
		"title":        "initial",
		"textBody":     "body",
	}
	createPayload, _ := json.Marshal(createBody)
	createReq := httptest.NewRequest(http.MethodPost, "/api/owner/showcase", bytes.NewReader(createPayload))
	createReq.Header.Set("Authorization", "Bearer test-token")
	createRes := httptest.NewRecorder()
	handler.ServeHTTP(createRes, createReq)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("create failed: %d", createRes.Code)
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createRes.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected material id")
	}

	updateBody := map[string]any{"title": "updated"}
	updatePayload, _ := json.Marshal(updateBody)
	updateReq := httptest.NewRequest(http.MethodPatch, "/api/owner/showcase/"+created.ID, bytes.NewReader(updatePayload))
	updateReq.Header.Set("Authorization", "Bearer test-token")
	updateRes := httptest.NewRecorder()
	handler.ServeHTTP(updateRes, updateReq)
	if updateRes.Code != http.StatusOK {
		t.Fatalf("update failed: %d", updateRes.Code)
	}

	unpublishReq := httptest.NewRequest(http.MethodPost, "/api/owner/showcase/"+created.ID+"/unpublish", nil)
	unpublishReq.Header.Set("Authorization", "Bearer test-token")
	unpublishRes := httptest.NewRecorder()
	handler.ServeHTTP(unpublishRes, unpublishReq)
	if unpublishRes.Code != http.StatusOK {
		t.Fatalf("unpublish failed: %d", unpublishRes.Code)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/owner/showcase/"+created.ID, nil)
	deleteReq.Header.Set("Authorization", "Bearer test-token")
	deleteRes := httptest.NewRecorder()
	handler.ServeHTTP(deleteRes, deleteReq)
	if deleteRes.Code != http.StatusNoContent {
		t.Fatalf("delete failed: %d", deleteRes.Code)
	}
}
