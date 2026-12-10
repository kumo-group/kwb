// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
	"github.com/lib/pq"
)

// postgres implements the DataBase interface.
type postgres struct {
	mu     sync.RWMutex
	db     *sql.DB
	name   string
	tables []string
}

// Open establishes a connection to the target PostgreSQL database.
func (p *postgres) Open(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.db != nil {
		return status.FailedPreconditionErrorf("database is already open")
	}

	// 1. Parse the PostgreSQL connection URL.
	u, err := parsePostgresURL(conf.Link)
	if err != nil {
		return status.InvalidArgumentErrorf("invalid PostgreSQL link: %v", err)
	}

	name := strings.TrimPrefix(u.Path, "/")
	if name == "" || strings.Contains(name, "/") {
		return status.InvalidArgumentErrorf("invalid PostgreSQL database name")
	}

	// 2. Connect to the PostgreSQL server through the default database.
	adminURL := *u
	adminURL.Path = "/postgres"
	adminURL.RawPath = ""

	adminDB, err := sql.Open("postgres", adminURL.String())
	if err != nil {
		return status.InternalErrorf("open PostgreSQL server connection: %v", err)
	}
	defer adminDB.Close()

	if err := adminDB.Ping(); err != nil {
		return status.UnavailableErrorf("connect to PostgreSQL server: %v", err)
	}

	// 3. Check whether the target database exists.
	var exists bool
	err = adminDB.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)",
		name,
	).Scan(&exists)
	if err != nil {
		return status.InternalErrorf("check PostgreSQL database: %v", err)
	}

	// 4. Create the target database if it does not exist.
	if !exists {
		query := "CREATE DATABASE " + pq.QuoteIdentifier(name)
		if _, err := adminDB.Exec(query); err != nil {
			// Another process may have created the database after our check.
			var pqErr *pq.Error
			if !errors.As(err, &pqErr) || pqErr.Code != "42P04" {
				return status.InternalErrorf(
					"create PostgreSQL database %q: %v", name, err,
				)
			}
		}
	}

	// 5. Connect to the target database.
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		return status.InternalErrorf("open PostgreSQL database: %v", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return status.UnavailableErrorf(
			"connect to PostgreSQL database %q: %v", name, err,
		)
	}

	// 6. Load existing tables in the public schema.
	tables, err := listPostgresTables(db)
	if err != nil {
		_ = db.Close()
		return status.InternalErrorf("list PostgreSQL tables: %v", err)
	}

	// 7. Store database state.
	p.db = db
	p.name = name
	p.tables = tables

	return status.OkStatus()
}

// listPostgresTables returns the existing table names in the public schema.
func listPostgresTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'
		  AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

// Close closes the PostgreSQL database.
func (p *postgres) Close() status.Status {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.db == nil {
		return status.OkStatus()
	}

	err := p.db.Close()

	p.db = nil
	p.name = ""
	p.tables = nil

	if err != nil {
		return status.InternalErrorf("close PostgreSQL database: %v", err)
	}

	return status.OkStatus()
}

// DBName returns the database name.
func (p *postgres) DBName() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.name
}

// Tables returns the database table names.
func (p *postgres) Tables() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return append([]string(nil), p.tables...)
}

// parsePostgresURL parses the KWD PostgreSQL connection link.
func parsePostgresURL(link string) (*url.URL, error) {
	link = strings.TrimSpace(link)

	// Normalize the postgres: prefix to a standard PostgreSQL URL.
	if strings.HasPrefix(link, "postgres:") {
		link = strings.TrimPrefix(link, "postgres:")
		if strings.HasPrefix(link, "//") {
			link = "postgres:" + link
		}
	}

	u, err := url.Parse(link)
	if err != nil {
		return nil, fmt.Errorf("parse URL: %w", err)
	}

	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return nil, fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}

	if u.Host == "" {
		return nil, fmt.Errorf("PostgreSQL host is missing")
	}

	return u, nil
}

