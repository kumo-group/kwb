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
	"context"
	"fmt"
	"strings"
	"xygo/kwd/config"
	"xygo/kwd/database/schema"

	"github.com/kumo-go/kutils/status"
)

// SeedStore manages seeds and their sources.
type SeedStore interface {
	// CreateSeed creates a seed and its associated sources atomically.
	CreateSeed(ctx context.Context, seed *Seed) error

	// UpdateSeed updates a seed and replaces its associated sources atomically.
	UpdateSeed(ctx context.Context, seed *Seed) error

	// GetSeed returns a seed by ID, including its sources.
	GetSeed(ctx context.Context, id string) (*Seed, error)

	// ListSeeds returns seeds matching the query and the total number of matches.
	ListSeeds(ctx context.Context, query SeedQuery) ([]Seed, int64, error)

	// DeleteSeed deletes a seed and its associated sources atomically.
	DeleteSeed(ctx context.Context, id string) error

	// ListSeedSources returns all sources associated with a seed.
	ListSeedSources(ctx context.Context, seedID string) ([]SeedSource, error)
}

// ImportStore manages seed imports and their items.
type ImportStore interface {
	// CreateImport creates an import batch.
	CreateImport(ctx context.Context, item *SeedImport) error

	// UpdateImport updates an import batch.
	UpdateImport(ctx context.Context, item *SeedImport) error

	// GetImport returns an import batch by ID.
	GetImport(ctx context.Context, id string) (*SeedImport, error)

	// ListImports returns import batches matching the query.
	ListImports(ctx context.Context, query SeedImportQuery) ([]SeedImport, int64, error)

	// CreateImportItems inserts multiple import items atomically.
	CreateImportItems(ctx context.Context, items []SeedImportItem) error

	// UpdateImportItem updates an import item's processing result.
	UpdateImportItem(ctx context.Context, item *SeedImportItem) error

	// GetImportItem returns an import item by ID.
	GetImportItem(ctx context.Context, id string) (*SeedImportItem, error)

	// ListImportItems returns import items matching the query.
	ListImportItems(ctx context.Context, query SeedImportItemQuery) ([]SeedImportItem, int64, error)
}

// Store is the complete KWD data access interface.
type Store interface {
	SeedStore
	ImportStore
}

// SeedQuery defines seed query conditions.
type SeedQuery struct {
	Host  string
	URL   string
	Depth *int

	Limit  int
	Offset int
}

// SeedImportQuery defines import batch query conditions.
type SeedImportQuery struct {
	BatchNo string
	Status  string

	Limit  int
	Offset int
}

// SeedImportItemQuery defines import item query conditions.
type SeedImportItemQuery struct {
	ImportID   string
	Status     string
	SourceType string
	SourceKey  string
	Host       string

	Limit  int
	Offset int
}
type DataBase interface {

	// Open establishes a connection to the target database.
	//
	// 1. Connect to the database server.
	// 2. Check whether the target database exists.
	// 3. Create the target database if it does not exist.
	// 4. Connect to the target database.
	// 5. Load the existing table names.
	// 6. Open done.
	Open(conf *config.DatabaseConfig) status.Status

	Close() status.Status

	DBName() string

	Tables() []string

	// Data operations.
	Store
}

// IsMySQLConfig reports whether the database configuration uses MySQL.
func IsMySQLConfig(conf *config.DatabaseConfig) bool {
	return conf != nil && strings.HasPrefix(conf.Link, "mysql:")
}

// IsPostgreSQLConfig reports whether the database configuration uses PostgreSQL.
func IsPostgreSQLConfig(conf *config.DatabaseConfig) bool {
	return conf != nil &&
		(strings.HasPrefix(conf.Link, "postgres:") ||
			strings.HasPrefix(conf.Link, "postgresql:"))
}

// IsSQLiteConfig reports whether the database configuration uses SQLite.
func IsSQLiteConfig(conf *config.DatabaseConfig) bool {
	return conf != nil && strings.HasPrefix(conf.Link, "sqlite:")
}

func CreateDatabase(conf *config.DatabaseConfig) (DataBase, error) {
	switch {
	case IsMySQLConfig(conf):
		return &mySQL{}, nil
	case IsPostgreSQLConfig(conf):
		return &postgres{}, nil
	case IsSQLiteConfig(conf):
		return &sqlite{}, nil
	default:
		return nil, fmt.Errorf("unsupported database configuration")
	}
}

func InitializeDatabase(conf *config.DatabaseConfig) error {
	if conf == nil {
		return fmt.Errorf("database config is nil")
	}

	link := strings.TrimSpace(conf.Link)
	if link == "" {
		return fmt.Errorf("database link is empty")
	}

	ctx := context.Background()

	switch {
	case IsMySQLConfig(conf):
		dsn := strings.TrimPrefix(link, "mysql:")
		return schema.InitializeMySQL(ctx, dsn)

	case IsPostgreSQLConfig(conf):
		return schema.InitializePostgreSQL(ctx, link)

	case IsSQLiteConfig(conf):
		dsn := strings.TrimPrefix(link, "sqlite:")
		return schema.InitializeSQLite(ctx, dsn)

	default:
		return fmt.Errorf("unsupported database configuration: %q", link)
	}
}
