package repository

import (
	"context"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type CachedShowcaseRepository struct {
	persistent showcase.Repository
	cache      ShowcaseCache
	metrics    *StorageMetrics
	keyPrefix  string
	ttl        time.Duration
}

func NewCachedShowcaseRepository(persistent showcase.Repository, cache ShowcaseCache, metrics *StorageMetrics, keyPrefix string, ttl time.Duration) *CachedShowcaseRepository {
	if metrics == nil {
		metrics = NewStorageMetrics()
	}
	return &CachedShowcaseRepository{
		persistent: persistent,
		cache:      cache,
		metrics:    metrics,
		keyPrefix:  keyPrefix,
		ttl:        ttl,
	}
}

func (r *CachedShowcaseRepository) CreateMaterial(ctx context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	created, err := r.persistent.CreateMaterial(ctx, material)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	_ = r.InvalidateSiteCache(ctx, material.SiteID)
	return created, nil
}

func (r *CachedShowcaseRepository) UpdateMaterial(ctx context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	updated, err := r.persistent.UpdateMaterial(ctx, material)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	_ = r.InvalidateSiteCache(ctx, material.SiteID)
	return updated, nil
}

func (r *CachedShowcaseRepository) DeleteMaterial(ctx context.Context, materialID string) error {
	material, err := r.persistent.GetMaterial(ctx, materialID)
	if err != nil {
		return err
	}
	if err := r.persistent.DeleteMaterial(ctx, materialID); err != nil {
		return err
	}
	_ = r.InvalidateSiteCache(ctx, material.SiteID)
	return nil
}

func (r *CachedShowcaseRepository) GetMaterial(ctx context.Context, materialID string) (showcase.ShowcaseMaterial, error) {
	return r.persistent.GetMaterial(ctx, materialID)
}

func (r *CachedShowcaseRepository) ListMaterials(ctx context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, error) {
	items, _, err := r.ListMaterialsWithSource(ctx, siteID, publishedOnly)
	return items, err
}

func (r *CachedShowcaseRepository) ListMaterialsWithSource(ctx context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, showcase.ReadSource, error) {
	if r.cache == nil {
		items, err := r.persistent.ListMaterials(ctx, siteID, publishedOnly)
		return items, showcase.ReadSourcePersistence, err
	}

	key := SiteCacheKey(r.keyPrefix, siteID, publishedOnly)
	items, hit, err := r.cache.GetMaterials(ctx, key)
	if err == nil && hit {
		r.metrics.IncCacheHit()
		return items, showcase.ReadSourceCache, nil
	}
	if err != nil {
		r.metrics.IncCacheErrors()
	}
	r.metrics.IncCacheMiss()

	persistedItems, persistentErr := r.persistent.ListMaterials(ctx, siteID, publishedOnly)
	if persistentErr != nil {
		return nil, showcase.ReadSourcePersistence, persistentErr
	}
	r.metrics.IncCacheFallback()
	if cacheErr := r.cache.SetMaterials(ctx, key, persistedItems, r.ttl); cacheErr != nil {
		r.metrics.IncCacheErrors()
	}
	return persistedItems, showcase.ReadSourcePersistence, nil
}

func (r *CachedShowcaseRepository) SaveMediaAsset(ctx context.Context, asset showcase.MediaAsset) (showcase.MediaAsset, error) {
	saved, err := r.persistent.SaveMediaAsset(ctx, asset)
	if err != nil {
		return showcase.MediaAsset{}, err
	}
	_ = r.InvalidateSiteCache(ctx, asset.SiteID)
	return saved, nil
}

func (r *CachedShowcaseRepository) GetMediaAsset(ctx context.Context, mediaAssetID string) (showcase.MediaAsset, error) {
	return r.persistent.GetMediaAsset(ctx, mediaAssetID)
}

func (r *CachedShowcaseRepository) ReorderMaterials(ctx context.Context, siteID string, orderedIDs []string) error {
	if err := r.persistent.ReorderMaterials(ctx, siteID, orderedIDs); err != nil {
		return err
	}
	return r.InvalidateSiteCache(ctx, siteID)
}

func (r *CachedShowcaseRepository) InvalidateSiteCache(ctx context.Context, siteID string) error {
	if r.cache == nil {
		return nil
	}
	return r.cache.DeleteByPrefix(ctx, SiteCachePrefix(r.keyPrefix, siteID))
}
