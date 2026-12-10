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

// Open initializes the PostgreSQL database.
func (p *postgres) Open(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	u, err := parsePostgresURL(conf.Link)
	if err != nil {
		return status.InvalidArgumentErrorf("invalid PostgreSQL link: %v", err)
	}

	name := strings.TrimPrefix(u.Path, "/")
	if name == "" || strings.Contains(name, "/") {
		return status.InvalidArgumentErrorf("invalid PostgreSQL database name")
	}

	// Connect to the PostgreSQL server through the default database.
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

	// Check whether the target database exists.
	var exists bool
	err = adminDB.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)",
		name,
	).Scan(&exists)
	if err != nil {
		return status.InternalErrorf("check PostgreSQL database: %v", err)
	}

	// Create the target database if it does not exist.
	if !exists {
		query := "CREATE DATABASE " + pq.QuoteIdentifier(name)
		if _, err := adminDB.Exec(query); err != nil {
			return status.InternalErrorf("create PostgreSQL database %q: %v", name, err)
		}
	}

	// Connect to the target database.
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		return status.InternalErrorf("open PostgreSQL database: %v", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return status.UnavailableErrorf("connect to PostgreSQL database %q: %v", name, err)
	}

	// Load existing tables in the public schema.
	rows, err := db.Query(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'
		  AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`)
	if err != nil {
		db.Close()
		return status.InternalErrorf("query PostgreSQL tables: %v", err)
	}

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			rows.Close()
			db.Close()
			return status.InternalErrorf("read PostgreSQL table: %v", err)
		}
		tables = append(tables, table)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		db.Close()
		return status.InternalErrorf("iterate PostgreSQL tables: %v", err)
	}
	rows.Close()

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.db != nil {
		_ = p.db.Close()
	}

	p.db = db
	p.name = name
	p.tables = tables

	return status.OkStatus()
}

// Close closes the PostgreSQL database.
func (p *postgres) Close() status.Status {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.db != nil {
		if err := p.db.Close(); err != nil {
			return status.InternalErrorf("close PostgreSQL database: %v", err)
		}
	}

	p.db = nil
	p.name = ""
	p.tables = nil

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

	// Support both:
	// postgres://user:password@host:port/database
	// postgres: //user:password@host:port/database
	// The second form is normalized to a standard PostgreSQL URL.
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

var _ DataBase = (*postgres)(nil)
