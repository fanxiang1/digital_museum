package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestSC003FallbackSamplingProcedure(t *testing.T) {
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

	total := 500
	for i := 0; i < total; i++ {
		items, source, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
		if err != nil {
			t.Fatalf("fallback sampling request %d failed: %v", i, err)
		}
		if source != showcase.ReadSourcePersistence {
			t.Fatalf("expected persistence source, got %s", source)
		}
		if len(items) != 1 {
			t.Fatalf("unexpected payload size at %d: %d", i, len(items))
		}
	}
}
