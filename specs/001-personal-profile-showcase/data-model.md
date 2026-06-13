# Data Model: Personal Profile Showcase Site

## Entity: ProfileSite

Represents the top-level personal website configuration.

### Fields
- `id` (UUID, required)
- `owner_id` (string, required, unique)
- `display_name` (string, required, 1-100 chars)
- `bio` (string, optional, max 1000 chars)
- `created_at` (datetime, required)
- `updated_at` (datetime, required)

### Validation Rules
- `owner_id` uniquely maps to exactly one managed site in v1.
- `display_name` cannot be empty.

## Entity: ShowcaseMaterial

Represents a single item shown in "Personal Style".

### Fields
- `id` (UUID, required)
- `site_id` (UUID, required, FK -> ProfileSite.id)
- `material_type` (enum: `photo` | `video` | `text`, required)
- `title` (string, required, 1-120 chars)
- `description` (string, optional, max 1000 chars)
- `status` (enum: `draft` | `published`, required)
- `display_order` (integer, required, >= 0)
- `media_asset_id` (UUID, optional, FK -> MediaAsset.id, required for photo/video)
- `text_body` (text, optional, required for text type)
- `created_at` (datetime, required)
- `updated_at` (datetime, required)
- `published_at` (datetime, optional)

### Validation Rules
- `photo` and `video` require `media_asset_id`; `text` requires `text_body`.
- `display_order` must be unique within same `site_id` among published materials.
- `title` required for all material types.
- Only owner role can mutate records.

### State Transitions
- `draft` -> `published` (explicit publish action by owner)
- `published` -> `draft` (owner unpublish action)
- Any state -> deleted (soft-delete preferred for auditability in v1.1+, hard delete acceptable for v1)

## Entity: MediaAsset

Represents uploaded binary media linked to showcase material.

### Fields
- `id` (UUID, required)
- `site_id` (UUID, required, FK -> ProfileSite.id)
- `asset_kind` (enum: `photo` | `video`, required)
- `storage_key` (string, required, unique)
- `file_name` (string, required)
- `mime_type` (string, required)
- `file_size_bytes` (integer, required)
- `duration_seconds` (integer, optional; required for video)
- `upload_status` (enum: `pending` | `ready` | `failed`, required)
- `created_at` (datetime, required)

### Validation Rules
- Photo size must be <= 20MB.
- Video duration must be < 300 seconds.
- Unsupported MIME types are rejected.
- Material cannot be published when linked media is not `ready`.

## Relationships

- `ProfileSite (1) -> (N) ShowcaseMaterial`
- `ProfileSite (1) -> (N) MediaAsset`
- `ShowcaseMaterial (0..1) -> (1) MediaAsset` for media-based material types

## Query/Access Patterns

- Public listing: fetch published materials by `site_id` ordered by `display_order`.
- Owner dashboard: fetch all materials by `site_id`, filter by `status`, sort by `updated_at` or `display_order`.
- Publish action: transactionally verify ownership, validation status, and update `status/published_at`.
