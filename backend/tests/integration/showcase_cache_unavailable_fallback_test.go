package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestCachedRepositoryFallsBackWhenCacheUnavailable(t *testing.T) {
	persistent := repository.NewInMemoryShowcaseRepository()
	cache := newFakeShowcaseCache()
	cache.getErr = errFakeCacheDown
	cached := repository.NewCachedShowcaseRepository(persistent, cache, repository.NewStorageMetrics(), "showcase", time.Minute)

	_, _ = persistent.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "fallback",
		Status:       showcase.StatusPublished,
		DisplayOrder: 0,
	})

	items, source, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if source != showcase.ReadSourcePersistence {
		t.Fatalf("expected persistence source, got %s", source)
	}
	if len(items) != 1 || items[0].ID != "m1" {
		t.Fatalf("unexpected fallback payload: %#v", items)
	}
}
