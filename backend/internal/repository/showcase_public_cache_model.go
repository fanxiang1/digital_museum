package repository

import "digital_museum/backend/internal/domain/showcase"

type PublicShowcaseItem struct {
	ID           string                `json:"id"`
	MaterialType showcase.MaterialType `json:"materialType"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	DisplayOrder int                   `json:"displayOrder"`
	PreviewURL   string                `json:"previewUrl"`
	TextBody     string                `json:"textBody"`
}

func BuildPublicShowcaseItems(items []showcase.ShowcaseMaterial) []PublicShowcaseItem {
	payload := make([]PublicShowcaseItem, 0, len(items))
	for _, item := range items {
		previewURL := ""
		if item.MediaAssetID != "" {
			previewURL = "/preview/" + item.MediaAssetID
		}
		payload = append(payload, PublicShowcaseItem{
			ID:           item.ID,
			MaterialType: item.MaterialType,
			Title:        item.Title,
			Description:  item.Description,
			DisplayOrder: item.DisplayOrder,
			PreviewURL:   previewURL,
			TextBody:     item.TextBody,
		})
	}
	return payload
}
