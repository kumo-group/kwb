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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const (
	// Version is the current KWD database schema version.
	Version = 1

	// MetadataTableName stores the schema metadata for a KWD database.
	MetadataTableName = "_kwd_schema"

	// Business table names.
	TableSeed           = "seed"
	TableSeedSource     = "seed_source"
	TableSeedImport     = "seed_import"
	TableSeedImportItem = "seed_import_item"
)

// DataType is a dialect-independent SQL data type.
// The database dialect maps these logical types to its native SQL types.
type DataType string

const (
	TypeString    DataType = "string"
	TypeInt       DataType = "int"
	TypeInt64     DataType = "int64"
	TypeTimestamp DataType = "timestamp"
	TypeJSON      DataType = "json"
)

// Column describes one column in a KWD table.
type Column struct {
	Name     string   `json:"name"`
	Type     DataType `json:"type"`
	Nullable bool     `json:"nullable"`
}

// Table describes the columns managed by KWD for one table.
type Table struct {
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
}

// Schema is the complete, dialect-independent KWD schema definition.
//
// Constraints and indexes are intentionally not represented yet. They must
// only be added after their semantics have been explicitly defined.
type Schema struct {
	Version int     `json:"version"`
	Tables  []Table `json:"tables"`
}

// Current returns the schema definition supported by this version of KWD.
func Current() Schema {
	return Schema{
		Version: Version,
		Tables: []Table{
			{
				Name: TableSeed,
				Columns: []Column{
					{Name: "id", Type: TypeString},
					{Name: "host_id", Type: TypeInt64},
					{Name: "host", Type: TypeString},
					{Name: "url", Type: TypeString},
					{Name: "depth", Type: TypeInt},
				},
			},
			{
				Name: TableSeedSource,
				Columns: []Column{
					{Name: "seed_id", Type: TypeString},
					{Name: "seed_name", Type: TypeString},
					{Name: "seed_url", Type: TypeString},
					{Name: "category", Type: TypeString},
					{Name: "source_file", Type: TypeString},
				},
			},
			{
				Name: TableSeedImport,
				Columns: []Column{
					{Name: "id", Type: TypeString},
					{Name: "batch_no", Type: TypeString},
					{Name: "file_name", Type: TypeString},
					{Name: "file_path", Type: TypeString},
					{Name: "file_size", Type: TypeInt64},
					{Name: "status", Type: TypeString},
					{Name: "total", Type: TypeInt64},
					{Name: "processed", Type: TypeInt64},
					{Name: "success", Type: TypeInt64},
					{Name: "failed", Type: TypeInt64},
					{Name: "created_at", Type: TypeTimestamp},
					{Name: "completed_at", Type: TypeTimestamp, Nullable: true},
				},
			},
			{
				Name: TableSeedImportItem,
				Columns: []Column{
					{Name: "id", Type: TypeString},
					{Name: "import_id", Type: TypeString},
					{Name: "row_no", Type: TypeInt64},
					{Name: "url", Type: TypeString},
					{Name: "host", Type: TypeString},
					{Name: "source_type", Type: TypeString},
					{Name: "source_key", Type: TypeString},
					{Name: "seed_id", Type: TypeString},
					{Name: "status", Type: TypeString},
					{Name: "error", Type: TypeString},
					{Name: "raw_data", Type: TypeJSON},
					{Name: "created_at", Type: TypeTimestamp},
					{Name: "processed_at", Type: TypeTimestamp, Nullable: true},
				},
			},
		},
	}
}

// CanonicalJSON returns the deterministic JSON representation of the schema.
func (s Schema) CanonicalJSON() ([]byte, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("marshal schema: %w", err)
	}
	return data, nil
}

// Checksum returns the SHA-256 checksum of the canonical schema description.
func (s Schema) Checksum() (string, error) {
	data, err := s.CanonicalJSON()
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Validate checks the internal consistency of a schema definition.
// It does not inspect or modify a database.
func (s Schema) Validate() error {
	if s.Version <= 0 {
		return fmt.Errorf("schema version must be positive")
	}
	if len(s.Tables) == 0 {
		return fmt.Errorf("schema must contain at least one table")
	}

	tableNames := make(map[string]struct{}, len(s.Tables))
	for _, table := range s.Tables {
		if table.Name == "" {
			return fmt.Errorf("schema contains a table with an empty name")
		}
		if table.Name == MetadataTableName {
			return fmt.Errorf("table name %q is reserved", MetadataTableName)
		}
		if _, exists := tableNames[table.Name]; exists {
			return fmt.Errorf("duplicate table %q", table.Name)
		}
		tableNames[table.Name] = struct{}{}

		if len(table.Columns) == 0 {
			return fmt.Errorf("table %q has no columns", table.Name)
		}

		columnNames := make(map[string]struct{}, len(table.Columns))
		for _, column := range table.Columns {
			if column.Name == "" {
				return fmt.Errorf("table %q contains a column with an empty name", table.Name)
			}
			if _, exists := columnNames[column.Name]; exists {
				return fmt.Errorf("table %q has duplicate column %q", table.Name, column.Name)
			}
			columnNames[column.Name] = struct{}{}

			switch column.Type {
			case TypeString, TypeInt, TypeInt64, TypeTimestamp, TypeJSON:
			default:
				return fmt.Errorf(
					"table %q column %q has unsupported logical type %q",
					table.Name, column.Name, column.Type,
				)
			}
		}
	}

	return nil
}
