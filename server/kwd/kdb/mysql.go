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

package kdb

import (
	"fmt"
	"strings"
	"sync"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/kumo-go/kutils/status"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"xygo/kwd/config"
)

// mySQL implements the DataBase interface.
type mySQL struct {
	mu     sync.RWMutex
	db     *gorm.DB
	name   string
	tables []string
}

// Open connects to an existing MySQL database.
// It does not create the database or initialize its schema.
func (m *mySQL) Open(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	link := strings.TrimSpace(conf.Link)
	if !strings.HasPrefix(link, "mysql:") {
		return status.InvalidArgumentErrorf("unsupported database link scheme")
	}

	dsn := strings.TrimPrefix(link, "mysql:")
	driverConf, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		return status.InvalidArgumentErrorf("parse MySQL DSN: %v", err)
	}
	if driverConf.DBName == "" {
		return status.InvalidArgumentErrorf("database name is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db != nil {
		return status.FailedPreconditionErrorf("database is already open")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return status.UnavailableErrorf("connect to MySQL database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return status.InternalErrorf("get MySQL connection pool: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return status.UnavailableErrorf("ping MySQL database: %v", err)
	}

	tables, err := db.Migrator().GetTables()
	if err != nil {
		_ = sqlDB.Close()
		return status.InternalErrorf("list MySQL tables: %v", err)
	}

	m.db = db
	m.name = driverConf.DBName
	m.tables = tables

	return status.OkStatus()
}

// Close closes the MySQL connection pool.
func (m *mySQL) Close() status.Status {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db == nil {
		return status.OkStatus()
	}

	sqlDB, err := m.db.DB()
	if err != nil {
		return status.InternalErrorf("get MySQL connection pool: %v", err)
	}

	if err := sqlDB.Close(); err != nil {
		return status.InternalErrorf("close MySQL database: %v", err)
	}

	m.db = nil
	m.name = ""
	m.tables = nil

	return status.OkStatus()
}

// DBName returns the connected database name.
func (m *mySQL) DBName() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.name
}

// Tables returns a copy of the existing table names.
func (m *mySQL) Tables() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return append([]string(nil), m.tables...)
}

// acquire keeps the database read-locked during an operation,
// preventing Close from racing with database operations.
func (m *mySQL) acquire() (*gorm.DB, func(), error) {
	m.mu.RLock()

	if m.db == nil {
		m.mu.RUnlock()
		return nil, nil, fmt.Errorf("MySQL database is not open")
	}

	return m.db, m.mu.RUnlock, nil
}
