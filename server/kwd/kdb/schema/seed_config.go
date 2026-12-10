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

const TableSeedConfig = "seed_config"

// seedConfigTable returns the logical definition of the seed configuration table.
func seedConfigTable() Table {
	return Table{
		Name:       TableSeedConfig,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeInt64},
			{Name: "seed_id", Type: TypeString},
			{Name: "fetch_interval", Type: TypeInt},
			{Name: "max_depth", Type: TypeInt},
			{Name: "created_at", Type: TypeTimestamp},
			{Name: "updated_at", Type: TypeTimestamp},
		},
	}
}
