package showcase

import "time"

type MaterialStatus string
type MaterialType string
type UploadStatus string

const (
	StatusDraft     MaterialStatus = "draft"
	StatusPublished MaterialStatus = "published"

	TypePhoto MaterialType = "photo"
	TypeVideo MaterialType = "video"
	TypeText  MaterialType = "text"

	UploadPending UploadStatus = "pending"
	UploadReady   UploadStatus = "ready"
	UploadFailed  UploadStatus = "failed"
)

type ProfileSite struct {
	ID          string
	OwnerID     string
	DisplayName string
	Bio         string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ShowcaseMaterial struct {
	ID          string
	SiteID      string
	MaterialType MaterialType
	Title       string
	Description string
	Status      MaterialStatus
	DisplayOrder int
	MediaAssetID string
	TextBody    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt *time.Time
}

type MediaAsset struct {
	ID             string
	SiteID         string
	AssetKind      MaterialType
	StorageKey     string
	FileName       string
	MimeType       string
	FileSizeBytes  int64
	DurationSeconds int
	UploadStatus   UploadStatus
	CreatedAt      time.Time
}
