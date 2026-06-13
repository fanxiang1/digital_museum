package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestSC001ReadSamplingProcedure(t *testing.T) {
	persistent := repository.NewInMemoryShowcaseRepository()
	cache := newFakeShowcaseCache()
	metrics := repository.NewStorageMetrics()
	cached := repository.NewCachedShowcaseRepository(persistent, cache, metrics, "showcase", time.Minute)

	_, _ = persistent.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "sample",
		Status:       showcase.StatusPublished,
		DisplayOrder: 0,
	})

	total := 1000
	for i := 0; i < total; i++ {
		if _, _, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true); err != nil {
			t.Fatalf("sampling request %d failed: %v", i, err)
		}
	}

	snapshot := metrics.Snapshot()
	if snapshot["cache_hit"] == 0 {
		t.Fatalf("expected cache hits in sampling run, got %#v", snapshot)
	}
}
