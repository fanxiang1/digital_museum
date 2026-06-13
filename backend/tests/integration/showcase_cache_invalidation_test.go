package integration

import (
	"context"
	"testing"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestCachedRepositoryInvalidatesAfterUpdate(t *testing.T) {
	persistent := repository.NewInMemoryShowcaseRepository()
	cache := newFakeShowcaseCache()
	cached := repository.NewCachedShowcaseRepository(persistent, cache, repository.NewStorageMetrics(), "showcase", time.Minute)

	created, _ := cached.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "v1",
		Status:       showcase.StatusPublished,
		DisplayOrder: 0,
	})

	_, _, _ = cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	created.Title = "v2"
	if _, err := cached.UpdateMaterial(context.Background(), created); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	items, source, err := cached.ListMaterialsWithSource(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if source != showcase.ReadSourcePersistence {
		t.Fatalf("expected persistence source immediately after invalidation, got %s", source)
	}
	if len(items) != 1 || items[0].Title != "v2" {
		t.Fatalf("expected updated title, got %#v", items)
	}
}
