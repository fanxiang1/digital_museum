package showcase

import "context"

type ReadSource string

const (
	ReadSourceCache       ReadSource = "cache"
	ReadSourcePersistence ReadSource = "persistence"
)

type Repository interface {
	CreateMaterial(ctx context.Context, material ShowcaseMaterial) (ShowcaseMaterial, error)
	UpdateMaterial(ctx context.Context, material ShowcaseMaterial) (ShowcaseMaterial, error)
	DeleteMaterial(ctx context.Context, materialID string) error
	GetMaterial(ctx context.Context, materialID string) (ShowcaseMaterial, error)
	ListMaterials(ctx context.Context, siteID string, publishedOnly bool) ([]ShowcaseMaterial, error)
	SaveMediaAsset(ctx context.Context, asset MediaAsset) (MediaAsset, error)
	GetMediaAsset(ctx context.Context, mediaAssetID string) (MediaAsset, error)
	ReorderMaterials(ctx context.Context, siteID string, orderedIDs []string) error
}

type CacheAwareRepository interface {
	Repository
	ListMaterialsWithSource(ctx context.Context, siteID string, publishedOnly bool) ([]ShowcaseMaterial, ReadSource, error)
	InvalidateSiteCache(ctx context.Context, siteID string) error
}
