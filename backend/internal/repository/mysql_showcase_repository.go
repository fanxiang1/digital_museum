package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type MySQLShowcaseRepository struct {
	db       *sql.DB
	fallback *InMemoryShowcaseRepository
}

func NewMySQLShowcaseRepository(db *sql.DB) *MySQLShowcaseRepository {
	return &MySQLShowcaseRepository{
		db:       db,
		fallback: NewInMemoryShowcaseRepository(),
	}
}

func (r *MySQLShowcaseRepository) CreateMaterial(ctx context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	if r.db == nil {
		return r.fallback.CreateMaterial(ctx, material)
	}
	if err := r.ensureProfileSite(ctx, material.SiteID); err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	if material.DisplayOrder <= 0 {
		nextOrder, err := r.nextDisplayOrder(ctx, material.SiteID)
		if err != nil {
			return showcase.ShowcaseMaterial{}, err
		}
		material.DisplayOrder = nextOrder
	}

	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO showcase_materials (
			id, site_id, material_type, title, description, status, display_order, media_asset_id, text_body, created_at, updated_at, published_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		material.ID,
		material.SiteID,
		string(material.MaterialType),
		material.Title,
		material.Description,
		string(material.Status),
		material.DisplayOrder,
		nullIfEmpty(material.MediaAssetID),
		material.TextBody,
		material.CreatedAt,
		material.UpdatedAt,
		material.PublishedAt,
	)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	return material, nil
}

func (r *MySQLShowcaseRepository) UpdateMaterial(ctx context.Context, material showcase.ShowcaseMaterial) (showcase.ShowcaseMaterial, error) {
	if r.db == nil {
		return r.fallback.UpdateMaterial(ctx, material)
	}
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE showcase_materials
		 SET material_type = ?, title = ?, description = ?, status = ?, display_order = ?, media_asset_id = ?, text_body = ?, updated_at = ?, published_at = ?
		 WHERE id = ?`,
		string(material.MaterialType),
		material.Title,
		material.Description,
		string(material.Status),
		material.DisplayOrder,
		nullIfEmpty(material.MediaAssetID),
		material.TextBody,
		material.UpdatedAt,
		material.PublishedAt,
		material.ID,
	)
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	if affected == 0 {
		return showcase.ShowcaseMaterial{}, errors.New("material not found")
	}
	return material, nil
}

func (r *MySQLShowcaseRepository) DeleteMaterial(ctx context.Context, materialID string) error {
	if r.db == nil {
		return r.fallback.DeleteMaterial(ctx, materialID)
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM showcase_materials WHERE id = ?`, materialID)
	return err
}

func (r *MySQLShowcaseRepository) GetMaterial(ctx context.Context, materialID string) (showcase.ShowcaseMaterial, error) {
	if r.db == nil {
		return r.fallback.GetMaterial(ctx, materialID)
	}
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			id, site_id, material_type, title, description, status, display_order, media_asset_id, text_body, created_at, updated_at, published_at
		FROM showcase_materials
		WHERE id = ?`,
		materialID,
	)
	material, err := scanMaterial(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return showcase.ShowcaseMaterial{}, errors.New("material not found")
		}
		return showcase.ShowcaseMaterial{}, err
	}
	return material, nil
}

func (r *MySQLShowcaseRepository) ListMaterials(ctx context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, error) {
	if r.db == nil {
		return r.fallback.ListMaterials(ctx, siteID, publishedOnly)
	}
	query := `SELECT
		id, site_id, material_type, title, description, status, display_order, media_asset_id, text_body, created_at, updated_at, published_at
	FROM showcase_materials
	WHERE site_id = ?`
	args := []any{siteID}
	if publishedOnly {
		query += ` AND status = ?`
		args = append(args, string(showcase.StatusPublished))
	}
	query += ` ORDER BY display_order ASC, created_at ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]showcase.ShowcaseMaterial, 0)
	for rows.Next() {
		material, err := scanMaterial(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, material)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MySQLShowcaseRepository) SaveMediaAsset(ctx context.Context, asset showcase.MediaAsset) (showcase.MediaAsset, error) {
	if r.db == nil {
		return r.fallback.SaveMediaAsset(ctx, asset)
	}
	if err := r.ensureProfileSite(ctx, asset.SiteID); err != nil {
		return showcase.MediaAsset{}, err
	}
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO media_assets (
			id, site_id, asset_kind, storage_key, file_name, mime_type, file_size_bytes, duration_seconds, upload_status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		asset.ID,
		asset.SiteID,
		string(asset.AssetKind),
		asset.StorageKey,
		asset.FileName,
		asset.MimeType,
		asset.FileSizeBytes,
		asset.DurationSeconds,
		string(asset.UploadStatus),
		asset.CreatedAt,
	)
	if err != nil {
		return showcase.MediaAsset{}, err
	}
	return asset, nil
}

