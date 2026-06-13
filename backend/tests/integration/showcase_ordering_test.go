package integration

import (
	"context"
	"testing"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestIDCollectionStableOrdering(t *testing.T) {
	items := []showcase.ShowcaseMaterial{
		{ID: "b"},
		{ID: "a"},
	}
	ids := repository.IDsFromMaterials(items)
	if len(ids) != 2 || ids[0] != "a" || ids[1] != "b" {
		t.Fatalf("unexpected ids ordering: %#v", ids)
	}
}

func TestReorderMaterialsPersistsOrder(t *testing.T) {
	repo := repository.NewInMemoryShowcaseRepository()
	_, _ = repo.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "A",
		Status:       showcase.StatusPublished,
		DisplayOrder: 0,
	})
	_, _ = repo.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m2",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "B",
		Status:       showcase.StatusPublished,
		DisplayOrder: 1,
	})

	if err := repo.ReorderMaterials(context.Background(), "site-1", []string{"m2", "m1"}); err != nil {
		t.Fatalf("reorder failed: %v", err)
	}
	items, err := repo.ListMaterials(context.Background(), "site-1", true)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(items) != 2 || items[0].ID != "m2" || items[1].ID != "m1" {
		t.Fatalf("unexpected order after reorder: %#v", items)
	}
}
