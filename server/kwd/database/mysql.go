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
	"strings"
	"sync"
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

// Open initializes the MySQL database.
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

	// 5. Check existing tables and initialize metadata.
	tables, err := listTables(db)
	if err != nil {
		_ = db.Close()
		return status.InternalErrorf("initialize database tables: %v", err)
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

var _ DataBase = (*mySQL)(nil)
