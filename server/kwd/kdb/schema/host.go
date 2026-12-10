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

const TableHost = "host"

// hostTable returns the logical definition of the host table.
func hostTable() Table {
	return Table{
		Name: TableHost,
		Columns: []Column{
			{Name: "id", Type: TypeInt64},
			{Name: "host", Type: TypeString},
			{Name: "status", Type: TypeString},
			{Name: "fetch_interval", Type: TypeInt},
			{Name: "fetch_time", Type: TypeTimestamp, Nullable: true},
			{Name: "next_fetch_time", Type: TypeTimestamp, Nullable: true},
			{Name: "retries", Type: TypeInt},
			{Name: "score", Type: TypeFloat},
			{Name: "metadata", Type: TypeJSON, Nullable: true},
			{Name: "created_at", Type: TypeTimestamp},
			{Name: "updated_at", Type: TypeTimestamp},
		},
	}
}
