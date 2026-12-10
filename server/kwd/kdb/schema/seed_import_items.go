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

const TableSeedImportItem = "seed_import_item"

// seedImportItemTable returns the logical definition of the seed_import_item table.
func seedImportItemTable() Table {
	return Table{
		Name:       TableSeedImportItem,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
			{Name: "import_id", Type: TypeString},
			{Name: "row_no", Type: TypeInt64},
			{Name: "url", Type: TypeString},
			{Name: "host", Type: TypeString},
			{Name: "source_type", Type: TypeString},
			{Name: "source_key", Type: TypeString},
			{Name: "seed_id", Type: TypeString, Nullable: true},
			{Name: "status", Type: TypeString},
			{Name: "error", Type: TypeString, Nullable: true},
			{Name: "raw_data", Type: TypeJSON},
			{Name: "created_at", Type: TypeTimestamp},
			{Name: "processed_at", Type: TypeTimestamp, Nullable: true},
		},
	}
}
