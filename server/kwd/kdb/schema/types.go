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

// Package schema defines the logical schema of the KWD database.
package schema

// Version is the current KWD database schema version.
const Version = 1

// DataType is a logical database type. The MySQL implementation maps these
// types to their corresponding MySQL column types.
type DataType string

const (
	TypeString    DataType = "string"
	TypeInt       DataType = "int"
	TypeInt64     DataType = "int64"
	TypeFloat     DataType = "float"
	TypeBool      DataType = "bool"
	TypeTimestamp DataType = "timestamp"
	TypeJSON      DataType = "json"
)

// Column describes one column in a KWD table.
type Column struct {
	Name     string   `json:"name"`
	Type     DataType `json:"type"`
	Length   int      `json:"length,omitempty"`
	Nullable bool     `json:"nullable"`
}

// Table describes the columns managed by KWD for one database table.
type Table struct {
	Name       string   `json:"name"`
	PrimaryKey string   `json:"primary_key,omitempty"`
	Columns    []Column `json:"columns"`
}

// Schema is the complete logical schema supported by KWD.
type Schema struct {
	Version int     `json:"version"`
	Tables  []Table `json:"tables"`
}
