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

// SeedQuery defines filters for listing seeds.
type SeedQuery struct {
	URLID  string
	Depth  *int
	Limit  int
	Offset int
}

// SeedConfigQuery defines filters for listing seed configurations.
type SeedConfigQuery struct {
	SeedID string
	Limit  int
	Offset int
}

// SeedSourceQuery defines filters for listing seed sources.
type SeedSourceQuery struct {
	SeedID   string
	Category string
	Limit    int
	Offset   int
}

// HostQuery defines filters for listing hosts.
type HostQuery struct {
	Host   string
	Status string
	Limit  int
	Offset int
}

// URLQuery defines filters for listing URLs.
type URLQuery struct {
	HostID *int64
	URL    string
	Status string
	Depth  *int
	Limit  int
	Offset int
}

// DiscoveryQuery defines filters for listing discovery records.
type DiscoveryQuery struct {
	TargetURLID string
	SourceURLID string
	SeedID      string
	SourceType  string
	SourceKey   string
	Depth       *int
	Limit       int
	Offset      int
}

// LinkQuery defines filters for listing links.
type LinkQuery struct {
	SourceURLID string
	TargetURLID string
	LinkType    string
	Limit       int
	Offset      int
}

// CrawlRunQuery defines filters for listing crawl runs.
type CrawlRunQuery struct {
	Status string
	Limit  int
	Offset int
}

// FetchQuery defines filters for listing fetch records.
type FetchQuery struct {
	RunID      string
	URLID      string
	Status     string
	HTTPStatus *int
	Limit      int
	Offset     int
}

// SeedImportQuery defines filters for listing seed import batches.
type SeedImportQuery struct {
	BatchNo string
	Status  string
	Limit   int
	Offset  int
}

// SeedImportItemQuery defines filters for listing seed import items.
type SeedImportItemQuery struct {
	ImportID   string
	Status     string
	SourceType string
	SourceKey  string
	Host       string
	Limit      int
	Offset     int
}
