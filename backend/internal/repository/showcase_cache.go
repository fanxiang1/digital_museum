package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type ShowcaseCache interface {
	GetMaterials(ctx context.Context, key string) ([]showcase.ShowcaseMaterial, bool, error)
	SetMaterials(ctx context.Context, key string, items []showcase.ShowcaseMaterial, ttl time.Duration) error
	DeleteByPrefix(ctx context.Context, prefix string) error
}

func SiteCacheKey(prefix, siteID string, publishedOnly bool) string {
	scope := "owner:all"
	if publishedOnly {
		scope = "public:published"
	}
	return fmt.Sprintf("%s:%s:%s", normalizePrefix(prefix), siteID, scope)
}

func SiteCachePrefix(prefix, siteID string) string {
	return fmt.Sprintf("%s:%s:", normalizePrefix(prefix), siteID)
}

func normalizePrefix(prefix string) string {
	if strings.TrimSpace(prefix) == "" {
		return "showcase"
	}
	return strings.TrimSuffix(prefix, ":")
}
