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

// tables returns all table definitions in a stable order.
func tables() []Table {
	return []Table{
		hostTable(),
		urlTable(),
		seedTable(),
		seedSourceTable(),
		discoveryTable(),
		linkTable(),
		crawlRunTable(),
		fetchTable(),
		seedImportTable(),
		seedImportItemTable(),
		seedConfigTable(),
	}
}

// Current returns the complete KWD database schema.
func Current() Schema {
	return Schema{
		Version: Version,
		Tables:  Tables(),
	}
}

// Tables returns all KWD table definitions.
func Tables() []Table {
	return tables()
}

// Lookup returns the table definition with the given name.
func Lookup(name string) (Table, bool) {
	for _, table := range tables() {
		if table.Name == name {
			return table, true
		}
	}

	return Table{}, false
}

// TableNames returns all KWD table names in schema order.
func TableNames() []string {
	all := tables()
	names := make([]string, 0, len(all))

	for _, table := range all {
		names = append(names, table.Name)
	}

	return names
}
