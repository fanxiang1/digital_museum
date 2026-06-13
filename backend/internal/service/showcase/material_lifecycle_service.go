package showcase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type LifecycleService struct {
	repo showcase.Repository
}

func NewLifecycleService(repo showcase.Repository) *LifecycleService {
	return &LifecycleService{repo: repo}
}

type CreateInput struct {
	SiteID      string
	MaterialType showcase.MaterialType
	Title       string
	Description string
	TextBody    string
	MediaAssetID string
}

func (s *LifecycleService) CreateDraft(ctx context.Context, in CreateInput) (showcase.ShowcaseMaterial, error) {
	if in.Title == "" {
		return showcase.ShowcaseMaterial{}, errors.New("title required")
	}
	now := time.Now().UTC()
	material := showcase.ShowcaseMaterial{
		ID:           fmt.Sprintf("material-%d", now.UnixNano()),
		SiteID:       in.SiteID,
		MaterialType: in.MaterialType,
		Title:        in.Title,
		Description:  in.Description,
		Status:       showcase.StatusDraft,
		TextBody:     in.TextBody,
		MediaAssetID: in.MediaAssetID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return s.repo.CreateMaterial(ctx, material)
}

func (s *LifecycleService) Publish(ctx context.Context, materialID string) (showcase.ShowcaseMaterial, error) {
	material, err := s.repo.GetMaterial(ctx, materialID)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	if material.MediaAssetID != "" {
		asset, err := s.repo.GetMediaAsset(ctx, material.MediaAssetID)
		if err != nil {
			return showcase.ShowcaseMaterial{}, err
		}
		if asset.UploadStatus != showcase.UploadReady {
			return showcase.ShowcaseMaterial{}, errors.New("asset not ready")
		}
	}
	now := time.Now().UTC()
	material.Status = showcase.StatusPublished
	material.PublishedAt = &now
	material.UpdatedAt = now
	return s.repo.UpdateMaterial(ctx, material)
}
