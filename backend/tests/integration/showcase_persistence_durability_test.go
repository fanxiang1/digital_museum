package integration

import (
	"context"
	"testing"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestMySQLRepositoryFallbackRetainsMaterialInProcess(t *testing.T) {
	repo := repository.NewMySQLShowcaseRepository(nil)
	_, err := repo.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
		ID:           "m1",
		SiteID:       "site-1",
		MaterialType: showcase.TypeText,
		Title:        "persisted",
		Status:       showcase.StatusDraft,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	got, err := repo.GetMaterial(context.Background(), "m1")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.Title != "persisted" {
		t.Fatalf("unexpected title: %s", got.Title)
	}
}
