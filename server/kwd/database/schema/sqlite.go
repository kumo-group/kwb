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

package schema

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type sqliteQueryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type sqliteColumn struct {
	name     string
	dataType string
	nullable bool
	primary  int
}

type sqliteMetadata struct {
	version     int
	description string
	checksum    string
}

const sqliteMetadataDDL = `CREATE TABLE IF NOT EXISTS "_kwd_schema" (
	"id" INTEGER NOT NULL PRIMARY KEY,
	"version" INTEGER NOT NULL,
	"description" TEXT NOT NULL,
	"checksum" CHAR(64) NOT NULL,
	"updated_at" TEXT NOT NULL
)`

// InitializeSQLite initializes the KWD schema in a SQLite database.
//
// Existing tables are never altered or dropped. Missing tables are created
// only after every existing KWD table has passed structural validation.
//
// SQLite supports transactional DDL, so the initialization is performed
// within a single transaction.
func InitializeSQLite(ctx context.Context, dsn string) error {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open SQLite database: %w", err)
	}
	defer db.Close()
	if db == nil {
		return fmt.Errorf("initialize SQLite schema: database is nil")
	}

	current := Current()
	if err := current.Validate(); err != nil {
		return fmt.Errorf("validate current schema: %w", err)
	}

	description, err := current.CanonicalJSON()
	if err != nil {
		return err
	}

	checksum, err := current.Checksum()
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SQLite schema initialization: %w", err)
	}
	defer tx.Rollback()

	// 1. Check whether the metadata table exists.
	metadataExists, err := sqliteTableExists(ctx, tx, MetadataTableName)
	if err != nil {
		return fmt.Errorf("check schema metadata table: %w", err)
	}

	// 2. A missing metadata table is only valid for an empty KWD database.
	if !metadataExists {
		existing, err := sqliteExistingBusinessTables(ctx, tx, current)
		if err != nil {
			return err
		}

		if len(existing) != 0 {
			return fmt.Errorf(
				"schema metadata table %q is missing while KWD tables already exist: %s",
				MetadataTableName,
				strings.Join(existing, ", "),
			)
		}

		if _, err := tx.ExecContext(ctx, sqliteMetadataDDL); err != nil {
			return fmt.Errorf("create schema metadata table: %w", err)
		}
	}

	// 3. Validate metadata table structure.
	metadataColumns, err := sqliteReadColumns(ctx, tx, MetadataTableName)
	if err != nil {
		return fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validateSQLiteMetadataTable(metadataColumns); err != nil {
		return err
	}

	// 4. Read the metadata record.
	metadata, found, err := sqliteReadMetadata(ctx, tx)
	if err != nil {
		return fmt.Errorf("read schema metadata: %w", err)
	}

	if !found {
		existing, err := sqliteExistingBusinessTables(ctx, tx, current)
		if err != nil {
			return err
		}

		if len(existing) != 0 {
			return fmt.Errorf(
				"schema metadata table %q has no metadata record while KWD tables already exist: %s",
				MetadataTableName,
				strings.Join(existing, ", "),
			)
		}

		// 5. Initialize metadata for an empty database.
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO "_kwd_schema"
				("id", "version", "description", "checksum", "updated_at")
			 VALUES (1, ?, ?, ?, ?)`,
			current.Version,
			string(description),
			checksum,
			time.Now().UTC().Format(time.RFC3339Nano),
		)
		if err != nil {
			return fmt.Errorf("write schema metadata: %w", err)
		}
	} else {
		// 6. Validate recorded metadata.
		if err := validateSQLiteMetadata(
			metadata,
			current,
			description,
			checksum,
		); err != nil {
			return err
		}
	}

	// 7. Validate every existing business table before creating any missing one.
	result, err := validateSQLiteTables(ctx, tx, current, checksum)
	if err != nil {
		return err
	}

	if len(result.InvalidTables) != 0 {
		return formatSQLiteTableDifferences(result.InvalidTables)
	}

	// 8. Create missing business tables.
	for _, table := range current.Tables {
		if !sqliteContainsString(result.MissingTables, table.Name) {
			continue
		}

		ddl, err := sqliteCreateTableSQL(table)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("create KWD table %q: %w", table.Name, err)
		}
	}

	// 9. Validate the resulting schema again.
	result, err = validateSQLiteTables(ctx, tx, current, checksum)
	if err != nil {
		return err
	}

	if len(result.MissingTables) != 0 || len(result.InvalidTables) != 0 {
		return formatSQLiteValidationFailure(result)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit SQLite schema initialization: %w", err)
	}

	return nil
}

// ValidateSQLite checks the KWD schema without changing the database.
func ValidateSQLite(
	ctx context.Context,
	db *sql.DB,
) (*ValidationResult, error) {
	if db == nil {
		return nil, fmt.Errorf("validate SQLite schema: database is nil")
	}

	current := Current()
	if err := current.Validate(); err != nil {
		return nil, fmt.Errorf("validate current schema: %w", err)
	}

	checksum, err := current.Checksum()
	if err != nil {
		return nil, err
	}

	metadataExists, err := sqliteTableExists(ctx, db, MetadataTableName)
	if err != nil {
		return nil, fmt.Errorf("check schema metadata table: %w", err)
	}

	if !metadataExists {
		return nil, fmt.Errorf(
			"schema metadata table %q does not exist",
			MetadataTableName,
		)
	}

	metadataColumns, err := sqliteReadColumns(ctx, db, MetadataTableName)
	if err != nil {
		return nil, fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validateSQLiteMetadataTable(metadataColumns); err != nil {
		return nil, err
	}

	metadata, found, err := sqliteReadMetadata(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("read schema metadata: %w", err)
	}

	if !found {
		return nil, fmt.Errorf(
			"schema metadata table %q has no metadata record",
			MetadataTableName,
		)
	}

	description, err := current.CanonicalJSON()
	if err != nil {
		return nil, err
	}

	if err := validateSQLiteMetadata(
		metadata,
		current,
		description,
		checksum,
	); err != nil {
		return nil, err
	}

	return validateSQLiteTables(ctx, db, current, checksum)
}

func sqliteTableExists(
	ctx context.Context,
	db sqliteQueryer,
	name string,
) (bool, error) {
	var exists bool

	err := db.QueryRowContext(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM sqlite_schema
			WHERE type = 'table'
			  AND name = ?
			  AND name NOT LIKE 'sqlite_%'
		)`,
		name,
	).Scan(&exists)

	return exists, err
}

