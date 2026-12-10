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
	"database/sql"
	"strings"
	"sync"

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

var _ DataBase = (*sqlite)(nil)
