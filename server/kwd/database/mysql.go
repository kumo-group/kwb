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

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/kumo-go/kutils/status"
)

// mySQL implements the DataBase interface.
type mySQL struct {
	mu     sync.RWMutex
	db     *sql.DB
	name   string
	tables []string
}

// Open establishes a connection to the target MySQL database.
func (m *mySQL) Open(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db != nil {
		return status.FailedPreconditionErrorf("database is already open")
	}

	// 1. Connect to MySQL server.
	serverDB, driverConf, err := connectServer(conf.Link)
	if err != nil {
		return status.UnavailableErrorf("connect to MySQL server: %v", err)
	}
	defer serverDB.Close()

	// 2. Check whether the database exists.
	exists, err := databaseExists(serverDB, driverConf.DBName)
	if err != nil {
		return status.InternalErrorf("check database existence: %v", err)
	}

	// 3. Create the database if it does not exist.
	if !exists {
		if err := createDatabase(serverDB, driverConf.DBName); err != nil {
			return status.InternalErrorf("create database: %v", err)
		}
	}

	// 4. Connect to the target database.
	db, err := connectDatabase(driverConf)
	if err != nil {
		return status.UnavailableErrorf("connect to database: %v", err)
	}

	// 5. Load existing table names.
	tables, err := listTables(db)
	if err != nil {
		_ = db.Close()
		return status.InternalErrorf("list database tables: %v", err)
	}

	m.db = db
	m.name = driverConf.DBName
	m.tables = tables

	return status.OkStatus()
}

// connectServer connects to the MySQL server without selecting a database.
func connectServer(link string) (*sql.DB, *mysqlDriver.Config, error) {
	link = strings.TrimSpace(link)
	if !strings.HasPrefix(link, "mysql:") {
		return nil, nil, fmt.Errorf("unsupported database link scheme")
	}

	driverConf, err := mysqlDriver.ParseDSN(strings.TrimPrefix(link, "mysql:"))
	if err != nil {
		return nil, nil, fmt.Errorf("parse MySQL DSN: %w", err)
	}
	if driverConf.DBName == "" {
		return nil, nil, fmt.Errorf("database name is required")
	}

	serverConf := driverConf.Clone()
	serverConf.DBName = ""

	db, err := sql.Open("mysql", serverConf.FormatDSN())
	if err != nil {
		return nil, nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, nil, err
	}

	return db, driverConf, nil
}

// databaseExists checks whether the specified database exists.
func databaseExists(db *sql.DB, name string) (bool, error) {
	var count int

	err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?`,
		name,
	).Scan(&count)

	return count > 0, err
}

// createDatabase creates the specified database if it does not exist.
func createDatabase(db *sql.DB, name string) error {
	query := "CREATE DATABASE IF NOT EXISTS `" +
		strings.ReplaceAll(name, "`", "``") + "`"

	_, err := db.Exec(query)
	return err
}

// connectDatabase connects to the target database.
func connectDatabase(conf *mysqlDriver.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", conf.FormatDSN())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

// listTables returns the existing table names.
func listTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SHOW TABLES")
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

// Close closes the MySQL database.
func (m *mySQL) Close() status.Status {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db == nil {
		return status.OkStatus()
	}

	err := m.db.Close()

	m.db = nil
	m.name = ""
	m.tables = nil

	if err != nil {
		return status.InternalErrorf("close MySQL database: %v", err)
	}

	return status.OkStatus()
}

// DBName returns the database name.
func (m *mySQL) DBName() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.name
}

// Tables returns the database table names.
func (m *mySQL) Tables() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return append([]string(nil), m.tables...)
}

// acquire keeps the database read-locked during an operation,
// preventing Close from racing with database operations.
func (m *mySQL) acquire() (*sql.DB, func(), error) {
	m.mu.RLock()
	if m.db == nil {
		m.mu.RUnlock()
		return nil, nil, fmt.Errorf("MySQL database is not open")
	}
	return m.db, m.mu.RUnlock, nil
}

