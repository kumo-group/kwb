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

import "context"

// SeedImportStore defines database operations for seed imports and import items.
type SeedImportStore interface {
	// Import batch operations.

	CreateImport(ctx context.Context, item *SeedImport) error
	UpdateImport(ctx context.Context, item *SeedImport) error
	GetImport(ctx context.Context, id string) (*SeedImport, error)
	ListImports(ctx context.Context, query SeedImportQuery) ([]SeedImport, int64, error)

	// Import item operations.

	CreateImportItems(ctx context.Context, items []SeedImportItem) error
	UpdateImportItem(ctx context.Context, item *SeedImportItem) error
	GetImportItem(ctx context.Context, id string) (*SeedImportItem, error)
	ListImportItems(ctx context.Context, query SeedImportItemQuery) ([]SeedImportItem, int64, error)
}
