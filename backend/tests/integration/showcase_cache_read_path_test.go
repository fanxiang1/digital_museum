package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestCachedRepositoryMissThenHit(t *testing.T) {
	persistent := repository.NewInMemoryShowcaseRepository()
	cache := newFakeShowcaseCache()
	cached := repository.NewCachedShowcaseRepository(persistent, cache, repository.NewStorageMetrics(), "showcase", time.Minute)

	_, _ = persistent.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "hello",
		Status:       showcase.StatusPublished,
		DisplayOrder: 1,
	})

	first, source1, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("first list failed: %v", err)
	}
	if source1 != showcase.ReadSourcePersistence {
		t.Fatalf("expected persistence source on miss, got %s", source1)
	}
	if len(first) != 1 {
		t.Fatalf("expected one item, got %d", len(first))
	}

	second, source2, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("second list failed: %v", err)
	}
	if source2 != showcase.ReadSourceCache {
		t.Fatalf("expected cache source on hit, got %s", source2)
	}
	if len(second) != 1 || second[0].ID != "m1" {
		t.Fatalf("unexpected cached payload: %#v", second)
	}
}