func (m *mySQL) CreateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("create seed: seed is nil")
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create seed transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"INSERT INTO `seed` (`id`, `host_id`, `host`, `url`, `depth`) VALUES (?, ?, ?, ?, ?)",
		seed.ID, seed.HostID, seed.Host, seed.URL, seed.Depth,
	)
	if err != nil {
		return fmt.Errorf("insert seed: %w", err)
	}

	if err := mysqlInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create seed transaction: %w", err)
	}
	return nil
}

func (m *mySQL) UpdateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return fmt.Errorf("update seed: seed is nil")
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update seed transaction: %w", err)
	}
	defer tx.Rollback()

	if err := mysqlRequireID(ctx, tx, "seed", seed.ID); err != nil {
		return fmt.Errorf("update seed: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE `seed` SET `host_id` = ?, `host` = ?, `url` = ?, `depth` = ? WHERE `id` = ?",
		seed.HostID, seed.Host, seed.URL, seed.Depth, seed.ID,
	)
	if err != nil {
		return fmt.Errorf("update seed: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM `seed_source` WHERE `seed_id` = ?", seed.ID,
	); err != nil {
		return fmt.Errorf("delete existing seed sources: %w", err)
	}

	if err := mysqlInsertSeedSources(ctx, tx, seed.ID, seed.Sources); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update seed transaction: %w", err)
	}
	return nil
}

func (m *mySQL) GetSeed(ctx context.Context, id string) (*Seed, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var seed Seed
	err = db.QueryRowContext(ctx,
		"SELECT `id`, `host_id`, `host`, `url`, `depth` FROM `seed` WHERE `id` = ? LIMIT 1",
		id,
	).Scan(&seed.ID, &seed.HostID, &seed.Host, &seed.URL, &seed.Depth)
	if err != nil {
		return nil, fmt.Errorf("get seed %q: %w", id, err)
	}

	seed.Sources, err = mysqlListSeedSources(ctx, db, id)
	if err != nil {
		return nil, fmt.Errorf("get seed %q sources: %w", id, err)
	}
	return &seed, nil
}

func (m *mySQL) ListSeeds(
	ctx context.Context,
	query SeedQuery,
) ([]Seed, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	where := make([]string, 0, 3)
	args := make([]any, 0, 3)

	if query.Host != "" {
		where = append(where, "`host` = ?")
		args = append(args, query.Host)
	}
	if query.URL != "" {
		where = append(where, "`url` = ?")
		args = append(args, query.URL)
	}
	if query.Depth != nil {
		where = append(where, "`depth` = ?")
		args = append(args, *query.Depth)
	}

	condition := ""
	if len(where) > 0 {
		condition = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM `seed`"+condition, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count seeds: %w", err)
	}

	listArgs := append([]any(nil), args...)
	statement := "SELECT `id`, `host_id`, `host`, `url`, `depth` FROM `seed`" +
		condition + " ORDER BY `id`"
	statement, listArgs = mysqlApplyPagination(
		statement, listArgs, query.Limit, query.Offset,
	)

	rows, err := db.QueryContext(ctx, statement, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list seeds: %w", err)
	}
	defer rows.Close()

	seeds := make([]Seed, 0)
	for rows.Next() {
		var seed Seed
		if err := rows.Scan(
			&seed.ID, &seed.HostID, &seed.Host, &seed.URL, &seed.Depth,
		); err != nil {
			return nil, 0, fmt.Errorf("scan seed: %w", err)
		}
		seeds = append(seeds, seed)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate seeds: %w", err)
	}
	return seeds, total, nil
}

