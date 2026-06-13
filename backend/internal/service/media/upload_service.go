package media

import (
	"context"
	"errors"
	"fmt"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

const maxPhotoBytes = 20 * 1024 * 1024
const maxVideoDurationSeconds = 299

type UploadInput struct {
	SiteID           string
	Kind             showcase.MaterialType
	FileName         string
	MimeType         string
	SizeBytes        int64
	DurationSeconds  int
	RawBytes         []byte
}

type UploadService struct {
	repo    showcase.Repository
	storage StorageClient
}

func NewUploadService(repo showcase.Repository, storage StorageClient) *UploadService {
	return &UploadService{repo: repo, storage: storage}
}

func (s *UploadService) Upload(ctx context.Context, in UploadInput) (showcase.MediaAsset, error) {
	if in.Kind == showcase.TypePhoto && in.SizeBytes > maxPhotoBytes {
		return showcase.MediaAsset{}, errors.New("photo exceeds 20MB limit")
	}
	if in.Kind == showcase.TypeVideo && in.DurationSeconds > maxVideoDurationSeconds {
		return showcase.MediaAsset{}, errors.New("video must be under 5 minutes")
	}

	id := fmt.Sprintf("asset-%d", time.Now().UnixNano())
	key := fmt.Sprintf("%s/%s", in.SiteID, id)
	_, err := s.storage.Save(ctx, key, in.RawBytes)
	if err != nil {
		return showcase.MediaAsset{}, err
	}
	asset := showcase.MediaAsset{
		ID:              id,
		SiteID:          in.SiteID,
		AssetKind:       in.Kind,
		StorageKey:      key,
		FileName:        in.FileName,
		MimeType:        in.MimeType,
		FileSizeBytes:   in.SizeBytes,
		DurationSeconds: in.DurationSeconds,
		UploadStatus:    showcase.UploadReady,
		CreatedAt:       time.Now().UTC(),
	}
	return s.repo.SaveMediaAsset(ctx, asset)
}
