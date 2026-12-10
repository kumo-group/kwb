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

const TableCrawlRun = "crawl_run"

// crawlRunTable returns the logical definition of the crawl_run table.
func crawlRunTable() Table {
	return Table{
		Name:       TableCrawlRun,
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: TypeString, Length: 191},
			{Name: "status", Type: TypeString},
			{Name: "started_at", Type: TypeTimestamp},
			{Name: "completed_at", Type: TypeTimestamp, Nullable: true},
			{Name: "total", Type: TypeInt64},
			{Name: "processed", Type: TypeInt64},
			{Name: "success", Type: TypeInt64},
			{Name: "failed", Type: TypeInt64},
			{Name: "metadata", Type: TypeJSON, Nullable: true},
			{Name: "created_at", Type: TypeTimestamp},
		},
	}
}
