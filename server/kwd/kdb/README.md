# KDB

KDB is the database access layer for KWD. It provides the database connection lifecycle, the data-store interfaces used by KWD, the corresponding record models, and the database schema initialization logic.

The package currently has a MySQL implementation. Database operations are exposed through the `DataBase` and `Store` interfaces so callers do not need to depend directly on the MySQL implementation.

## Responsibilities

KDB is responsible for:

- Creating a database implementation from the KWD database configuration.
- Opening and closing database connections.
- Exposing the names of tables already present in the connected database.
- Providing CRUD and list operations for KWD records.
- Initializing missing KWD tables from the package schema and checking the expected columns of existing tables.

KDB does not create the database itself, and opening a connection does not initialize or modify the schema.

## Package layout

| File or directory | Responsibility |
| --- | --- |
| `api.go` | Public `DataBase` interface. |
| `database.go` | Database implementation factory and configuration checks. |
| `initialize.go`, `initialize_mysql.go` | Explicit schema initialization entry point and MySQL implementation. |
| `mysql.go` | MySQL connection lifecycle and database metadata. |
| `model.go` | Persistent record models and their table mappings. |
| `store.go` | Composition of the business data-store interfaces. |
| `query.go` | Query filters and pagination parameters for list operations. |
| `seed.go`, `seed_import.go`, `host.go`, `url.go`, `discovery.go`, `link.go`, `crawl_run.go`, `fetch.go` | Store interfaces grouped by record domain. |
| `mysql_*.go` | MySQL implementations of the store operations. |
| `schema/` | Canonical logical schema definitions and schema documentation. |

## Database lifecycle

### Create and open

Use `CreateDatabase` to select a database implementation from `config.DatabaseConfig`. It validates the configuration and returns an implementation; it does not connect to the database.

Call `Open` to establish the connection:

- The current implementation accepts a `mysql:` link whose suffix is a MySQL DSN.
- The DSN must specify a database name.
- KDB connects to the existing database, verifies the connection, and reads the names of its existing tables.
- `Open` does not create the database, create tables, or run schema initialization.

After opening, `DBName` returns the connected database name and `Tables` returns a copy of the table names read when the connection was opened. Call `Close` to release the connection pool. Closing an already closed database is safe.

### Initialize the schema

Schema initialization is an explicit operation, separate from the `DataBase` connection lifecycle:

```go
status := kdb.Initialize(conf)
```

`Initialize` establishes its own connection, initializes the schema, and closes that connection before returning. It currently supports MySQL.

For each table in the canonical schema:

1. If the table does not exist, KDB creates it from the schema definition, including its declared primary key.
2. If the table already exists, KDB checks that the expected columns are present and that their database types and nullability match the schema.

Initialization is not a general migration system. It does not alter existing tables or reconcile arbitrary schema differences. It does not create the database; the target database must already exist and be accessible.

## Data access

The public `DataBase` interface embeds `Store` and also exposes:

- `Open` and `Close` for connection management.
- `DBName` for the connected database name.
- `Tables` for the existing table names discovered at open time.

`Store` combines the domain-specific store interfaces:

| Store | Records |
| --- | --- |
| `SeedStore` | Seeds, seed sources, and seed configurations. |
| `SeedImportStore` | Seed import batches and their individual items. |
| `HostStore` | Hosts. |
| `URLStore` | URLs. |
| `DiscoveryStore` | URL discovery records. |
| `LinkStore` | Links between URLs. |
| `CrawlRunStore` | Crawl runs. |
| `FetchStore` | Fetch results. |

Operations accept a `context.Context`. List methods accept the corresponding query type from `query.go` and return the matching records, the total number of matching records, and an error. Query types provide domain filters plus `Limit` and `Offset`; a non-positive limit does not apply a limit.

The MySQL store implementation uses GORM for database operations. KDB models and store interfaces are the application-facing API; callers should not need to issue GORM queries themselves.

## Models and identifiers

Persistent records are defined in `model.go`. Each model explicitly maps to its table through `TableName()`.

All records use an application-supplied primary-key value; database auto-increment is disabled. `Host.ID` and `SeedConfig.ID` are `int64`; the other model IDs are strings.

Optional values are represented with pointers where absence must be preserved. JSON-valued fields use `json.RawMessage`.

## Schema source of truth

The `schema/` package is the single source of truth for the logical database schema. It defines the managed tables, columns, logical data types, lengths, nullability, and each table's primary key.

The schema is maintained independently from the GORM models. The models describe records used by the data-access layer; they are not used to infer or generate the canonical schema.

See [schema/README.md](schema/README.md) for the table definitions, column details, logical types, and schema maintenance rules. When changing a managed table or column, update the corresponding schema definition first and keep the model and this documentation consistent with it.

The current schema contains these tables:

- `host`, `url`
- `seed`, `seed_config`, `seed_source`
- `discovery`, `link`
- `crawl_run`, `fetch`
- `seed_import`, `seed_import_item`

The schema describes primary keys, but does not currently define unique constraints, indexes, foreign keys, defaults, or migration steps. A column name such as `seed_id` or `url_id` does not by itself imply a database-enforced foreign key.