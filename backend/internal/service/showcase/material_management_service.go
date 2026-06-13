package showcase

import (
	"context"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type ManagementService struct {
	repo showcase.Repository
}

func NewManagementService(repo showcase.Repository) *ManagementService {
	return &ManagementService{repo: repo}
}

func (s *ManagementService) Update(ctx context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	material.UpdatedAt = time.Now().UTC()
	return s.repo.UpdateMaterial(ctx, material)
}

func (s *ManagementService) Delete(ctx context.Context, materialID string) error {
	return s.repo.DeleteMaterial(ctx, materialID)
}

func (s *ManagementService) Unpublish(ctx context.Context, materialID string) (showcase.ShowcaseMaterial, error) {
	material, err := s.repo.GetMaterial(ctx, materialID)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	material.Status = showcase.StatusDraft
	now := time.Now().UTC()
	material.UpdatedAt = now
	material.PublishedAt = nil
	return s.repo.UpdateMaterial(ctx, material)
}

func (s *ManagementService) Reorder(ctx context.Context, siteID string, orderedIDs []string) error {
	return s.repo.ReorderMaterials(ctx, siteID, orderedIDs)
}