// acquire holds a read lock for the duration of a database operation.
// This prevents Close from closing the connection while an operation is running.
func (p *postgres) acquire() (*sql.DB, func(), error) {
	p.mu.RLock()

	if p.db == nil {
		p.mu.RUnlock()
		return nil, nil, fmt.Errorf("PostgreSQL database is not open")
	}

	return p.db, p.mu.RUnlock, nil
}

func postgresPlaceholders(start, count int) string {
	values := make([]string, count)
	for i := range values {
		values[i] = fmt.Sprintf("$%d", start+i)
	}
	return strings.Join(values, ", ")
}

func postgresPagination(limit, offset int, args *[]any) string {
	var parts []string

	if limit > 0 {
		*args = append(*args, limit)
		parts = append(parts, fmt.Sprintf("LIMIT $%d", len(*args)))
	}

	if offset > 0 {
		*args = append(*args, offset)
		parts = append(parts, fmt.Sprintf("OFFSET $%d", len(*args)))
	}

	return strings.Join(parts, " ")
}

func postgresCount(
	ctx context.Context,
	db *sql.DB,
	query string,
	args []any,
) (int64, error) {
	var total int64
	err := db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}

// -----------------------------------------------------------------------------
// Seed
// -----------------------------------------------------------------------------

func (p *postgres) CreateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("seed is nil")
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create seed transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO "seed" ("id", "host_id", "host", "url", "depth")
		VALUES ($1, $2, $3, $4, $5)
	`,
		seed.ID,
		seed.HostID,
		seed.Host,
		seed.URL,
		seed.Depth,
	)
	if err != nil {
		return fmt.Errorf("insert seed: %w", err)
	}

	if err := postgresInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create seed transaction: %w", err)
	}

	return nil
}

func postgresInsertSeedSources(
	ctx context.Context,
	tx *sql.Tx,
	seedID string,
	sources []SeedSource,
) error {
	if len(sources) == 0 {
		return nil
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO "seed_source"
			("seed_id", "seed_name", "seed_url", "category", "source_file")
		VALUES ($1, $2, $3, $4, $5)
	`)
	if err != nil {
		return fmt.Errorf("prepare seed source insert: %w", err)
	}
	defer stmt.Close()

	for _, source := range sources {
		_, err := stmt.ExecContext(
			ctx,
			seedID,
			source.SeedName,
			source.SeedURL,
			source.Category,
			source.SourceFile,
		)
		if err != nil {
			return fmt.Errorf("insert seed source: %w", err)
		}
	}

	return nil
}

func (p *postgres) UpdateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("seed is nil")
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update seed transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		UPDATE "seed"
		SET "host_id" = $1,
		    "host" = $2,
		    "url" = $3,
		    "depth" = $4
		WHERE "id" = $5
	`,
		seed.HostID,
		seed.Host,
		seed.URL,
		seed.Depth,
		seed.ID,
	)
	if err != nil {
		return fmt.Errorf("update seed: %w", err)
	}

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM "seed_source" WHERE "seed_id" = $1`,
		seed.ID,
	); err != nil {
		return fmt.Errorf("delete existing seed sources: %w", err)
	}

	if err := postgresInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update seed transaction: %w", err)
	}

	return nil
}

func (p *postgres) GetSeed(ctx context.Context, id string) (*Seed, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	seed := &Seed{}
	err = db.QueryRowContext(ctx, `
		SELECT "id", "host_id", "host", "url", "depth"
		FROM "seed"
		WHERE "id" = $1
		LIMIT 1
	`, id).Scan(
		&seed.ID,
		&seed.HostID,
		&seed.Host,
		&seed.URL,
		&seed.Depth,
	)
	if err != nil {
		return nil, err
	}

	seed.Sources, err = postgresListSeedSources(ctx, db, id)
	if err != nil {
		return nil, err
	}

	return seed, nil
}

