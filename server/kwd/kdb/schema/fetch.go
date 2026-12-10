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

const TableFetch = "fetch"

// fetchTable returns the logical definition of the fetch table.
func fetchTable() Table {
	return Table{
		Name:       TableFetch,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
			{Name: "run_id", Type: TypeString},
			{Name: "url_id", Type: TypeString},
			{Name: "status", Type: TypeString},
			{Name: "http_status", Type: TypeInt},
			{Name: "fetch_time", Type: TypeTimestamp},
			{Name: "duration", Type: TypeInt64},
			{Name: "content_type", Type: TypeString, Nullable: true},
			{Name: "content_length", Type: TypeInt64},
			{Name: "content_hash", Type: TypeString, Nullable: true},
			{Name: "error", Type: TypeString, Nullable: true},
			{Name: "metadata", Type: TypeJSON, Nullable: true},
			{Name: "created_at", Type: TypeTimestamp},
		},
	}
}
