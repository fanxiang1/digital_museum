package repository

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"

	"digital_museum/backend/internal/domain/showcase"
)

type InMemoryShowcaseRepository struct {
	mu        sync.RWMutex
	materials map[string]showcase.ShowcaseMaterial
	assets    map[string]showcase.MediaAsset
}

func NewInMemoryShowcaseRepository() *InMemoryShowcaseRepository {
	return &InMemoryShowcaseRepository{
		materials: map[string]showcase.ShowcaseMaterial{},
		assets:    map[string]showcase.MediaAsset{},
	}
}

func (r *InMemoryShowcaseRepository) CreateMaterial(_ context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.materials[material.ID] = material
	return material, nil
}

func (r *InMemoryShowcaseRepository) UpdateMaterial(_ context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.materials[material.ID]; !ok {
		return showcase.ShowcaseMaterial{}, errors.New("material not found")
	}
	r.materials[material.ID] = material
	return material, nil
}

func (r *InMemoryShowcaseRepository) DeleteMaterial(_ context.Context, materialID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.materials, materialID)
	return nil
}

func (r *InMemoryShowcaseRepository) GetMaterial(_ context.Context, materialID string) (showcase.ShowcaseMaterial, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	material, ok := r.materials[materialID]
	if !ok {
		return showcase.ShowcaseMaterial{}, errors.New("material not found")
	}
	return material, nil
}

func (r *InMemoryShowcaseRepository) ListMaterials(_ context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]showcase.ShowcaseMaterial, 0)
	for _, material := range r.materials {
		if material.SiteID != siteID {
			continue
		}
		if publishedOnly && material.Status != showcase.StatusPublished {
			continue
		}
		items = append(items, material)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].DisplayOrder < items[j].DisplayOrder })
	return items, nil
}

func (r *InMemoryShowcaseRepository) SaveMediaAsset(_ context.Context, asset showcase.MediaAsset) (showcase.MediaAsset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.assets[asset.ID] = asset
	return asset, nil
}

func (r *InMemoryShowcaseRepository) GetMediaAsset(_ context.Context, mediaAssetID string) (showcase.MediaAsset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	asset, ok := r.assets[mediaAssetID]
	if !ok {
		return showcase.MediaAsset{}, errors.New("asset not found")
	}
	return asset, nil
}

func (r *InMemoryShowcaseRepository) ReorderMaterials(_ context.Context, siteID string, orderedIDs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for order, id := range orderedIDs {
		material, ok := r.materials[id]
		if !ok || material.SiteID != siteID {
			continue
		}
		material.DisplayOrder = order
		r.materials[id] = material
	}
	return nil
}

func (r *InMemoryShowcaseRepository) ListMaterialsWithSource(ctx context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, showcase.ReadSource, error) {
	items, err := r.ListMaterials(ctx, siteID, publishedOnly)
	return items, showcase.ReadSourcePersistence, err
}

func (r *InMemoryShowcaseRepository) InvalidateSiteCache(_ context.Context, _ string) error {
	return nil
}

func IDsFromMaterials(materials []showcase.ShowcaseMaterial) []string {
	ids := make([]string, 0, len(materials))
	for _, material := range materials {
		ids = append(ids, material.ID)
	}
	slices.Sort(ids)
	return ids
}