func (p *postgres) ListSeeds(
	ctx context.Context,
	query SeedQuery,
) ([]Seed, int64, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.Host != "" {
		args = append(args, query.Host)
		conditions = append(conditions, fmt.Sprintf(`"host" = $%d`, len(args)))
	}
	if query.URL != "" {
		args = append(args, query.URL)
		conditions = append(conditions, fmt.Sprintf(`"url" = $%d`, len(args)))
	}
	if query.Depth != nil {
		args = append(args, *query.Depth)
		conditions = append(conditions, fmt.Sprintf(`"depth" = $%d`, len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := postgresCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seeds: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := postgresPagination(query.Limit, query.Offset, &listArgs)

	rows, err := db.QueryContext(ctx, `
		SELECT "id", "host_id", "host", "url", "depth"
		FROM "seed"`+where+`
		ORDER BY "id"
		`+pagination,
		listArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list seeds: %w", err)
	}
	defer rows.Close()

	seeds := make([]Seed, 0)
	for rows.Next() {
		var seed Seed
		if err := rows.Scan(
			&seed.ID,
			&seed.HostID,
			&seed.Host,
			&seed.URL,
			&seed.Depth,
		); err != nil {
			return nil, 0, err
		}
		seeds = append(seeds, seed)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return seeds, total, nil
}

func (p *postgres) DeleteSeed(ctx context.Context, id string) error {
	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete seed transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM "seed_source" WHERE "seed_id" = $1`,
		id,
	); err != nil {
		return fmt.Errorf("delete seed sources: %w", err)
	}

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM "seed" WHERE "id" = $1`,
		id,
	); err != nil {
		return fmt.Errorf("delete seed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete seed transaction: %w", err)
	}

	return nil
}

func (p *postgres) ListSeedSources(
	ctx context.Context,
	seedID string,
) ([]SeedSource, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	return postgresListSeedSources(ctx, db, seedID)
}

func postgresListSeedSources(
	ctx context.Context,
	db *sql.DB,
	seedID string,
) ([]SeedSource, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT "seed_id", "seed_name", "seed_url", "category", "source_file"
		FROM "seed_source"
		WHERE "seed_id" = $1
		ORDER BY "seed_name", "seed_url", "category", "source_file"
	`, seedID)
	if err != nil {
		return nil, fmt.Errorf("list seed sources: %w", err)
	}
	defer rows.Close()

	sources := make([]SeedSource, 0)
	for rows.Next() {
		var source SeedSource
		if err := rows.Scan(
			&source.SeedID,
			&source.SeedName,
			&source.SeedURL,
			&source.Category,
			&source.SourceFile,
		); err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sources, nil
}

// -----------------------------------------------------------------------------
// Seed import
// -----------------------------------------------------------------------------

func (p *postgres) CreateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("seed import is nil")
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	_, err = db.ExecContext(ctx, `
		INSERT INTO "seed_import" (
			"id", "batch_no", "file_name", "file_path", "file_size",
			"status", "total", "processed", "success", "failed",
			"created_at", "completed_at"
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`,
		item.ID,
		item.BatchNo,
		item.FileName,
		item.FilePath,
		item.FileSize,
		item.Status,
		item.Total,
		item.Processed,
		item.Success,
		item.Failed,
		item.CreatedAt,
		item.CompletedAt,
	)
	if err != nil {
		return fmt.Errorf("insert seed import: %w", err)
	}

	return nil
}

func (p *postgres) UpdateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("seed import is nil")
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	_, err = db.ExecContext(ctx, `
		UPDATE "seed_import"
		SET "batch_no" = $1,
		    "file_name" = $2,
		    "file_path" = $3,
		    "file_size" = $4,
		    "status" = $5,
		    "total" = $6,
		    "processed" = $7,
		    "success" = $8,
		    "failed" = $9,
		    "created_at" = $10,
		    "completed_at" = $11
		WHERE "id" = $12
	`,
		item.BatchNo,
		item.FileName,
		item.FilePath,
		item.FileSize,
		item.Status,
		item.Total,
		item.Processed,
		item.Success,
		item.Failed,
		item.CreatedAt,
		item.CompletedAt,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("update seed import: %w", err)
	}

	return nil
}

func (p *postgres) GetImport(ctx context.Context, id string) (*SeedImport, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	item := &SeedImport{}
	err = db.QueryRowContext(ctx, `
		SELECT "id", "batch_no", "file_name", "file_path", "file_size",
		       "status", "total", "processed", "success", "failed",
		       "created_at", "completed_at"
		FROM "seed_import"
		WHERE "id" = $1
		LIMIT 1
	`, id).Scan(
		&item.ID,
		&item.BatchNo,
		&item.FileName,
		&item.FilePath,
		&item.FileSize,
		&item.Status,
		&item.Total,
		&item.Processed,
		&item.Success,
		&item.Failed,
		&item.CreatedAt,
		&item.CompletedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (p *postgres) ListImports(
	ctx context.Context,
	query SeedImportQuery,
) ([]SeedImport, int64, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.BatchNo != "" {
		args = append(args, query.BatchNo)
		conditions = append(conditions, fmt.Sprintf(`"batch_no" = $%d`, len(args)))
	}
	if query.Status != "" {
		args = append(args, query.Status)
		conditions = append(conditions, fmt.Sprintf(`"status" = $%d`, len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := postgresCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed_import"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seed imports: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := postgresPagination(query.Limit, query.Offset, &listArgs)

	rows, err := db.QueryContext(ctx, `
		SELECT "id", "batch_no", "file_name", "file_path", "file_size",
		       "status", "total", "processed", "success", "failed",
		       "created_at", "completed_at"
		FROM "seed_import"`+where+`
		ORDER BY "created_at" DESC, "id"
		`+pagination,
		listArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list seed imports: %w", err)
	}
	defer rows.Close()

	items := make([]SeedImport, 0)
	for rows.Next() {
		var item SeedImport
		if err := rows.Scan(
			&item.ID,
			&item.BatchNo,
			&item.FileName,
			&item.FilePath,
			&item.FileSize,
			&item.Status,
			&item.Total,
			&item.Processed,
			&item.Success,
			&item.Failed,
			&item.CreatedAt,
			&item.CompletedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// -----------------------------------------------------------------------------
// Seed import item
// -----------------------------------------------------------------------------

func (p *postgres) CreateImportItems(
	ctx context.Context,
	items []SeedImportItem,
) error {
	if len(items) == 0 {
		return nil
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create import items transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO "seed_import_item" (
			"id", "import_id", "row_no", "url", "host",
			"source_type", "source_key", "seed_id", "status",
			"error", "raw_data", "created_at", "processed_at"
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11::jsonb, $12, $13
		)
	`)
	if err != nil {
		return fmt.Errorf("prepare import item insert: %w", err)
	}
	defer stmt.Close()

	for _, item := range items {
		if len(item.RawData) > 0 && !json.Valid(item.RawData) {
			return fmt.Errorf(
				"import item %q has invalid raw_data JSON",
				item.ID,
			)
		}

		rawData := item.RawData
		if len(rawData) == 0 {
			rawData = json.RawMessage("null")
		}

		_, err := stmt.ExecContext(
			ctx,
			item.ID,
			item.ImportID,
			item.RowNo,
			item.URL,
			item.Host,
			item.SourceType,
			item.SourceKey,
			item.SeedID,
			item.Status,
			item.Error,
			string(rawData),
			item.CreatedAt,
			item.ProcessedAt,
		)
		if err != nil {
			return fmt.Errorf("insert import item %q: %w", item.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create import items transaction: %w", err)
	}

	return nil
}

func (p *postgres) UpdateImportItem(
	ctx context.Context,
	item *SeedImportItem,
) error {
	if item == nil {
		return fmt.Errorf("seed import item is nil")
	}

	if len(item.RawData) > 0 && !json.Valid(item.RawData) {
		return fmt.Errorf("import item %q has invalid raw_data JSON", item.ID)
	}

	db, release, err := p.acquire()
	if err != nil {
		return err
	}
	defer release()

	rawData := item.RawData
	if len(rawData) == 0 {
		rawData = json.RawMessage("null")
	}

	_, err = db.ExecContext(ctx, `
		UPDATE "seed_import_item"
		SET "import_id" = $1,
		    "row_no" = $2,
		    "url" = $3,
		    "host" = $4,
		    "source_type" = $5,
		    "source_key" = $6,
		    "seed_id" = $7,
		    "status" = $8,
		    "error" = $9,
		    "raw_data" = $10::jsonb,
		    "created_at" = $11,
		    "processed_at" = $12
		WHERE "id" = $13
	`,
		item.ImportID,
		item.RowNo,
		item.URL,
		item.Host,
		item.SourceType,
		item.SourceKey,
		item.SeedID,
		item.Status,
		item.Error,
		string(rawData),
		item.CreatedAt,
		item.ProcessedAt,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("update seed import item: %w", err)
	}

	return nil
}

func (p *postgres) GetImportItem(
	ctx context.Context,
	id string,
) (*SeedImportItem, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	item := &SeedImportItem{}
	var rawData []byte

	err = db.QueryRowContext(ctx, `
		SELECT "id", "import_id", "row_no", "url", "host",
		       "source_type", "source_key", "seed_id", "status",
		       "error", "raw_data", "created_at", "processed_at"
		FROM "seed_import_item"
		WHERE "id" = $1
		LIMIT 1
	`, id).Scan(
		&item.ID,
		&item.ImportID,
		&item.RowNo,
		&item.URL,
		&item.Host,
		&item.SourceType,
		&item.SourceKey,
		&item.SeedID,
		&item.Status,
		&item.Error,
		&rawData,
		&item.CreatedAt,
		&item.ProcessedAt,
	)
	if err != nil {
		return nil, err
	}

	item.RawData = json.RawMessage(rawData)
	return item, nil
}

func (p *postgres) ListImportItems(
	ctx context.Context,
	query SeedImportItemQuery,
) ([]SeedImportItem, int64, error) {
	db, release, err := p.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.ImportID != "" {
		args = append(args, query.ImportID)
		conditions = append(conditions, fmt.Sprintf(`"import_id" = $%d`, len(args)))
	}
	if query.Status != "" {
		args = append(args, query.Status)
		conditions = append(conditions, fmt.Sprintf(`"status" = $%d`, len(args)))
	}
	if query.SourceType != "" {
		args = append(args, query.SourceType)
		conditions = append(conditions, fmt.Sprintf(`"source_type" = $%d`, len(args)))
	}
	if query.SourceKey != "" {
		args = append(args, query.SourceKey)
		conditions = append(conditions, fmt.Sprintf(`"source_key" = $%d`, len(args)))
	}
	if query.Host != "" {
		args = append(args, query.Host)
		conditions = append(conditions, fmt.Sprintf(`"host" = $%d`, len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := postgresCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed_import_item"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seed import items: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := postgresPagination(query.Limit, query.Offset, &listArgs)

	rows, err := db.QueryContext(ctx, `
		SELECT "id", "import_id", "row_no", "url", "host",
		       "source_type", "source_key", "seed_id", "status",
		       "error", "raw_data", "created_at", "processed_at"
		FROM "seed_import_item"`+where+`
		ORDER BY "row_no", "id"
		`+pagination,
		listArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list seed import items: %w", err)
	}
	defer rows.Close()

	items := make([]SeedImportItem, 0)
	for rows.Next() {
		var item SeedImportItem
		var rawData []byte

		if err := rows.Scan(
			&item.ID,
			&item.ImportID,
			&item.RowNo,
			&item.URL,
			&item.Host,
			&item.SourceType,
			&item.SourceKey,
			&item.SeedID,
			&item.Status,
			&item.Error,
			&rawData,
			&item.CreatedAt,
			&item.ProcessedAt,
		); err != nil {
			return nil, 0, err
		}

		item.RawData = json.RawMessage(rawData)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

var _ DataBase = (*postgres)(nil)
