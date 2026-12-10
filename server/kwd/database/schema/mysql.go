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
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const mysqlMetadataDDL = "CREATE TABLE IF NOT EXISTS `_kwd_schema` (" +
	"`id` TINYINT NOT NULL, " +
	"`version` INT NOT NULL, " +
	"`description` JSON NOT NULL, " +
	"`checksum` CHAR(64) NOT NULL, " +
	"`updated_at` DATETIME(6) NOT NULL, " +
	"PRIMARY KEY (`id`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"

type mysqlColumn struct {
	name       string
	dataType   string
	columnType string
	nullable   bool
	columnKey  string
}

type mysqlMetadata struct {
	version     int
	description []byte
	checksum    string
}

// InitializeMySQL initializes the KWD schema in a MySQL database.
//
// Existing tables are never altered or dropped. Missing tables are created
// only after every existing KWD table has passed structural validation.
func InitializeMySQL(ctx context.Context, dsn string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("open MySQL database: %w", err)
	}
	defer db.Close()
	if db == nil {
		return fmt.Errorf("initialize MySQL schema: database is nil")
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
	metadataExists, err := mysqlTableExists(ctx, db, MetadataTableName)
	if err != nil {
		return fmt.Errorf("check schema metadata table: %w", err)
	}

	// 2. If metadata does not exist, only an empty KWD database can be initialized.
	if !metadataExists {
		existing, err := mysqlExistingBusinessTables(ctx, db, current)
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

		if _, err := db.ExecContext(ctx, mysqlMetadataDDL); err != nil {
			return fmt.Errorf("create schema metadata table: %w", err)
		}
	}

	// 3. Validate the metadata table structure.
	metadataColumns, err := mysqlReadColumns(ctx, db, MetadataTableName)
	if err != nil {
		return fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validateMySQLMetadataTable(metadataColumns); err != nil {
		return err
	}

	// 4. Read the schema metadata record.
	metadata, found, err := mysqlReadMetadata(ctx, db)
	if err != nil {
		return fmt.Errorf("read schema metadata: %w", err)
	}

	if !found {
		existing, err := mysqlExistingBusinessTables(ctx, db, current)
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
			"INSERT INTO `_kwd_schema` "+
				"(`id`, `version`, `description`, `checksum`, `updated_at`) "+
				"VALUES (1, ?, CAST(? AS JSON), ?, ?)",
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
		if err := validateMySQLMetadata(
			metadata,
			current,
			currentDescription,
			currentChecksum,
		); err != nil {
			return err
		}
	}

	// 7. Validate all existing business tables before creating anything.
	result, err := validateMySQLTables(ctx, db, current, currentChecksum)
	if err != nil {
		return err
	}

	if len(result.InvalidTables) != 0 {
		return formatMySQLTableDifferences(result.InvalidTables)
	}

	// 8. Create missing business tables.
	for _, table := range current.Tables {
		if !containsString(result.MissingTables, table.Name) {
			continue
		}

		ddl, err := mysqlCreateTableSQL(table)
		if err != nil {
			return err
		}

		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("create KWD table %q: %w", table.Name, err)
		}
	}

	// 9. Validate the resulting schema again.
	result, err = validateMySQLTables(ctx, db, current, currentChecksum)
	if err != nil {
		return err
	}

	if len(result.MissingTables) != 0 || len(result.InvalidTables) != 0 {
		return formatMySQLValidationFailure(result)
	}

	return nil
}

