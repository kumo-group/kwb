# KWD Database Schema

This package defines the logical schema used by the KWD database. It is the single source of truth for the tables and columns managed by KWD.

The definitions are implemented as Go values rather than being inferred from GORM models. The database layer uses these definitions to describe the expected schema; GORM is used for database operations, not as the schema-definition authority.

## Scope

- The schema is MySQL-oriented.
- `Version` identifies the logical schema version.
- Each table is defined in its own Go file.
- `schema.go` assembles the definitions and exposes the complete schema through `Current`, `Tables`, `Lookup`, and `TableNames`.
- Column order in each definition, and table order in `tables()`, are stable and form part of the serialized schema representation.

This package describes table and column names, logical data types, column lengths, nullability, and each table's primary key. Every table declares `id` as its primary key. It does not describe unique constraints, indexes, foreign keys, defaults, or migration steps. Do not infer that a relationship is enforced by the database merely because columns use corresponding `*_id` names.

## Tables

The tables are grouped below by their role. The order here is conceptual; the canonical schema order is the order returned by `Tables()`.

### Crawl entities and scheduling

| Table | Purpose |
| --- | --- |
| `host` | Host-level crawl state and scheduling timestamps. |
| `url` | URL-level crawl state, scheduling data, score, and content metadata. |
| `seed` | Associates a seed with its entry URL and stores the seed's depth value. |
| `seed_config` | Stores crawl configuration associated with a seed, including fetch interval and maximum depth. |

### Discovery and links

| Table | Purpose |
| --- | --- |
| `discovery` | Records how a target URL was discovered, including its source, associated seed when present, and discovery depth. |
| `link` | Records a link from one URL to another, including anchor text and link type. |

### Crawl execution

| Table | Purpose |
| --- | --- |
| `crawl_run` | Records a crawl run and its aggregate progress counters. |
| `fetch` | Records an individual URL fetch performed during a crawl run, including HTTP and content results. |

### Seed provenance and import

| Table | Purpose |
| --- | --- |
| `seed_source` | Stores source information associated with a seed. |
| `seed_import` | Stores an imported seed file and its aggregate processing status. |
| `seed_import_item` | Stores the per-row input and processing result for an import. |

## Column definitions

All columns below are non-nullable unless marked `NULL`.

### `host`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `int64` | No |
| `host` | `string` | No |
| `status` | `string` | No |
| `fetch_time` | `timestamp` | Yes |
| `next_fetch_time` | `timestamp` | Yes |
| `retries` | `int` | No |
| `score` | `float` | No |
| `metadata` | `json` | Yes |
| `created_at` | `timestamp` | No |
| `updated_at` | `timestamp` | No |

### `url`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `host_id` | `int64` | No |
| `url` | `string` | No |
| `status` | `string` | No |
| `depth` | `int` | No |
| `score` | `float` | No |
| `fetch_time` | `timestamp` | Yes |
| `next_fetch_time` | `timestamp` | Yes |
| `fetch_interval` | `int` | No |
| `retries` | `int` | No |
| `signature` | `string` | Yes |
| `modified_time` | `timestamp` | Yes |
| `metadata` | `json` | Yes |
| `created_at` | `timestamp` | No |
| `updated_at` | `timestamp` | No |

### `seed`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `url_id` | `string` | No |
| `depth` | `int` | No |
| `created_at` | `timestamp` | No |

### `seed_config`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `int64` | No |
| `seed_id` | `string` | No |
| `fetch_interval` | `int` | No |
| `max_depth` | `int` | No |
| `created_at` | `timestamp` | No |
| `updated_at` | `timestamp` | No |

### `seed_source`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `seed_id` | `string` | No |
| `seed_name` | `string` | No |
| `seed_url` | `string` | No |
| `category` | `string` | No |
| `source_file` | `string` | No |

### `discovery`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `target_url_id` | `string` | No |
| `source_url_id` | `string` | Yes |
| `seed_id` | `string` | Yes |
| `source_type` | `string` | No |
| `source_key` | `string` | No |
| `depth` | `int` | No |
| `discovered_at` | `timestamp` | No |
| `metadata` | `json` | Yes |

### `link`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `source_url_id` | `string` | No |
| `target_url_id` | `string` | No |
| `anchor` | `string` | Yes |
| `link_type` | `string` | No |
| `discovered_at` | `timestamp` | No |
| `metadata` | `json` | Yes |

### `crawl_run`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `status` | `string` | No |
| `started_at` | `timestamp` | No |
| `completed_at` | `timestamp` | Yes |
| `total` | `int64` | No |
| `processed` | `int64` | No |
| `success` | `int64` | No |
| `failed` | `int64` | No |
| `metadata` | `json` | Yes |
| `created_at` | `timestamp` | No |

### `fetch`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `run_id` | `string` | No |
| `url_id` | `string` | No |
| `status` | `string` | No |
| `http_status` | `int` | No |
| `fetch_time` | `timestamp` | No |
| `duration` | `int64` | No |
| `content_type` | `string` | Yes |
| `content_length` | `int64` | No |
| `content_hash` | `string` | Yes |
| `error` | `string` | Yes |
| `metadata` | `json` | Yes |
| `created_at` | `timestamp` | No |

### `seed_import`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `batch_no` | `string` | No |
| `file_name` | `string` | No |
| `file_path` | `string` | No |
| `file_size` | `int64` | No |
| `status` | `string` | No |
| `total` | `int64` | No |
| `processed` | `int64` | No |
| `success` | `int64` | No |
| `failed` | `int64` | No |
| `created_at` | `timestamp` | No |
| `completed_at` | `timestamp` | Yes |

### `seed_import_item`

| Column | Type | Nullable |
| --- | --- | --- |
| `id` | `string` | No |
| `import_id` | `string` | No |
| `row_no` | `int64` | No |
| `url` | `string` | No |
| `host` | `string` | No |
| `source_type` | `string` | No |
| `source_key` | `string` | No |
| `seed_id` | `string` | Yes |
| `status` | `string` | No |
| `error` | `string` | Yes |
| `raw_data` | `json` | No |
| `created_at` | `timestamp` | No |
| `processed_at` | `timestamp` | Yes |

## Logical types

| Type | Meaning |
| --- | --- |
| `string` | String value |
| `int` | Integer value |
| `int64` | 64-bit integer value |
| `float` | Floating-point value |
| `bool` | Boolean value |
| `timestamp` | Time value |
| `json` | JSON value |

The concrete MySQL column representation is determined by the database implementation. Consumers should use these logical types rather than assuming a physical SQL type from this document.

## Depth and configuration fields

The current schema contains depth-related fields at three levels:

- `seed.depth` is stored on the seed record.
- `discovery.depth` is stored on an individual discovery record, allowing distinct discovery records to retain their own depth values.
- `url.depth` is stored on the URL record as URL-level crawl data.

`seed_config.max_depth` stores the maximum depth configured for a seed. These fields are documented separately; their runtime update and precedence rules belong to the crawl logic, not to the schema definition itself.

The seed fetch interval is stored in `seed_config.fetch_interval`. The `host` table does not define a fetch interval column.

## Schema API

- `Version`: current logical schema version.
- `Current()`: returns the complete schema, including its version.
- `Tables()`: returns all table definitions in canonical order.
- `Lookup(name)`: looks up a table definition by name.
- `TableNames()`: returns table names in canonical order.

When adding or changing a table, update its dedicated definition file and ensure it is included in `tables()` in `schema.go`. Keep this README synchronized with the Go definitions.