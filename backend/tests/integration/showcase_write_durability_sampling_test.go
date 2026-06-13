package integration

import (
	"context"
	"fmt"
	"testing"

	"digital_museum/backend/internal/domain/showcase"
	"digital_museum/backend/internal/repository"
)

func TestSC002WriteDurabilitySamplingProcedure(t *testing.T) {
	repo := repository.NewMySQLShowcaseRepository(nil)
	cycles := 300

	for i := 0; i < cycles; i++ {
		id := fmt.Sprintf("m-%d", i)
		_, err := repo.CreateMaterial(context.Background(), showcase.ShowcaseMaterial{
			ID:           id,
			SiteID:       "site-1",
			MaterialType: showcase.TypeText,
			Title:        "draft",
			Status:       showcase.StatusDraft,
		})
		if err != nil {
			t.Fatalf("create cycle %d failed: %v", i, err)
		}

		got, err := repo.GetMaterial(context.Background(), id)
		if err != nil {
			t.Fatalf("get cycle %d failed: %v", i, err)
		}
		if got.ID != id {
			t.Fatalf("unexpected id cycle %d: %s", i, got.ID)
		}
	}
}