func (r *MySQLShowcaseRepository) GetMediaAsset(ctx context.Context, mediaAssetID string) (showcase.MediaAsset, error) {
	if r.db == nil {
		return r.fallback.GetMediaAsset(ctx, mediaAssetID)
	}
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			id, site_id, asset_kind, storage_key, file_name, mime_type, file_size_bytes, duration_seconds, upload_status, created_at
		FROM media_assets
		WHERE id = ?`,
		mediaAssetID,
	)
	var asset showcase.MediaAsset
	var assetKind, uploadStatus string
	if err := row.Scan(
		&asset.ID,
		&asset.SiteID,
		&assetKind,
		&asset.StorageKey,
		&asset.FileName,
		&asset.MimeType,
		&asset.FileSizeBytes,
		&asset.DurationSeconds,
		&uploadStatus,
		&asset.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return showcase.MediaAsset{}, errors.New("asset not found")
		}
		return showcase.MediaAsset{}, err
	}
	asset.AssetKind = showcase.MaterialType(assetKind)
	asset.UploadStatus = showcase.UploadStatus(uploadStatus)
	return asset, nil
}

func (r *MySQLShowcaseRepository) ReorderMaterials(ctx context.Context, siteID string, orderedIDs []string) error {
	if r.db == nil {
		return r.fallback.ReorderMaterials(ctx, siteID, orderedIDs)
	}
	if len(orderedIDs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `UPDATE showcase_materials SET display_order = ?, updated_at = ? WHERE id = ? AND site_id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now().UTC()
	for order, id := range orderedIDs {
		if _, err := stmt.ExecContext(ctx, order, now, id, siteID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *MySQLShowcaseRepository) ListMaterialsWithSource(ctx context.Context, siteID string, publishedOnly bool) ([]showcase.ShowcaseMaterial, showcase.ReadSource, error) {
	items, err := r.ListMaterials(ctx, siteID, publishedOnly)
	return items, showcase.ReadSourcePersistence, err
}

func (r *MySQLShowcaseRepository) InvalidateSiteCache(_ context.Context, _ string) error {
	return nil
}

func (r *MySQLShowcaseRepository) Ping(ctx context.Context) error {
	if r.db == nil {
		return nil
	}
	return r.db.PingContext(ctx)
}

func (r *MySQLShowcaseRepository) ensureProfileSite(ctx context.Context, siteID string) error {
	if strings.TrimSpace(siteID) == "" {
		return errors.New("site id required")
	}
	ownerID := fmt.Sprintf("owner-%s", siteID)
	now := time.Now().UTC()
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO profile_sites (id, owner_id, display_name, bio, created_at, updated_at)
		 VALUES (?, ?, ?, '', ?, ?)
		 ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at)`,
		siteID,
		ownerID,
		"Owner "+siteID,
		now,
		now,
	)
	return err
}

func (r *MySQLShowcaseRepository) nextDisplayOrder(ctx context.Context, siteID string) (int, error) {
	var max sql.NullInt64
	if err := r.db.QueryRowContext(ctx, `SELECT MAX(display_order) FROM showcase_materials WHERE site_id = ?`, siteID).Scan(&max); err != nil {
		return 0, err
	}
	if !max.Valid {
		return 0, nil
	}
	return int(max.Int64) + 1, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanMaterial(s scanner) (showcase.ShowcaseMaterial, error) {
	var material showcase.ShowcaseMaterial
	var materialType, status string
	var mediaAssetID sql.NullString
	var publishedAt sql.NullTime
	if err := s.Scan(
		&material.ID,
		&material.SiteID,
		&materialType,
		&material.Title,
		&material.Description,
		&status,
		&material.DisplayOrder,
		&mediaAssetID,
		&material.TextBody,
		&material.CreatedAt,
		&material.UpdatedAt,
		&publishedAt,
	); err != nil {
		return showcase.ShowcaseMaterial{}, err
	}
	material.MaterialType = showcase.MaterialType(materialType)
	material.Status = showcase.MaterialStatus(status)
	if mediaAssetID.Valid {
		material.MediaAssetID = mediaAssetID.String
	}
	if publishedAt.Valid {
		ts := publishedAt.Time
		material.PublishedAt = &ts
	}
	return material, nil
}

func nullIfEmpty(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