func sqliteExistingBusinessTables(
	ctx context.Context,
	db sqliteQueryer,
	current Schema,
) ([]string, error) {
	var existing []string

	for _, table := range current.Tables {
		exists, err := sqliteTableExists(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"check KWD table %q: %w",
				table.Name,
				err,
			)
		}

		if exists {
			existing = append(existing, table.Name)
		}
	}

	return existing, nil
}

func sqliteReadMetadata(
	ctx context.Context,
	db sqliteQueryer,
) (sqliteMetadata, bool, error) {
	var metadata sqliteMetadata

	err := db.QueryRowContext(
		ctx,
		`SELECT "version", "description", "checksum"
		 FROM "_kwd_schema"
		 WHERE "id" = 1`,
	).Scan(
		&metadata.version,
		&metadata.description,
		&metadata.checksum,
	)

	if err == sql.ErrNoRows {
		var count int

		if err := db.QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM "_kwd_schema"`,
		).Scan(&count); err != nil {
			return sqliteMetadata{}, false, err
		}

		if count != 0 {
			return sqliteMetadata{}, false, fmt.Errorf(
				"schema metadata table contains records but has no record with id=1",
			)
		}

		return sqliteMetadata{}, false, nil
	}

	if err != nil {
		return sqliteMetadata{}, false, err
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM "_kwd_schema"`,
	).Scan(&count); err != nil {
		return sqliteMetadata{}, false, err
	}

	if count != 1 {
		return sqliteMetadata{}, false, fmt.Errorf(
			"schema metadata table must contain exactly one record; found %d",
			count,
		)
	}

	return metadata, true, nil
}

