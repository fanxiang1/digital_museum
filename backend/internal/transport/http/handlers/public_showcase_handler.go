package handlers

import (
	"encoding/json"
	"net/http"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
	"digital_museum/backend/internal/transport/http/middleware"
)

type PublicShowcaseHandler struct {
	Repo showcase.Repository
}

func (h *PublicShowcaseHandler) ListPublished(w http.ResponseWriter, r *http.Request) {
	siteID := r.URL.Query().Get("siteId")
	if siteID == "" {
		middleware.WriteError(w, http.StatusBadRequest, "missing_site_id", "siteId query is required")
		return
	}

	var (
		items  []showcase.ShowcaseMaterial
		source showcase.ReadSource
		err    error
	)
	if cacheAware, ok := h.Repo.(showcase.CacheAwareRepository); ok {
		items, source, err = cacheAware.ListMaterialsWithSource(r.Context(), siteID, true)
	} else {
		items, err = h.Repo.ListMaterials(r.Context(), siteID, true)
		source = showcase.ReadSourcePersistence
	}
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "list_failed", err.Error())
		return
	}
	w.Header().Set("X-Data-Source", string(source))
	response := map[string]any{"items": repository.BuildPublicShowcaseItems(items)}
	_ = json.NewEncoder(w).Encode(response)
}
