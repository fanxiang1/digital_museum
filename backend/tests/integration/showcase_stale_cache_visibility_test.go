package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestCacheInvalidationPreventsStaleDraftLeak(t *testing.T) {
	persistent := repository.NewInMemoryShowcaseRepository()
	cache := newFakeShowcaseCache()
	cached := repository.NewCachedShowcaseRepository(persistent, cache, repository.NewStorageMetrics(), "showcase", time.Minute)

	material, _ := cached.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "draft",
		Status:       showcase.StatusDraft,
		DisplayOrder: 0,
	})

	_, _, _ = cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	material.Status = showcase.StatusPublished
	if _, err := cached.UpdateMaterial(context.Background(), material); err != nil {
		t.Fatalf("publish simulation update failed: %v", err)
	}

	items, _, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(items) != 1 || items[0].Status != showcase.StatusPublished {
		t.Fatalf("expected published item without stale draft leak, got %#v", items)
	}
}
