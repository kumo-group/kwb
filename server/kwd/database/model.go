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

package database

import (
	"encoding/json"
	"time"
)

// Seed represents a discovered host.
type Seed struct {
	ID      string       `json:"id"`
	HostID  int64        `json:"host_id"`
	Host    string       `json:"host"`
	URL     string       `json:"url"`
	Depth   int          `json:"depth"`
	Sources []SeedSource `json:"sources"`
}

// SeedSource represents the source from which a seed was discovered.
type SeedSource struct {
	SeedID     string `json:"seed_id"`
	SeedName   string `json:"seed_name"`
	SeedURL    string `json:"seed_url"`
	Category   string `json:"category"`
	SourceFile string `json:"source_file"`
}

// SeedImport represents one import batch.
type SeedImport struct {
	ID          string     `json:"_id"`
	BatchNo     string     `json:"batch_no"`
	FileName    string     `json:"file_name"`
	FilePath    string     `json:"file_path"`
	FileSize    int64      `json:"file_size"`
	Status      string     `json:"status"`
	Total       int64      `json:"total"`
	Processed   int64      `json:"processed"`
	Success     int64      `json:"success"`
	Failed      int64      `json:"failed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// SeedImportItem represents one record in an import batch.
type SeedImportItem struct {
	ID          string          `json:"_id"`
	ImportID    string          `json:"import_id"`
	RowNo       int64           `json:"row_no"`
	URL         string          `json:"url"`
	Host        string          `json:"host"`
	SourceType  string          `json:"source_type"`
	SourceKey   string          `json:"source_key"`
	SeedID      string          `json:"seed_id,omitempty"`
	Status      string          `json:"status"`
	Error       string          `json:"error,omitempty"`
	RawData     json.RawMessage `json:"raw_data"`
	CreatedAt   time.Time       `json:"created_at"`
	ProcessedAt *time.Time      `json:"processed_at,omitempty"`
}