func validateSQLiteMetadata(
	metadata sqliteMetadata,
	current Schema,
	currentDescription []byte,
	currentChecksum string,
) error {
	var recorded Schema

	if err := json.Unmarshal([]byte(metadata.description), &recorded); err != nil {
		return fmt.Errorf(
			"schema metadata description is invalid JSON: %w",
			err,
		)
	}

	if err := recorded.Validate(); err != nil {
		return fmt.Errorf(
			"schema metadata description is invalid: %w",
			err,
		)
	}

	recordedCanonical, err := recorded.CanonicalJSON()
	if err != nil {
		return fmt.Errorf("canonicalize recorded schema: %w", err)
	}

	recordedChecksum, err := recorded.Checksum()
	if err != nil {
		return err
	}

	if metadata.version != recorded.Version {
		return fmt.Errorf(
			"schema metadata version mismatch: metadata=%d description=%d",
			metadata.version,
			recorded.Version,
		)
	}

	if metadata.checksum != recordedChecksum {
		return fmt.Errorf(
			"schema metadata checksum is invalid: stored=%s calculated=%s",
			metadata.checksum,
			recordedChecksum,
		)
	}

	if metadata.version != current.Version ||
		metadata.checksum != currentChecksum ||
		string(recordedCanonical) != string(currentDescription) {
		return fmt.Errorf(
			"unsupported KWD schema: database version=%d checksum=%s, supported version=%d checksum=%s",
			metadata.version,
			metadata.checksum,
			current.Version,
			currentChecksum,
		)
	}

	return nil
}

func validateSQLiteTables(
	ctx context.Context,
	db sqliteQueryer,
	current Schema,
	checksum string,
) (*ValidationResult, error) {
	result := &ValidationResult{
		SchemaVersion: current.Version,
		Checksum:      checksum,
	}

	for _, table := range current.Tables {
		exists, err := sqliteTableExists(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"check KWD table %q: %w",
				table.Name,
				err,
			)
		}

		if !exists {
			result.MissingTables = append(
				result.MissingTables,
				table.Name,
			)
			continue
		}

		actual, err := sqliteReadColumns(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"inspect KWD table %q: %w",
				table.Name,
				err,
			)
		}

		differences := compareSQLiteColumns(table, actual)
		if len(differences) != 0 {
			result.InvalidTables = append(
				result.InvalidTables,
				TableDifference{
					Table:   table.Name,
					Changes: differences,
				},
			)
		}
	}

	return result, nil
}

// sqliteReadColumns reads column definitions using PRAGMA table_info.
func sqliteReadColumns(
	ctx context.Context,
	db sqliteQueryer,
	table string,
) ([]sqliteColumn, error) {
	query := "PRAGMA table_info(" + sqliteQuoteIdentifier(table) + ")"

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []sqliteColumn

	for rows.Next() {
		var (
			cid          int
			column       sqliteColumn
			notNull      int
			defaultValue sql.NullString
		)

		if err := rows.Scan(
			&cid,
			&column.name,
			&column.dataType,
			&notNull,
			&defaultValue,
			&column.primary,
		); err != nil {
			return nil, err
		}

		column.nullable = notNull == 0 && column.primary == 0
		columns = append(columns, column)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

func validateSQLiteMetadataTable(actual []sqliteColumn) error {
	expected := []sqliteColumn{
		{
			name:     "id",
			dataType: "INTEGER",
			nullable: false,
			primary:  1,
		},
		{
			name:     "version",
			dataType: "INTEGER",
			nullable: false,
		},
		{
			name:     "description",
			dataType: "TEXT",
			nullable: false,
		},
		{
			name:     "checksum",
			dataType: "CHAR(64)",
			nullable: false,
		},
		{
			name:     "updated_at",
			dataType: "TEXT",
			nullable: false,
		},
	}

	if len(actual) != len(expected) {
		return fmt.Errorf(
			"schema metadata table %q has %d columns; expected %d",
			MetadataTableName,
			len(actual),
			len(expected),
		)
	}

	for i := range expected {
		if actual[i].name != expected[i].name ||
			!sqliteTypeEqual(actual[i].dataType, expected[i].dataType) ||
			actual[i].nullable != expected[i].nullable ||
			actual[i].primary != expected[i].primary {
			return fmt.Errorf(
				"schema metadata table %q column %q mismatch: expected %s, actual %s",
				MetadataTableName,
				expected[i].name,
				describeSQLiteColumn(expected[i]),
				describeSQLiteColumn(actual[i]),
			)
		}
	}

	return nil
}

func compareSQLiteColumns(
	expected Table,
	actual []sqliteColumn,
) []ColumnDifference {
	actualByName := make(map[string]sqliteColumn, len(actual))

	for _, column := range actual {
		actualByName[column.name] = column
	}

	var differences []ColumnDifference
	expectedNames := make(map[string]struct{}, len(expected.Columns))

	for _, column := range expected.Columns {
		expectedNames[column.Name] = struct{}{}

		actualColumn, ok := actualByName[column.Name]
		if !ok {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: describeExpectedSQLiteColumn(column),
					Actual:   "<missing>",
				},
			)
			continue
		}

		expectedPhysical, err := sqlitePhysicalColumn(column)
		if err != nil {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: err.Error(),
					Actual:   describeSQLiteColumn(actualColumn),
				},
			)
			continue
		}

		if !sqliteTypeEqual(expectedPhysical.dataType, actualColumn.dataType) ||
			column.Nullable != actualColumn.nullable {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: describeSQLiteColumn(expectedPhysical),
					Actual:   describeSQLiteColumn(actualColumn),
				},
			)
		}
	}

	for _, column := range actual {
		if _, ok := expectedNames[column.name]; !ok {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.name,
					Expected: "<absent>",
					Actual:   describeSQLiteColumn(column),
				},
			)
		}
	}

	return differences
}