// ValidateMySQL checks the KWD schema without changing the database.
func ValidateMySQL(
	ctx context.Context,
	db *sql.DB,
) (*ValidationResult, error) {
	if db == nil {
		return nil, fmt.Errorf("validate MySQL schema: database is nil")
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
	exists, err := mysqlTableExists(ctx, db, MetadataTableName)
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
	columns, err := mysqlReadColumns(ctx, db, MetadataTableName)
	if err != nil {
		return nil, fmt.Errorf("inspect schema metadata table: %w", err)
	}

	if err := validateMySQLMetadataTable(columns); err != nil {
		return nil, err
	}

	// Read metadata.
	metadata, found, err := mysqlReadMetadata(ctx, db)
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

	if err := validateMySQLMetadata(
		metadata,
		current,
		description,
		checksum,
	); err != nil {
		return nil, err
	}

	return validateMySQLTables(ctx, db, current, checksum)
}

// validateMySQLMetadata validates the recorded schema description and checksum.
func validateMySQLMetadata(
	metadata mysqlMetadata,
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
		!bytes.Equal(recordedCanonical, currentDescription) {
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

// validateMySQLTables compares existing KWD tables with the current schema.
func validateMySQLTables(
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
		exists, err := mysqlTableExists(ctx, db, table.Name)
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

		actual, err := mysqlReadColumns(ctx, db, table.Name)
		if err != nil {
			return nil, fmt.Errorf(
				"inspect KWD table %q: %w",
				table.Name,
				err,
			)
		}

		differences := compareMySQLColumns(table, actual)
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

// mysqlTableExists checks whether a table exists in the current database.
func mysqlTableExists(
	ctx context.Context,
	db *sql.DB,
	name string,
) (bool, error) {
	var count int

	err := db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM information_schema.tables "+
			"WHERE table_schema = DATABASE() AND table_name = ?",
		name,
	).Scan(&count)

	return count != 0, err
}

// mysqlExistingBusinessTables returns existing KWD business tables.
func mysqlExistingBusinessTables(
	ctx context.Context,
	db *sql.DB,
	current Schema,
) ([]string, error) {
	var existing []string

	for _, table := range current.Tables {
		ok, err := mysqlTableExists(ctx, db, table.Name)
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

// mysqlReadMetadata reads the single schema metadata record.
func mysqlReadMetadata(
	ctx context.Context,
	db *sql.DB,
) (mysqlMetadata, bool, error) {
	var metadata mysqlMetadata
	var description []byte

	err := db.QueryRowContext(
		ctx,
		"SELECT `version`, `description`, `checksum` "+
			"FROM `_kwd_schema` WHERE `id` = 1",
	).Scan(
		&metadata.version,
		&description,
		&metadata.checksum,
	)

	if err == sql.ErrNoRows {
		var count int

		if err := db.QueryRowContext(
			ctx,
			"SELECT COUNT(*) FROM `_kwd_schema`",
		).Scan(&count); err != nil {
			return mysqlMetadata{}, false, err
		}

		if count != 0 {
			return mysqlMetadata{}, false, fmt.Errorf(
				"schema metadata table contains records but has no record with id=1",
			)
		}

		return mysqlMetadata{}, false, nil
	}

	if err != nil {
		return mysqlMetadata{}, false, err
	}

	metadata.description = append([]byte(nil), description...)

	var count int
	if err := db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM `_kwd_schema`",
	).Scan(&count); err != nil {
		return mysqlMetadata{}, false, err
	}

	if count != 1 {
		return mysqlMetadata{}, false, fmt.Errorf(
			"schema metadata table must contain exactly one record; found %d",
			count,
		)
	}

	return metadata, true, nil
}

// mysqlReadColumns reads column definitions from information_schema.
func mysqlReadColumns(
	ctx context.Context,
	db *sql.DB,
	table string,
) ([]mysqlColumn, error) {
	rows, err := db.QueryContext(
		ctx,
		"SELECT column_name, data_type, column_type, is_nullable, column_key "+
			"FROM information_schema.columns "+
			"WHERE table_schema = DATABASE() AND table_name = ? "+
			"ORDER BY ordinal_position",
		table,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []mysqlColumn

	for rows.Next() {
		var column mysqlColumn
		var nullable string

		if err := rows.Scan(
			&column.name,
			&column.dataType,
			&column.columnType,
			&nullable,
			&column.columnKey,
		); err != nil {
			return nil, err
		}

		column.nullable = nullable == "YES"
		columns = append(columns, column)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

// validateMySQLMetadataTable validates the metadata table structure.
func validateMySQLMetadataTable(actual []mysqlColumn) error {
	expected := []mysqlColumn{
		{
			name:       "id",
			dataType:   "tinyint",
			columnType: "tinyint",
			nullable:   false,
			columnKey:  "PRI",
		},
		{
			name:       "version",
			dataType:   "int",
			columnType: "int",
			nullable:   false,
		},
		{
			name:       "description",
			dataType:   "json",
			columnType: "json",
			nullable:   false,
		},
		{
			name:       "checksum",
			dataType:   "char",
			columnType: "char(64)",
			nullable:   false,
		},
		{
			name:       "updated_at",
			dataType:   "datetime",
			columnType: "datetime(6)",
			nullable:   false,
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
			!mysqlColumnTypeEqual(expected[i], actual[i]) ||
			actual[i].nullable != expected[i].nullable ||
			actual[i].columnKey != expected[i].columnKey {
			return fmt.Errorf(
				"schema metadata table %q column %q mismatch: expected %s, actual %s",
				MetadataTableName,
				expected[i].name,
				describeMySQLColumn(expected[i]),
				describeMySQLColumn(actual[i]),
			)
		}
	}

	return nil
}

// compareMySQLColumns compares the expected and actual table columns.
func compareMySQLColumns(
	expected Table,
	actual []mysqlColumn,
) []ColumnDifference {
	actualByName := make(map[string]mysqlColumn, len(actual))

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
					Expected: describeExpectedColumn(column),
					Actual:   "<missing>",
				},
			)
			continue
		}

		expectedPhysical, err := mysqlPhysicalColumn(column)
		if err != nil {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: err.Error(),
					Actual:   describeMySQLColumn(actualColumn),
				},
			)
			continue
		}

		if !mysqlColumnTypeEqual(expectedPhysical, actualColumn) ||
			column.Nullable != actualColumn.nullable {
			differences = append(
				differences,
				ColumnDifference{
					Column:   column.Name,
					Expected: describeMySQLColumn(expectedPhysical),
					Actual:   describeMySQLColumn(actualColumn),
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
					Actual:   describeMySQLColumn(column),
				},
			)
		}
	}

	return differences
}

// mysqlPhysicalColumn maps a logical schema type to a MySQL physical type.
func mysqlPhysicalColumn(column Column) (mysqlColumn, error) {
	result := mysqlColumn{
		name:     column.Name,
		nullable: column.Nullable,
	}

	switch column.Type {
	case TypeString:
		result.dataType = "text"
		result.columnType = "text"

	case TypeInt:
		result.dataType = "int"
		result.columnType = "int"

	case TypeInt64:
		result.dataType = "bigint"
		result.columnType = "bigint"

	case TypeTimestamp:
		result.dataType = "datetime"
		result.columnType = "datetime(6)"

	case TypeJSON:
		result.dataType = "json"
		result.columnType = "json"

	default:
		return mysqlColumn{}, fmt.Errorf(
			"unsupported logical type %q",
			column.Type,
		)
	}

	return result, nil
}

func mysqlColumnTypeEqual(
	expected mysqlColumn,
	actual mysqlColumn,
) bool {
	return strings.EqualFold(expected.dataType, actual.dataType) &&
		strings.EqualFold(expected.columnType, actual.columnType)
}

func describeExpectedColumn(column Column) string {
	physical, err := mysqlPhysicalColumn(column)
	if err != nil {
		return err.Error()
	}

	return describeMySQLColumn(physical)
}

func describeMySQLColumn(column mysqlColumn) string {
	nullability := "NOT NULL"
	if column.nullable {
		nullability = "NULL"
	}

	return strings.ToUpper(column.columnType) + " " + nullability
}

// mysqlCreateTableSQL generates the CREATE TABLE statement for a KWD table.
func mysqlCreateTableSQL(table Table) (string, error) {
	parts := make([]string, 0, len(table.Columns))

	for _, column := range table.Columns {
		physical, err := mysqlPhysicalColumn(column)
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

		columnName := strings.ReplaceAll(
			column.Name,
			"`",
			"``",
		)

		parts = append(
			parts,
			fmt.Sprintf(
				"`%s` %s %s",
				columnName,
				strings.ToUpper(physical.columnType),
				nullability,
			),
		)
	}

	tableName := strings.ReplaceAll(table.Name, "`", "``")

	return fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS `%s` (%s) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
		tableName,
		strings.Join(parts, ", "),
	), nil
}

func formatMySQLTableDifferences(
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

	sort.Strings(messages)

	return fmt.Errorf(
		"KWD schema validation failed: %s",
		strings.Join(messages, "; "),
	)
}

func formatMySQLValidationFailure(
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
		if err := formatMySQLTableDifferences(result.InvalidTables); err != nil {
			messages = append(messages, err.Error())
		}
	}

	return fmt.Errorf(
		"KWD schema validation failed: %s",
		strings.Join(messages, "; "),
	)
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}
