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

	_ "github.com/lib/pq"
)

const postgresMetadataDDL = `CREATE TABLE IF NOT EXISTS "_kwd_schema" (
	"id" SMALLINT NOT NULL PRIMARY KEY,
	"version" INTEGER NOT NULL,
	"description" JSONB NOT NULL,
	"checksum" CHAR(64) NOT NULL,
	"updated_at" TIMESTAMP(6) WITHOUT TIME ZONE NOT NULL
)`

type postgresColumn struct {
	name     string
	dataType string
	nullable bool
	primary  bool
}

type postgresMetadata struct {
	version     int
	description []byte
	checksum    string
}

// InitializePostgreSQL initializes the KWD schema in a PostgreSQL database.
//
// Existing tables are never altered or dropped. Missing tables are created
// only after every existing KWD table has passed structural validation.
func InitializePostgreSQL(ctx context.Context, dsn string) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open PostgreSQL database: %w", err)
	}
	defer db.Close()
	if db == nil {
		return fmt.Errorf("initialize PostgreSQL schema: database is nil")
	}

	current := Current()
	if err := current.Validate(); err != nil {
		return fmt.Errorf("validate current schema: %w", err)
	}

	currentDescription, err := current.CanonicalJSON()
	if err != nil {
		return err
	}

	currentChecksum, err := current.Checksum()
	if err != nil {
		return err
	}

	// 1. Check whether the metadata table exists.
	metadataExists, err := postgresTableExists(ctx, db, MetadataTableName)
	if err != nil {
		return fmt.Errorf("check schema metadata table: %w", err)
	}

	// 2. If metadata does not exist, only an empty KWD database can be initialized.
	if !metadataExists {
		existing, err := postgresExistingBusinessTables(ctx, db, current)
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

		if _, err := db.ExecContext(ctx, postgresMetadataDDL); err != nil {
			return fmt.Errorf("create schema metadata table: %w", err)
		}
	}

	// 3. Validate the metadata table structure.
	metadataColumns, err := postgresReadColumns(ctx, db, MetadataTableName)
	if err != nil {
		return fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validatePostgresMetadataTable(metadataColumns); err != nil {
		return err
	}

	// 4. Read the schema metadata record.
	metadata, found, err := postgresReadMetadata(ctx, db)
	if err != nil {
		return fmt.Errorf("read schema metadata: %w", err)
	}

	if !found {
		existing, err := postgresExistingBusinessTables(ctx, db, current)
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
		_, err = db.ExecContext(
			ctx,
			`INSERT INTO "_kwd_schema"
				("id", "version", "description", "checksum", "updated_at")
			 VALUES (1, $1, $2::jsonb, $3, $4)`,
			current.Version,
			string(currentDescription),
			currentChecksum,
			time.Now().UTC(),
		)
		if err != nil {
			return fmt.Errorf("write schema metadata: %w", err)
		}
	} else {
		// 6. Validate the recorded schema metadata.
		if err := validatePostgresMetadata(
			metadata,
			current,
			currentDescription,
			currentChecksum,
		); err != nil {
			return err
		}
	}

	// 7. Validate all existing business tables before creating anything.
	result, err := validatePostgresTables(ctx, db, current, currentChecksum)
	if err != nil {
		return err
	}

	if len(result.InvalidTables) != 0 {
		return formatPostgresTableDifferences(result.InvalidTables)
	}

	// 8. Create missing business tables.
	for _, table := range current.Tables {
		if !postgresContainsString(result.MissingTables, table.Name) {
			continue
		}

		ddl, err := postgresCreateTableSQL(table)
		if err != nil {
			return err
		}

		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("create KWD table %q: %w", table.Name, err)
		}
	}

	// 9. Validate the resulting schema again.
	result, err = validatePostgresTables(ctx, db, current, currentChecksum)
	if err != nil {
		return err
	}

	if len(result.MissingTables) != 0 || len(result.InvalidTables) != 0 {
		return formatPostgresValidationFailure(result)
	}

	return nil
}