// sqlitePhysicalColumn maps a logical schema type to a SQLite declared type.
func sqlitePhysicalColumn(column Column) (sqliteColumn, error) {
	result := sqliteColumn{
		name:     column.Name,
		nullable: column.Nullable,
	}

	switch column.Type {
	case TypeString:
		result.dataType = "TEXT"

	case TypeInt, TypeInt64:
		result.dataType = "INTEGER"

	case TypeTimestamp, TypeJSON:
		result.dataType = "TEXT"

	default:
		return sqliteColumn{}, fmt.Errorf(
			"unsupported logical type %q",
			column.Type,
		)
	}

	return result, nil
}

func describeExpectedSQLiteColumn(column Column) string {
	physical, err := sqlitePhysicalColumn(column)
	if err != nil {
		return err.Error()
	}

	return describeSQLiteColumn(physical)
}

func describeSQLiteColumn(column sqliteColumn) string {
	nullability := "NOT NULL"
	if column.nullable {
		nullability = "NULL"
	}

	result := strings.ToUpper(column.dataType) + " " + nullability
	if column.primary > 0 {
		result += " PRIMARY KEY"
	}

	return result
}

func sqliteTypeEqual(expected, actual string) bool {
	return strings.EqualFold(
		strings.TrimSpace(expected),
		strings.TrimSpace(actual),
	)
}

func sqliteCreateTableSQL(table Table) (string, error) {
	parts := make([]string, 0, len(table.Columns))

	for _, column := range table.Columns {
		physical, err := sqlitePhysicalColumn(column)
		if err != nil {
			return "", fmt.Errorf(
				"table %q column %q: %w",
				table.Name,
				column.Name,
				err,
			)
		}

		nullability := "NOT NULL"
		if column.Nullable {
			nullability = "NULL"
		}

		parts = append(
			parts,
			fmt.Sprintf(
				"%s %s %s",
				sqliteQuoteIdentifier(column.Name),
				physical.dataType,
				nullability,
			),
		)
	}

	return fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",
		sqliteQuoteIdentifier(table.Name),
		strings.Join(parts, ", "),
	), nil
}

func sqliteQuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func formatSQLiteTableDifferences(
	tables []TableDifference,
) error {
	var messages []string

	for _, table := range tables {
		for _, change := range table.Changes {
			messages = append(
				messages,
				fmt.Sprintf(
					"table %q column %q: expected %s, actual %s",
					table.Table,
					change.Column,
					change.Expected,
					change.Actual,
				),
			)
		}
	}

	return fmt.Errorf(
		"KWD schema validation failed: %s",
		strings.Join(messages, "; "),
	)
}

func formatSQLiteValidationFailure(result *ValidationResult) error {
	var messages []string

	if len(result.MissingTables) != 0 {
		messages = append(
			messages,
			"missing tables: "+strings.Join(result.MissingTables, ", "),
		)
	}

	if len(result.InvalidTables) != 0 {
		if err := formatSQLiteTableDifferences(result.InvalidTables); err != nil {
			messages = append(messages, err.Error())
		}
	}

	return fmt.Errorf(
		"KWD schema validation failed: %s",
		strings.Join(messages, "; "),
	)
}

func sqliteContainsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}
