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

const TableSeedImport = "seed_import"

// seedImportTable returns the logical definition of the seed_import table.
func seedImportTable() Table {
	return Table{
		Name:       TableSeedImport,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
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
	}
}