func (m *mySQL) DeleteSeed(ctx context.Context, id string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete seed transaction: %w", err)
	}
	defer tx.Rollback()

	if err := mysqlRequireID(ctx, tx, "seed", id); err != nil {
		return fmt.Errorf("delete seed: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM `seed_source` WHERE `seed_id` = ?", id,
	); err != nil {
		return fmt.Errorf("delete seed sources: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM `seed` WHERE `id` = ?", id,
	); err != nil {
		return fmt.Errorf("delete seed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete seed transaction: %w", err)
	}
	return nil
}

func (m *mySQL) ListSeedSources(
	ctx context.Context,
	seedID string,
) ([]SeedSource, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	return mysqlListSeedSources(ctx, db, seedID)
}

func mysqlListSeedSources(
	ctx context.Context,
	db *sql.DB,
	seedID string,
) ([]SeedSource, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT `seed_id`, `seed_name`, `seed_url`, `category`, `source_file` "+
			"FROM `seed_source` WHERE `seed_id` = ?",
		seedID,
	)
	if err != nil {
		return nil, err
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

func mysqlInsertSeedSources(
	ctx context.Context,
	tx *sql.Tx,
	seedID string,
	sources []SeedSource,
) error {
	if len(sources) == 0 {
		return nil
	}

	stmt, err := tx.PrepareContext(ctx,
		"INSERT INTO `seed_source` "+
			"(`seed_id`, `seed_name`, `seed_url`, `category`, `source_file`) "+
			"VALUES (?, ?, ?, ?, ?)",
	)
	if err != nil {
		return fmt.Errorf("prepare seed source insert: %w", err)
	}
	defer stmt.Close()

	for i := range sources {
		source := &sources[i]
		if _, err := stmt.ExecContext(ctx,
			seedID,
			source.SeedName,
			source.SeedURL,
			source.Category,
			source.SourceFile,
		); err != nil {
			return fmt.Errorf("insert seed source %d: %w", i, err)
		}
	}
	return nil
}

func (m *mySQL) CreateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("create import: import is nil")
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	_, err = db.ExecContext(ctx,
		"INSERT INTO `seed_import` "+
			"(`id`, `batch_no`, `file_name`, `file_path`, `file_size`, `status`, "+
			"`total`, `processed`, `success`, `failed`, `created_at`, `completed_at`) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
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
		return fmt.Errorf("create import %q: %w", item.ID, err)
	}
	return nil
}

func (m *mySQL) UpdateImport(ctx context.Context, item *SeedImport) error {
	if item == nil {
		return fmt.Errorf("update import: import is nil")
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update import transaction: %w", err)
	}
	defer tx.Rollback()

	if err := mysqlRequireID(ctx, tx, "seed_import", item.ID); err != nil {
		return fmt.Errorf("update import: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE `seed_import` SET "+
			"`batch_no` = ?, `file_name` = ?, `file_path` = ?, `file_size` = ?, "+
			"`status` = ?, `total` = ?, `processed` = ?, `success` = ?, "+
			"`failed` = ?, `created_at` = ?, `completed_at` = ? WHERE `id` = ?",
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
		return fmt.Errorf("update import %q: %w", item.ID, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update import transaction: %w", err)
	}
	return nil
}

func (m *mySQL) GetImport(ctx context.Context, id string) (*SeedImport, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	item, err := mysqlScanImport(db.QueryRowContext(ctx,
		"SELECT `id`, `batch_no`, `file_name`, `file_path`, `file_size`, `status`, "+
			"`total`, `processed`, `success`, `failed`, `created_at`, `completed_at` "+
			"FROM `seed_import` WHERE `id` = ? LIMIT 1",
		id,
	))
	if err != nil {
		return nil, fmt.Errorf("get import %q: %w", id, err)
	}
	return item, nil
}

func (m *mySQL) ListImports(
	ctx context.Context,
	query SeedImportQuery,
) ([]SeedImport, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	where := make([]string, 0, 2)
	args := make([]any, 0, 2)

	if query.BatchNo != "" {
		where = append(where, "`batch_no` = ?")
		args = append(args, query.BatchNo)
	}
	if query.Status != "" {
		where = append(where, "`status` = ?")
		args = append(args, query.Status)
	}

	condition := ""
	if len(where) > 0 {
		condition = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM `seed_import`"+condition, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count imports: %w", err)
	}

	listArgs := append([]any(nil), args...)
	statement := "SELECT `id`, `batch_no`, `file_name`, `file_path`, `file_size`, `status`, " +
		"`total`, `processed`, `success`, `failed`, `created_at`, `completed_at` " +
		"FROM `seed_import`" + condition +
		" ORDER BY `created_at` DESC, `id`"
	statement, listArgs = mysqlApplyPagination(
		statement, listArgs, query.Limit, query.Offset,
	)

	rows, err := db.QueryContext(ctx, statement, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list imports: %w", err)
	}
	defer rows.Close()

	items := make([]SeedImport, 0)
	for rows.Next() {
		item, err := mysqlScanImport(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan import: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate imports: %w", err)
	}
	return items, total, nil
}

func (m *mySQL) CreateImportItems(
	ctx context.Context,
	items []SeedImportItem,
) error {
	if len(items) == 0 {
		return nil
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create import items transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		"INSERT INTO `seed_import_item` "+
			"(`id`, `import_id`, `row_no`, `url`, `host`, `source_type`, `source_key`, "+
			"`seed_id`, `status`, `error`, `raw_data`, `created_at`, `processed_at`) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)",
	)
	if err != nil {
		return fmt.Errorf("prepare import item insert: %w", err)
	}
	defer stmt.Close()

	for i := range items {
		item := &items[i]
		if !json.Valid(item.RawData) {
			return fmt.Errorf("create import item %d: raw_data is not valid JSON", i)
		}

		if _, err := stmt.ExecContext(ctx,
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
			string(item.RawData),
			item.CreatedAt,
			item.ProcessedAt,
		); err != nil {
			return fmt.Errorf("insert import item %d: %w", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create import items transaction: %w", err)
	}
	return nil
}

func (m *mySQL) UpdateImportItem(
	ctx context.Context,
	item *SeedImportItem,
) error {
	if item == nil {
		return fmt.Errorf("update import item: item is nil")
	}
	if !json.Valid(item.RawData) {
		return fmt.Errorf("update import item %q: raw_data is not valid JSON", item.ID)
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update import item transaction: %w", err)
	}
	defer tx.Rollback()

	if err := mysqlRequireID(ctx, tx, "seed_import_item", item.ID); err != nil {
		return fmt.Errorf("update import item: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE `seed_import_item` SET "+
			"`import_id` = ?, `row_no` = ?, `url` = ?, `host` = ?, "+
			"`source_type` = ?, `source_key` = ?, `seed_id` = ?, `status` = ?, "+
			"`error` = ?, `raw_data` = CAST(? AS JSON), `created_at` = ?, `processed_at` = ? "+
			"WHERE `id` = ?",
		item.ImportID,
		item.RowNo,
		item.URL,
		item.Host,
		item.SourceType,
		item.SourceKey,
		item.SeedID,
		item.Status,
		item.Error,
		string(item.RawData),
		item.CreatedAt,
		item.ProcessedAt,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("update import item %q: %w", item.ID, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update import item transaction: %w", err)
	}
	return nil
}

func (m *mySQL) GetImportItem(
	ctx context.Context,
	id string,
) (*SeedImportItem, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	item, err := mysqlScanImportItem(db.QueryRowContext(ctx,
		"SELECT `id`, `import_id`, `row_no`, `url`, `host`, `source_type`, `source_key`, "+
			"`seed_id`, `status`, `error`, `raw_data`, `created_at`, `processed_at` "+
			"FROM `seed_import_item` WHERE `id` = ? LIMIT 1",
		id,
	))
	if err != nil {
		return nil, fmt.Errorf("get import item %q: %w", id, err)
	}
	return item, nil
}

func (m *mySQL) ListImportItems(
	ctx context.Context,
	query SeedImportItemQuery,
) ([]SeedImportItem, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	where := make([]string, 0, 5)
	args := make([]any, 0, 5)

	if query.ImportID != "" {
		where = append(where, "`import_id` = ?")
		args = append(args, query.ImportID)
	}
	if query.Status != "" {
		where = append(where, "`status` = ?")
		args = append(args, query.Status)
	}
	if query.SourceType != "" {
		where = append(where, "`source_type` = ?")
		args = append(args, query.SourceType)
	}
	if query.SourceKey != "" {
		where = append(where, "`source_key` = ?")
		args = append(args, query.SourceKey)
	}
	if query.Host != "" {
		where = append(where, "`host` = ?")
		args = append(args, query.Host)
	}

	condition := ""
	if len(where) > 0 {
		condition = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM `seed_import_item`"+condition, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count import items: %w", err)
	}

	listArgs := append([]any(nil), args...)
	statement := "SELECT `id`, `import_id`, `row_no`, `url`, `host`, `source_type`, `source_key`, " +
		"`seed_id`, `status`, `error`, `raw_data`, `created_at`, `processed_at` " +
		"FROM `seed_import_item`" + condition +
		" ORDER BY `import_id`, `row_no`"
	statement, listArgs = mysqlApplyPagination(
		statement, listArgs, query.Limit, query.Offset,
	)

	rows, err := db.QueryContext(ctx, statement, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list import items: %w", err)
	}
	defer rows.Close()

	result := make([]SeedImportItem, 0)
	for rows.Next() {
		item, err := mysqlScanImportItem(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan import item: %w", err)
		}
		result = append(result, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate import items: %w", err)
	}
	return result, total, nil
}

type mysqlRowScanner interface {
	Scan(dest ...any) error
}

// mysqlDateTime supports both parseTime=true and parseTime=false MySQL DSNs.
type mysqlDateTime struct {
	time.Time
	Valid bool
}

func (value *mysqlDateTime) Scan(src any) error {
	if src == nil {
		value.Time = time.Time{}
		value.Valid = false
		return nil
	}

	switch src := src.(type) {
	case time.Time:
		value.Time = src
		value.Valid = true
		return nil
	case []byte:
		return value.parse(string(src))
	case string:
		return value.parse(src)
	default:
		return fmt.Errorf("cannot scan MySQL DATETIME from %T", src)
	}
}

func (value *mysqlDateTime) parse(src string) error {
	for _, layout := range []string{
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
	} {
		parsed, err := time.ParseInLocation(layout, src, time.Local)
		if err == nil {
			value.Time = parsed
			value.Valid = true
			return nil
		}
	}
	return fmt.Errorf("invalid MySQL DATETIME value %q", src)
}

func mysqlScanImport(scanner mysqlRowScanner) (*SeedImport, error) {
	var item SeedImport
	var createdAt, completedAt mysqlDateTime

	if err := scanner.Scan(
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
		&createdAt,
		&completedAt,
	); err != nil {
		return nil, err
	}

	if createdAt.Valid {
		item.CreatedAt = createdAt.Time
	}
	if completedAt.Valid {
		completed := completedAt.Time
		item.CompletedAt = &completed
	}
	return &item, nil
}

func mysqlScanImportItem(scanner mysqlRowScanner) (*SeedImportItem, error) {
	var item SeedImportItem
	var rawData []byte
	var createdAt, processedAt mysqlDateTime

	if err := scanner.Scan(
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
		&createdAt,
		&processedAt,
	); err != nil {
		return nil, err
	}

	item.RawData = append(json.RawMessage(nil), rawData...)
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time
	}
	if processedAt.Valid {
		processed := processedAt.Time
		item.ProcessedAt = &processed
	}
	return &item, nil
}

func mysqlRequireID(
	ctx context.Context,
	tx *sql.Tx,
	table string,
	id string,
) error {
	// Table names are fixed by internal call sites.
	query := "SELECT 1 FROM `" + table + "` WHERE `id` = ? LIMIT 1"

	var found int
	if err := tx.QueryRowContext(ctx, query, id).Scan(&found); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("record %q does not exist", id)
		}
		return err
	}
	return nil
}

func mysqlApplyPagination(
	statement string,
	args []any,
	limit int,
	offset int,
) (string, []any) {
	if limit > 0 {
		statement += " LIMIT ?"
		args = append(args, limit)
	} else if offset > 0 {
		statement += " LIMIT 18446744073709551615"
	}

	if offset > 0 {
		statement += " OFFSET ?"
		args = append(args, offset)
	}
	return statement, args
}

var _ DataBase = (*mySQL)(nil)
