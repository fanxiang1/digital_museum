package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/service/media"
	showcasesvc "digital_museum/backend/internal/service/showcase"
	"digital_museum/backend/internal/transport/http/middleware"
)

type OwnerShowcaseHandler struct {
	UploadService     *media.UploadService
	LifecycleService  *showcasesvc.LifecycleService
	ManagementService *showcasesvc.ManagementService
	Repo              showcase.Repository
}

type createMaterialRequest struct {
	SiteID       string `json:"siteId"`
	MaterialType string `json:"materialType"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	TextBody     string `json:"textBody"`
	MediaAssetID string `json:"mediaAssetId"`
}

func (h *OwnerShowcaseHandler) UploadMedia(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid_multipart", err.Error())
		return
	}
	kind := showcase.MaterialType(r.FormValue("kind"))
	siteID := r.FormValue("siteId")
	file, header, err := r.FormFile("file")
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "missing_file", err.Error())
		return
	}
	defer file.Close()
	raw, _ := io.ReadAll(io.LimitReader(file, 21*1024*1024))
	duration, _ := strconv.Atoi(r.FormValue("durationSeconds"))

	asset, err := h.UploadService.Upload(r.Context(), media.UploadInput{
		SiteID:          siteID,
		Kind:            kind,
		FileName:        header.Filename,
		MimeType:        header.Header.Get("Content-Type"),
		SizeBytes:       header.Size,
		DurationSeconds: duration,
		RawBytes:        raw,
	})
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "upload_failed", err.Error())
		return
	}
	_ = json.NewEncoder(w).Encode(asset)
}

func (h *OwnerShowcaseHandler) CreateDraft(w http.ResponseWriter, r *http.Request) {
	var req createMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	material, err := h.LifecycleService.CreateDraft(r.Context(), showcasesvc.CreateInput{
		SiteID:       req.SiteID,
		MaterialType: showcase.MaterialType(req.MaterialType),
		Title:        req.Title,
		Description:  req.Description,
		TextBody:     req.TextBody,
		MediaAssetID: req.MediaAssetID,
	})
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	h.invalidateSiteCache(r.Context(), material.SiteID)
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(material)
}

func (h *OwnerShowcaseHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id := pathIDBeforeAction(r.URL.Path, "publish")
	material, err := h.LifecycleService.Publish(r.Context(), id)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "publish_failed", err.Error())
		return
	}
	h.invalidateSiteCache(r.Context(), material.SiteID)
	_ = json.NewEncoder(w).Encode(material)
}

func (h *OwnerShowcaseHandler) Unpublish(w http.ResponseWriter, r *http.Request) {
	id := pathIDBeforeAction(r.URL.Path, "unpublish")
	material, err := h.ManagementService.Unpublish(r.Context(), id)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "unpublish_failed", err.Error())
		return
	}
	h.invalidateSiteCache(r.Context(), material.SiteID)
	_ = json.NewEncoder(w).Encode(material)
}

func (h *OwnerShowcaseHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := lastPathParam(r.URL.Path)
	existing, err := h.Repo.GetMaterial(r.Context(), id)
	if err != nil {
		middleware.WriteError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	var req createMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.TextBody != "" {
		existing.TextBody = req.TextBody
	}
	updated, err := h.ManagementService.Update(r.Context(), existing)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	h.invalidateSiteCache(r.Context(), updated.SiteID)
	_ = json.NewEncoder(w).Encode(updated)
}

func (h *OwnerShowcaseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := lastPathParam(r.URL.Path)
	existing, _ := h.Repo.GetMaterial(r.Context(), id)
	if err := h.ManagementService.Delete(r.Context(), id); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "delete_failed", err.Error())
		return
	}
	h.invalidateSiteCache(r.Context(), existing.SiteID)
	w.WriteHeader(http.StatusNoContent)
}

func lastPathParam(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func pathIDBeforeAction(path, action string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := range parts {
		if parts[i] == action && i > 0 {
			return parts[i-1]
		}
	}
	return lastPathParam(path)
}

func (h *OwnerShowcaseHandler) invalidateSiteCache(ctx context.Context, siteID string) {
	cacheAware, ok := h.Repo.(showcase.CacheAwareRepository)
	if !ok || siteID == "" {
		return
	}
	_ = cacheAware.InvalidateSiteCache(ctx, siteID)
}
