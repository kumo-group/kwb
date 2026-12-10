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

const TableURL = "url"

// urlTable returns the logical definition of the URL table.
func urlTable() Table {
	return Table{
		Name:       TableURL,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
			{Name: "host_id", Type: TypeInt64},
			{Name: "url", Type: TypeString},
			{Name: "status", Type: TypeString},
			{Name: "depth", Type: TypeInt},
			{Name: "score", Type: TypeFloat},
			{Name: "fetch_time", Type: TypeTimestamp, Nullable: true},
			{Name: "next_fetch_time", Type: TypeTimestamp, Nullable: true},
			{Name: "fetch_interval", Type: TypeInt},
			{Name: "retries", Type: TypeInt},
			{Name: "signature", Type: TypeString, Nullable: true},
			{Name: "modified_time", Type: TypeTimestamp, Nullable: true},
			{Name: "metadata", Type: TypeJSON, Nullable: true},
			{Name: "created_at", Type: TypeTimestamp},
			{Name: "updated_at", Type: TypeTimestamp},
		},
	}
}
