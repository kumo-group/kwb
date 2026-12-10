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

package kdb

import (
	"encoding/json"
	"time"
)

// Host represents a host record.
type Host struct {
	ID            int64           `json:"id" gorm:"primaryKey;autoIncrement:false"`
	Host          string          `json:"host"`
	Status        string          `json:"status"`
	FetchTime     *time.Time      `json:"fetch_time,omitempty"`
	NextFetchTime *time.Time      `json:"next_fetch_time,omitempty"`
	Retries       int             `json:"retries"`
	Score         float64         `json:"score"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (Host) TableName() string {
	return "host"
}

// URL represents a URL record.
type URL struct {
	ID            string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	HostID        int64           `json:"host_id"`
	URL           string          `json:"url"`
	Status        string          `json:"status"`
	Depth         int             `json:"depth"`
	Score         float64         `json:"score"`
	FetchTime     *time.Time      `json:"fetch_time,omitempty"`
	NextFetchTime *time.Time      `json:"next_fetch_time,omitempty"`
	FetchInterval int             `json:"fetch_interval"`
	Retries       int             `json:"retries"`
	Signature     *string         `json:"signature,omitempty"`
	ModifiedTime  *time.Time      `json:"modified_time,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (URL) TableName() string {
	return "url"
}

// Seed represents a seed record.
type Seed struct {
	ID        string    `json:"id" gorm:"primaryKey;autoIncrement:false"`
	URLID     string    `json:"url_id"`
	Depth     int       `json:"depth"`
	CreatedAt time.Time `json:"created_at"`
}

func (Seed) TableName() string {
	return "seed"
}

// SeedConfig represents the configuration of a seed.
type SeedConfig struct {
	ID            int64     `json:"id" gorm:"primaryKey;autoIncrement:false"`
	SeedID        string    `json:"seed_id"`
	FetchInterval int       `json:"fetch_interval"`
	MaxDepth      int       `json:"max_depth"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (SeedConfig) TableName() string {
	return "seed_config"
}

// SeedSource represents the source information of a seed.
type SeedSource struct {
	ID         string `json:"id" gorm:"primaryKey;autoIncrement:false"`
	SeedID     string `json:"seed_id"`
	SeedName   string `json:"seed_name"`
	SeedURL    string `json:"seed_url"`
	Category   string `json:"category"`
	SourceFile string `json:"source_file"`
}

func (SeedSource) TableName() string {
	return "seed_source"
}

// Discovery represents a URL discovery record.
type Discovery struct {
	ID           string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	TargetURLID  string          `json:"target_url_id"`
	SourceURLID  *string         `json:"source_url_id,omitempty"`
	SeedID       *string         `json:"seed_id,omitempty"`
	SourceType   string          `json:"source_type"`
	SourceKey    string          `json:"source_key"`
	Depth        int             `json:"depth"`
	DiscoveredAt time.Time       `json:"discovered_at"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

func (Discovery) TableName() string {
	return "discovery"
}

// Link represents a link between two URLs.
type Link struct {
	ID           string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	SourceURLID  string          `json:"source_url_id"`
	TargetURLID  string          `json:"target_url_id"`
	Anchor       *string         `json:"anchor,omitempty"`
	LinkType     string          `json:"link_type"`
	DiscoveredAt time.Time       `json:"discovered_at"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

func (Link) TableName() string {
	return "link"
}

// CrawlRun represents one crawl execution.
type CrawlRun struct {
	ID          string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	Status      string          `json:"status"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Total       int64           `json:"total"`
	Processed   int64           `json:"processed"`
	Success     int64           `json:"success"`
	Failed      int64           `json:"failed"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (CrawlRun) TableName() string {
	return "crawl_run"
}

// Fetch represents one URL fetch result.
type Fetch struct {
	ID            string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	RunID         string          `json:"run_id"`
	URLID         string          `json:"url_id"`
	Status        string          `json:"status"`
	HTTPStatus    int             `json:"http_status"`
	FetchTime     time.Time       `json:"fetch_time"`
	Duration      int64           `json:"duration"`
	ContentType   *string         `json:"content_type,omitempty"`
	ContentLength int64           `json:"content_length"`
	ContentHash   *string         `json:"content_hash,omitempty"`
	Error         *string         `json:"error,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

func (Fetch) TableName() string {
	return "fetch"
}

// SeedImport represents a seed import batch.
type SeedImport struct {
	ID          string     `json:"id" gorm:"primaryKey;autoIncrement:false"`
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

func (SeedImport) TableName() string {
	return "seed_import"
}

// SeedImportItem represents one row in a seed import batch.
type SeedImportItem struct {
	ID          string          `json:"id" gorm:"primaryKey;autoIncrement:false"`
	ImportID    string          `json:"import_id"`
	RowNo       int64           `json:"row_no"`
	URL         string          `json:"url"`
	Host        string          `json:"host"`
	SourceType  string          `json:"source_type"`
	SourceKey   string          `json:"source_key"`
	SeedID      *string         `json:"seed_id,omitempty"`
	Status      string          `json:"status"`
	Error       *string         `json:"error,omitempty"`
	RawData     json.RawMessage `json:"raw_data"`
	CreatedAt   time.Time       `json:"created_at"`
	ProcessedAt *time.Time      `json:"processed_at,omitempty"`
}

func (SeedImportItem) TableName() string {
	return "seed_import_item"
}
