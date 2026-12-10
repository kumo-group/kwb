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

const TableDiscovery = "discovery"

// discoveryTable returns the logical definition of the discovery table.
func discoveryTable() Table {
	return Table{
		Name:       TableDiscovery,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
			{Name: "target_url_id", Type: TypeString},
			{Name: "source_url_id", Type: TypeString, Nullable: true},
			{Name: "seed_id", Type: TypeString, Nullable: true},
			{Name: "source_type", Type: TypeString},
			{Name: "source_key", Type: TypeString},
			{Name: "depth", Type: TypeInt},
			{Name: "discovered_at", Type: TypeTimestamp},
			{Name: "metadata", Type: TypeJSON, Nullable: true},
		},
	}
}
