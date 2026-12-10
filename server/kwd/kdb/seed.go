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

// SeedStore defines database operations for seeds and their configuration
// and source information.
type SeedStore interface {
	// Seed operations.

	CreateSeed(ctx context.Context, seed *Seed) error
	UpdateSeed(ctx context.Context, seed *Seed) error
	GetSeed(ctx context.Context, id string) (*Seed, error)
	ListSeeds(ctx context.Context, query SeedQuery) ([]Seed, int64, error)
	DeleteSeed(ctx context.Context, id string) error

	// Seed source operations.

	CreateSeedSource(ctx context.Context, source *SeedSource) error
	ListSeedSources(ctx context.Context, seedID string) ([]SeedSource, error)
	DeleteSeedSource(ctx context.Context, id string) error

	// Seed configuration operations.

	CreateSeedConfig(ctx context.Context, config *SeedConfig) error
	UpdateSeedConfig(ctx context.Context, config *SeedConfig) error
	GetSeedConfig(ctx context.Context, seedID string) (*SeedConfig, error)
	DeleteSeedConfig(ctx context.Context, seedID string) error
}
