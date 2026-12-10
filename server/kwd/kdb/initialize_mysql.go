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

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/kumo-go/kutils/status"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"xygo/kwd/config"
	"xygo/kwd/kdb/schema"
)

func initializeMySQL(conf *config.DatabaseConfig) status.Status {
	link := strings.TrimSpace(conf.Link)
	dsn := strings.TrimPrefix(link, "mysql:")

	driverConf, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		return status.InvalidArgumentErrorf("parse MySQL DSN: %v", err)
	}
	if driverConf.DBName == "" {
		return status.InvalidArgumentErrorf("database name is required")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return status.UnavailableErrorf("connect to MySQL database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return status.InternalErrorf("get MySQL connection pool: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return status.UnavailableErrorf("ping MySQL database: %v", err)
	}

	if err := initializeMySQLTables(db); err != nil {
		return status.InternalErrorf("initialize MySQL schema: %v", err)
	}

	return status.OkStatus()
}

func initializeMySQLTables(db *gorm.DB) error {
	for _, table := range schema.Tables() {
		exists, err := initializeMySQLHasTable(db, table.Name)
		if err != nil {
			return fmt.Errorf("check table %q: %w", table.Name, err)
		}

		if !exists {
			if err := initializeMySQLCreateTable(db, table); err != nil {
				return fmt.Errorf("create table %q: %w", table.Name, err)
			}
		}

		if err := initializeMySQLCheckTable(db, table); err != nil {
			return fmt.Errorf("check table %q: %w", table.Name, err)
		}
	}

	return nil
}

func initializeMySQLHasTable(db *gorm.DB, tableName string) (bool, error) {
	var count int64

	err := db.Raw(
		`SELECT COUNT(*)
		 FROM information_schema.tables
		 WHERE table_schema = DATABASE()
		   AND table_name = ?`,
		tableName,
	).Scan(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func initializeMySQLCreateTable(db *gorm.DB, table schema.Table) error {
	columns := make([]string, 0, len(table.Columns))

	for _, column := range table.Columns {
		dataType, err := initializeMySQLColumnType(column)
		if err != nil {
			return fmt.Errorf("column %q: %w", column.Name, err)
		}

		nullability := "NOT NULL"
		if column.Nullable {
			nullability = "NULL"
		}

		columns = append(columns,
			fmt.Sprintf("%s %s %s",
				initializeMySQLQuoteIdentifier(column.Name),
				dataType,
				nullability,
			),
		)
	}

	if table.PrimaryKey != "" {
		columns = append(columns,
			"PRIMARY KEY ("+initializeMySQLQuoteIdentifier(table.PrimaryKey)+")",
		)
	}

	statement := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",
		initializeMySQLQuoteIdentifier(table.Name),
		strings.Join(columns, ", "),
	)

	return db.Exec(statement).Error
}

func initializeMySQLCheckTable(db *gorm.DB, table schema.Table) error {
	columnTypes, err := db.Migrator().ColumnTypes(table.Name)
	if err != nil {
		return fmt.Errorf("inspect columns: %w", err)
	}

	actualColumns := make(map[string]gorm.ColumnType, len(columnTypes))
	for _, columnType := range columnTypes {
		actualColumns[strings.ToLower(columnType.Name())] = columnType
	}

	for _, column := range table.Columns {
		actual, exists := actualColumns[strings.ToLower(column.Name)]
		if !exists {
			return fmt.Errorf("column %q does not exist", column.Name)
		}

		expectedType, err := initializeMySQLColumnType(column)
		if err != nil {
			return fmt.Errorf("column %q: %w", column.Name, err)
		}

		actualType := strings.ToUpper(actual.DatabaseTypeName())
		expectedBaseType := expectedType
		if index := strings.IndexByte(expectedBaseType, '('); index >= 0 {
			expectedBaseType = expectedBaseType[:index]
		}
		if actualType != expectedBaseType {
			return fmt.Errorf(
				"column %q type mismatch: expected %s, got %s",
				column.Name,
				expectedType,
				actualType,
			)
		}

		nullable, nullableKnown := actual.Nullable()
		if !nullableKnown {
			return fmt.Errorf(
				"column %q nullable state cannot be determined",
				column.Name,
			)
		}
		if nullable != column.Nullable {
			return fmt.Errorf(
				"column %q nullable mismatch: expected %t, got %t",
				column.Name,
				column.Nullable,
				nullable,
			)
		}
	}

	return nil
}

func initializeMySQLQuoteIdentifier(identifier string) string {
	return "`" + strings.ReplaceAll(identifier, "`", "``") + "`"
}

func initializeMySQLColumnType(column schema.Column) (string, error) {
	if column.Type == schema.TypeString && column.Length > 0 {
		return fmt.Sprintf("VARCHAR(%d)", column.Length), nil
	}
	return initializeMySQLDataType(column.Type)
}

func initializeMySQLDataType(dataType schema.DataType) (string, error) {
	switch dataType {
	case schema.TypeString:
		return "TEXT", nil
	case schema.TypeInt:
		return "INT", nil
	case schema.TypeInt64:
		return "BIGINT", nil
	case schema.TypeFloat:
		return "DOUBLE", nil
	case schema.TypeBool:
		return "TINYINT", nil
	case schema.TypeTimestamp:
		return "DATETIME", nil
	case schema.TypeJSON:
		return "JSON", nil
	default:
		return "", fmt.Errorf("unsupported schema data type %q", dataType)
	}
}
