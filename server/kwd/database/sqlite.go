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
	"fmt"
	"strings"
	"sync"
	"time"
	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
	_ "modernc.org/sqlite"
)

// sqlite implements the DataBase interface.
type sqlite struct {
	mu     sync.RWMutex
	db     *sql.DB
	name   string
	tables []string
}

// Open establishes a connection to the target SQLite database.
func (s *sqlite) Open(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	link := strings.TrimSpace(conf.Link)
	if !strings.HasPrefix(link, "sqlite:") {
		return status.InvalidArgumentErrorf("invalid SQLite link")
	}

	dsn := strings.TrimPrefix(link, "sqlite:")
	if dsn == "" {
		return status.InvalidArgumentErrorf("SQLite database path is empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.db != nil {
		return status.FailedPreconditionErrorf("database is already open")
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return status.InternalErrorf("open SQLite database: %v", err)
	}

	// An in-memory database belongs to a physical connection.
	// Keep a single connection so the database remains consistent.
	if dsn == ":memory:" {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return status.UnavailableErrorf("connect to SQLite database: %v", err)
	}

	// Load existing table names.
	tables, err := listSQLiteTables(db)
	if err != nil {
		_ = db.Close()
		return status.InternalErrorf("list SQLite tables: %v", err)
	}

	s.db = db
	s.name = dsn
	s.tables = tables

	return status.OkStatus()
}

// listSQLiteTables returns the existing user table names.
func listSQLiteTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`
		SELECT name
		FROM sqlite_schema
		WHERE type = 'table'
		  AND name NOT LIKE 'sqlite_%'
		ORDER BY name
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

// Close closes the SQLite database.
func (s *sqlite) Close() status.Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.db == nil {
		return status.OkStatus()
	}

	err := s.db.Close()

	s.db = nil
	s.name = ""
	s.tables = nil

	if err != nil {
		return status.InternalErrorf("close SQLite database: %v", err)
	}

	return status.OkStatus()
}

// DBName returns the database name.
func (s *sqlite) DBName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.name
}

// Tables returns the database table names.
func (s *sqlite) Tables() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return append([]string(nil), s.tables...)
}

// acquire holds a read lock until the database operation completes.
// Close therefore cannot close the connection during an active operation.
func (s *sqlite) acquire() (*sql.DB, func(), error) {
	s.mu.RLock()

	if s.db == nil {
		s.mu.RUnlock()
		return nil, nil, fmt.Errorf("SQLite database is not open")
	}

	return s.db, s.mu.RUnlock, nil
}

func sqlitePagination(limit, offset int, args *[]any) string {
	var parts []string

	if limit > 0 {
		*args = append(*args, limit)
		parts = append(parts, "LIMIT ?")
	}

	if offset > 0 {
		if limit <= 0 {
			parts = append(parts, "LIMIT -1")
		}
		*args = append(*args, offset)
		parts = append(parts, "OFFSET ?")
	}

	return strings.Join(parts, " ")
}

func sqliteCount(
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

func (s *sqlite) CreateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("seed is nil")
	}

	db, release, err := s.acquire()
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
		VALUES (?, ?, ?, ?, ?)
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

	if err := sqliteInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create seed transaction: %w", err)
	}

	return nil
}

func sqliteInsertSeedSources(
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
		VALUES (?, ?, ?, ?, ?)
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

func (s *sqlite) UpdateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("seed is nil")
	}

	db, release, err := s.acquire()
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
		SET "host_id" = ?,
		    "host" = ?,
		    "url" = ?,
		    "depth" = ?
		WHERE "id" = ?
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
		`DELETE FROM "seed_source" WHERE "seed_id" = ?`,
		seed.ID,
	); err != nil {
		return fmt.Errorf("delete existing seed sources: %w", err)
	}

	if err := sqliteInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update seed transaction: %w", err)
	}

	return nil
}

func (s *sqlite) GetSeed(ctx context.Context, id string) (*Seed, error) {
	db, release, err := s.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	seed := &Seed{}
	err = db.QueryRowContext(ctx, `
		SELECT "id", "host_id", "host", "url", "depth"
		FROM "seed"
		WHERE "id" = ?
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

	seed.Sources, err = sqliteListSeedSources(ctx, db, id)
	if err != nil {
		return nil, err
	}

	return seed, nil
}

