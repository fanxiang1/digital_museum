CREATE TABLE IF NOT EXISTS profile_sites (
  id TEXT PRIMARY KEY,
  owner_id TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  bio TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS media_assets (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES profile_sites(id),
  asset_kind TEXT NOT NULL,
  storage_key TEXT NOT NULL UNIQUE,
  file_name TEXT NOT NULL,
  mime_type TEXT NOT NULL,
  file_size_bytes BIGINT NOT NULL,
  duration_seconds INT NOT NULL DEFAULT 0,
  upload_status TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS showcase_materials (
  id TEXT PRIMARY KEY,
  site_id TEXT NOT NULL REFERENCES profile_sites(id),
  material_type TEXT NOT NULL,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  display_order INT NOT NULL,
  media_asset_id TEXT REFERENCES media_assets(id),
  text_body TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  published_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_showcase_materials_site_status_order
  ON showcase_materials(site_id, status, display_order);

CREATE INDEX IF NOT EXISTS idx_showcase_materials_site_updated
  ON showcase_materials(site_id, updated_at);

CREATE INDEX IF NOT EXISTS idx_media_assets_site_kind
  ON media_assets(site_id, asset_kind);