// ValidatePostgreSQL checks the KWD schema without changing the database.
func ValidatePostgreSQL(
	ctx context.Context,
	db *sql.DB,
) (*ValidationResult, error) {
	if db == nil {
		return nil, fmt.Errorf("validate PostgreSQL schema: database is nil")
	}

	current := Current()
	if err := current.Validate(); err != nil {
		return nil, fmt.Errorf("validate current schema: %w", err)
	}

	checksum, err := current.Checksum()
	if err != nil {
		return nil, err
	}

	// Check metadata table.
	exists, err := postgresTableExists(ctx, db, MetadataTableName)
	if err != nil {
		return nil, fmt.Errorf("check schema metadata table: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf(
			"schema metadata table %q does not exist",
			MetadataTableName,
		)
	}

	// Validate metadata table structure.
	columns, err := postgresReadColumns(ctx, db, MetadataTableName)
	if err != nil {
		return nil, fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validatePostgresMetadataTable(columns); err != nil {
		return nil, err
	}

	// Read metadata.
	metadata, found, err := postgresReadMetadata(ctx, db)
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

	if err := validatePostgresMetadata(
		metadata,
		current,
		description,
		checksum,
	); err != nil {
		return nil, err
	}

	return validatePostgresTables(ctx, db, current, checksum)
}

// validatePostgresMetadata validates the recorded schema description and checksum.
func validatePostgresMetadata(
	metadata postgresMetadata,
	current Schema,
	currentDescription []byte,
	currentChecksum string,
) error {
	var recorded Schema

	if err := json.Unmarshal(metadata.description, &recorded); err != nil {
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

// validatePostgresTables compares existing KWD tables with the current schema.
func validatePostgresTables(
	ctx context.Context,
	db *sql.DB,
	current Schema,
	checksum string,
) (*ValidationResult, error) {
	result := &ValidationResult{
		SchemaVersion: current.Version,
		Checksum:      checksum,
	}

	for _, table := range current.Tables {
		exists, err := postgresTableExists(ctx, db, table.Name)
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

		actual, err := postgresReadColumns(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"inspect KWD table %q: %w",
				table.Name,
				err,
			)
		}

		differences := comparePostgresColumns(table, actual)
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

// postgresTableExists checks whether a table exists in the current schema.
func postgresTableExists(
	ctx context.Context,
	db *sql.DB,
	name string,
) (bool, error) {
	var exists bool

	err := db.QueryRowContext(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = current_schema()
			  AND table_name = $1
			  AND table_type = 'BASE TABLE'
		)`,
		name,
	).Scan(&exists)

	return exists, err
}

// postgresExistingBusinessTables returns existing KWD business tables.
func postgresExistingBusinessTables(
	ctx context.Context,
	db *sql.DB,
	current Schema,
) ([]string, error) {
	var existing []string

	for _, table := range current.Tables {
		ok, err := postgresTableExists(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"check KWD table %q: %w",
				table.Name,
				err,
			)
		}

		if ok {
			existing = append(existing, table.Name)
		}
	}

	return existing, nil
}

// postgresReadMetadata reads the single schema metadata record.
func postgresReadMetadata(
	ctx context.Context,
	db *sql.DB,
) (postgresMetadata, bool, error) {
	var metadata postgresMetadata

	err := db.QueryRowContext(
		ctx,
		`SELECT "version", "description"::text, "checksum"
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
			return postgresMetadata{}, false, err
		}

		if count != 0 {
			return postgresMetadata{}, false, fmt.Errorf(
				"schema metadata table contains records but has no record with id=1",
			)
		}

		return postgresMetadata{}, false, nil
	}

	if err != nil {
		return postgresMetadata{}, false, err
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM "_kwd_schema"`,
	).Scan(&count); err != nil {
		return postgresMetadata{}, false, err
	}

	if count != 1 {
		return postgresMetadata{}, false, fmt.Errorf(
			"schema metadata table must contain exactly one record; found %d",
			count,
		)
	}

	return metadata, true, nil
}

// postgresReadColumns reads column definitions from PostgreSQL system catalogs.
func postgresReadColumns(
	ctx context.Context,
	db *sql.DB,
	table string,
) ([]postgresColumn, error) {
	rows, err := db.QueryContext(
		ctx,
		`SELECT
			a.attname,
			pg_catalog.format_type(a.atttypid, a.atttypmod),
			NOT a.attnotnull,
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = a.attrelid
				  AND i.indisprimary
				  AND a.attnum = ANY(i.indkey)
			)
		FROM pg_catalog.pg_attribute a
		JOIN pg_catalog.pg_class c
		  ON c.oid = a.attrelid
		JOIN pg_catalog.pg_namespace n
		  ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema()
		  AND c.relname = $1
		  AND c.relkind IN ('r', 'p')
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		ORDER BY a.attnum`,
		table,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []postgresColumn

	for rows.Next() {
		var column postgresColumn

		if err := rows.Scan(
			&column.name,
			&column.dataType,
			&column.nullable,
			&column.primary,
		); err != nil {
			return nil, err
		}

		columns = append(columns, column)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

// validatePostgresMetadataTable validates the metadata table structure.
func validatePostgresMetadataTable(actual []postgresColumn) error {
	expected := []postgresColumn{
		{
			name:     "id",
			dataType: "smallint",
			nullable: false,
			primary:  true,
		},
		{
			name:     "version",
			dataType: "integer",
			nullable: false,
		},
		{
			name:     "description",
			dataType: "jsonb",
			nullable: false,
		},
		{
			name:     "checksum",
			dataType: "character(64)",
			nullable: false,
		},
		{
			name:     "updated_at",
			dataType: "timestamp(6) without time zone",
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
			actual[i].dataType != expected[i].dataType ||
			actual[i].nullable != expected[i].nullable ||
			actual[i].primary != expected[i].primary {
			return fmt.Errorf(
				"schema metadata table %q column %q mismatch: expected %s, actual %s",
				MetadataTableName,
				expected[i].name,
				describePostgresColumn(expected[i]),
				describePostgresColumn(actual[i]),
			)
		}
	}

	return nil
}

// comparePostgresColumns compares the expected and actual table columns.
func comparePostgresColumns(
	expected Table,
	actual []postgresColumn,
) []ColumnDifference {
	actualByName := make(map[string]postgresColumn, len(actual))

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
					Expected: describeExpectedPostgresColumn(column),
					Actual:   "<missing>",
				},
			)
			continue
		}

		expectedPhysical, err := postgresPhysicalColumn(column)
		if err != nil {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: err.Error(),
					Actual:   describePostgresColumn(actualColumn),
				},
			)
			continue
		}

		if expectedPhysical.dataType != actualColumn.dataType ||
			column.Nullable != actualColumn.nullable {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: describePostgresColumn(expectedPhysical),
					Actual:   describePostgresColumn(actualColumn),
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
					Actual:   describePostgresColumn(column),
				},
			)
		}
	}

	return differences
}

// postgresPhysicalColumn maps a logical schema type to a PostgreSQL physical type.
func postgresPhysicalColumn(column Column) (postgresColumn, error) {
	result := postgresColumn{
		name:     column.Name,
		nullable: column.Nullable,
	}

	switch column.Type {
	case TypeString:
		result.dataType = "text"

	case TypeInt:
		result.dataType = "integer"

	case TypeInt64:
		result.dataType = "bigint"

	case TypeTimestamp:
		result.dataType = "timestamp(6) without time zone"

	case TypeJSON:
		result.dataType = "jsonb"

	default:
		return postgresColumn{}, fmt.Errorf(
			"unsupported logical type %q",
			column.Type,
		)
	}

	return result, nil
}

func describeExpectedPostgresColumn(column Column) string {
	physical, err := postgresPhysicalColumn(column)
	if err != nil {
		return err.Error()
	}

	return describePostgresColumn(physical)
}

func describePostgresColumn(column postgresColumn) string {
	nullability := "NOT NULL"
	if column.nullable {
		nullability = "NULL"
	}

	result := strings.ToUpper(column.dataType) + " " + nullability
	if column.primary {
		result += " PRIMARY KEY"
	}

	return result
}

// postgresCreateTableSQL generates the CREATE TABLE statement for a KWD table.
func postgresCreateTableSQL(table Table) (string, error) {
	parts := make([]string, 0, len(table.Columns))

	for _, column := range table.Columns {
		physical, err := postgresPhysicalColumn(column)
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
				postgresQuoteIdentifier(column.Name),
				strings.ToUpper(physical.dataType),
				nullability,
			),
		)
	}

	return fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",
		postgresQuoteIdentifier(table.Name),
		strings.Join(parts, ", "),
	), nil
}

func postgresQuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func formatPostgresTableDifferences(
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

func formatPostgresValidationFailure(
	result *ValidationResult,
) error {
	var messages []string

	if len(result.MissingTables) != 0 {
		messages = append(
			messages,
			"missing tables: "+strings.Join(result.MissingTables, ", "),
		)
	}

	if len(result.InvalidTables) != 0 {
		if err := formatPostgresTableDifferences(result.InvalidTables); err != nil {
			messages = append(messages, err.Error())
		}
	}

	return fmt.Errorf(
		"KWD schema validation failed: %s",
		strings.Join(messages, "; "),
	)
}

func postgresContainsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}
