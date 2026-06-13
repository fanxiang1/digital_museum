# Data Model: Redis + MySQL Storage Migration

## Entity: ShowcaseMaterialRecord (MySQL)

Durable canonical material record used for all owner writes and authoritative reads.

### Fields
- `id` (string, required, primary key)
- `site_id` (string, required, indexed)
- `material_type` (enum: `photo` | `video` | `text`, required)
- `title` (string, required)
- `description` (string, optional)
- `status` (enum: `draft` | `published`, required)
- `display_order` (integer, required)
- `media_asset_id` (string, optional)
- `text_body` (string, optional)
- `created_at` (datetime, required)
- `updated_at` (datetime, required)
- `published_at` (datetime, optional)

### Validation Rules
- Owner write operations must persist here before any cache updates.
- Public listing queries only include rows with `status=published`.
- `display_order` is deterministic for published list output.

## Entity: MediaAssetRecord (MySQL)

Durable metadata record for uploaded media assets referenced by materials.

### Fields
- `id` (string, required, primary key)
- `site_id` (string, required, indexed)
- `asset_kind` (enum: `photo` | `video`, required)
- `storage_key` (string, required, unique)
- `file_name` (string, required)
- `mime_type` (string, required)
- `file_size_bytes` (integer, required)
- `duration_seconds` (integer, optional)
- `upload_status` (enum: `pending` | `ready` | `failed`, required)
- `created_at` (datetime, required)

### Validation Rules
- Media constraints (size/duration/type) are validated before persistent save.
- Materials referencing media must satisfy readiness constraints before publish.

## Entity: ShowcaseReadCache (Redis)

Cached read model keyed by site and audience/query scope.

### Fields
- `cache_key` (string, required, primary identifier in cache namespace)
- `payload` (serialized read model, required)
- `ttl_seconds` (integer, required)
- `cached_at` (datetime, implicit metadata)

### Validation Rules
- Cache entries are non-authoritative; stale/missing entries must not block correct reads.
- Cache keys must separate public published reads from owner reads to prevent visibility leakage.
- Cache entries are invalidated or refreshed after owner write paths affecting corresponding views.

## Entity: StorageOperationMetric

Operational telemetry event/metric model for migration observability.

### Fields
- `operation` (enum: `cache_hit` | `cache_miss` | `cache_fallback` | `cache_write_error` | `db_error`)
- `site_id` (string, optional)
- `request_path` (string, required)
- `outcome` (enum: `success` | `failure`)
- `occurred_at` (datetime, required)

### Validation Rules
- Metrics/logs must support calculation of cache hit ratio and fallback rate.
- Error events must include enough context for diagnosis without leaking sensitive data.

## Relationships

- `ShowcaseMaterialRecord (N) -> (0..1) MediaAssetRecord`
- `ShowcaseReadCache` entries are derived from one or more `ShowcaseMaterialRecord` rows
- `StorageOperationMetric` is emitted from both cache and persistence access flows

## State Transitions

- Owner lifecycle transitions remain unchanged: `draft <-> published`, delete terminal state
- Cache lifecycle:
  - `miss` -> load from MySQL -> `set`
  - `hit` -> serve cached payload
  - `write event` -> invalidate/refresh affected keys
  - `cache unavailable` -> fallback to MySQL without blocking response correctness