func (s *sqlite) ListSeeds(
	ctx context.Context,
	query SeedQuery,
) ([]Seed, int64, error) {
	db, release, err := s.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.Host != "" {
		conditions = append(conditions, `"host" = ?`)
		args = append(args, query.Host)
	}
	if query.URL != "" {
		conditions = append(conditions, `"url" = ?`)
		args = append(args, query.URL)
	}
	if query.Depth != nil {
		conditions = append(conditions, `"depth" = ?`)
		args = append(args, *query.Depth)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := sqliteCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seeds: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := sqlitePagination(query.Limit, query.Offset, &listArgs)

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

func (s *sqlite) DeleteSeed(ctx context.Context, id string) error {
	db, release, err := s.acquire()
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
		`DELETE FROM "seed_source" WHERE "seed_id" = ?`,
		id,
	); err != nil {
		return fmt.Errorf("delete seed sources: %w", err)
	}

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM "seed" WHERE "id" = ?`,
		id,
	); err != nil {
		return fmt.Errorf("delete seed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete seed transaction: %w", err)
	}

	return nil
}

func (s *sqlite) ListSeedSources(
	ctx context.Context,
	seedID string,
) ([]SeedSource, error) {
	db, release, err := s.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	return sqliteListSeedSources(ctx, db, seedID)
}

func sqliteListSeedSources(
	ctx context.Context,
	db *sql.DB,
	seedID string,
) ([]SeedSource, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT "seed_id", "seed_name", "seed_url", "category", "source_file"
		FROM "seed_source"
		WHERE "seed_id" = ?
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

func (s *sqlite) CreateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("seed import is nil")
	}

	db, release, err := s.acquire()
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
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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

func (s *sqlite) UpdateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("seed import is nil")
	}

	db, release, err := s.acquire()
	if err != nil {
		return err
	}
	defer release()

	_, err = db.ExecContext(ctx, `
		UPDATE "seed_import"
		SET "batch_no" = ?,
		    "file_name" = ?,
		    "file_path" = ?,
		    "file_size" = ?,
		    "status" = ?,
		    "total" = ?,
		    "processed" = ?,
		    "success" = ?,
		    "failed" = ?,
		    "created_at" = ?,
		    "completed_at" = ?
		WHERE "id" = ?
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

func (s *sqlite) GetImport(ctx context.Context, id string) (*SeedImport, error) {
	db, release, err := s.acquire()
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
		WHERE "id" = ?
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

func (s *sqlite) ListImports(
	ctx context.Context,
	query SeedImportQuery,
) ([]SeedImport, int64, error) {
	db, release, err := s.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.BatchNo != "" {
		conditions = append(conditions, `"batch_no" = ?`)
		args = append(args, query.BatchNo)
	}
	if query.Status != "" {
		conditions = append(conditions, `"status" = ?`)
		args = append(args, query.Status)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := sqliteCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed_import"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seed imports: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := sqlitePagination(query.Limit, query.Offset, &listArgs)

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

func (s *sqlite) CreateImportItems(
	ctx context.Context,
	items []SeedImportItem,
) error {
	if len(items) == 0 {
		return nil
	}

	db, release, err := s.acquire()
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
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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

func (s *sqlite) UpdateImportItem(
	ctx context.Context,
	item *SeedImportItem,
) error {
	if item == nil {
		return fmt.Errorf("seed import item is nil")
	}

	if len(item.RawData) > 0 && !json.Valid(item.RawData) {
		return fmt.Errorf("import item %q has invalid raw_data JSON", item.ID)
	}

	db, release, err := s.acquire()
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
		SET "import_id" = ?,
		    "row_no" = ?,
		    "url" = ?,
		    "host" = ?,
		    "source_type" = ?,
		    "source_key" = ?,
		    "seed_id" = ?,
		    "status" = ?,
		    "error" = ?,
		    "raw_data" = ?,
		    "created_at" = ?,
		    "processed_at" = ?
		WHERE "id" = ?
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

func (s *sqlite) GetImportItem(
	ctx context.Context,
	id string,
) (*SeedImportItem, error) {
	db, release, err := s.acquire()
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
		WHERE "id" = ?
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

func (s *sqlite) ListImportItems(
	ctx context.Context,
	query SeedImportItemQuery,
) ([]SeedImportItem, int64, error) {
	db, release, err := s.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	var conditions []string
	var args []any

	if query.ImportID != "" {
		conditions = append(conditions, `"import_id" = ?`)
		args = append(args, query.ImportID)
	}
	if query.Status != "" {
		conditions = append(conditions, `"status" = ?`)
		args = append(args, query.Status)
	}
	if query.SourceType != "" {
		conditions = append(conditions, `"source_type" = ?`)
		args = append(args, query.SourceType)
	}
	if query.SourceKey != "" {
		conditions = append(conditions, `"source_key" = ?`)
		args = append(args, query.SourceKey)
	}
	if query.Host != "" {
		conditions = append(conditions, `"host" = ?`)
		args = append(args, query.Host)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := sqliteCount(
		ctx,
		db,
		`SELECT COUNT(*) FROM "seed_import_item"`+where,
		args,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count seed import items: %w", err)
	}

	listArgs := append([]any(nil), args...)
	pagination := sqlitePagination(query.Limit, query.Offset, &listArgs)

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

var _ Store = (*sqlite)(nil)

// Keep time imported for the SQLite timestamp representation used by the driver.
var _ = time.Time{}

var _ DataBase = (*sqlite)(nil)
