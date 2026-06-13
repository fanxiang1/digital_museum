package repository

import (
	"digital_museum/backend/internal/domain/showcase"
	"time"
)

type PublicShowcaseItem struct {
	ID           string                `json:"id"`
	MaterialType showcase.MaterialType `json:"materialType"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	DisplayOrder int                   `json:"displayOrder"`
	PreviewURL   string                `json:"previewUrl"`
	TextBody     string                `json:"textBody"`
	PublishedAt  *time.Time            `json:"publishedAt,omitempty"`
	UpdatedAt    *time.Time            `json:"updatedAt,omitempty"`
}

func BuildPublicShowcaseItems(items []showcase.ShowcaseMaterial) []PublicShowcaseItem {
	payload := make([]PublicShowcaseItem, 0, len(items))
	for _, item := range items {
		previewURL := ""
		if item.MediaAssetID != "" {
			previewURL = "/preview/" + item.MediaAssetID
		}
		updatedAt := item.UpdatedAt
		payload = append(payload, PublicShowcaseItem{
			ID:           item.ID,
			MaterialType: item.MaterialType,
			Title:        item.Title,
			Description:  item.Description,
			DisplayOrder: item.DisplayOrder,
			PreviewURL:   previewURL,
			TextBody:     item.TextBody,
			PublishedAt:  item.PublishedAt,
			UpdatedAt:    &updatedAt,
		})
	}
	return payload
}
