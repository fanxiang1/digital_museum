package integration

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	router "digital_museum/backend/internal/transport/http"
)

func TestUploadRejectsOversizePhoto(t *testing.T) {
	_ = os.Setenv("OWNER_TOKEN", "test-token")
	handler := router.NewRouter()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("kind", "photo")
	_ = writer.WriteField("siteId", "site-1")
	part, _ := writer.CreateFormFile("file", "big.jpg")
	_, _ = part.Write(bytes.Repeat([]byte("a"), 21*1024*1024))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/owner/media/upload", body)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", res.Code)
	}
}
