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

package seed

import (
	"context"

	"xygo/kwd/kdb"
)

// SeedAPI defines operations for managing seeds.
type SeedAPI interface {
	Create(ctx context.Context, item *kdb.Seed) error
	Update(ctx context.Context, item *kdb.Seed) error
	Get(ctx context.Context, id string) (*kdb.Seed, error)
	List(ctx context.Context, query SeedQuery) ([]kdb.Seed, int64, error)
	Delete(ctx context.Context, id string) error

	ListSources(ctx context.Context, seedID string) ([]kdb.SeedSource, error)

	CreateConfig(ctx context.Context, item *kdb.SeedConfig) error
	UpdateConfig(ctx context.Context, item *kdb.SeedConfig) error
	GetConfig(ctx context.Context, seedID string) (*kdb.SeedConfig, error)
	DeleteConfig(ctx context.Context, seedID string) error
}

// SeedQuery defines filters for listing seeds.
type SeedQuery struct {
	URLID  string
	Depth  *int
	Limit  int
	Offset int
}

func (s *Service) Create(ctx context.Context, item *kdb.Seed) error {
	return s.store.CreateSeed(ctx, item)
}

func (s *Service) Update(ctx context.Context, item *kdb.Seed) error {
	return s.store.UpdateSeed(ctx, item)
}

func (s *Service) Get(ctx context.Context, id string) (*kdb.Seed, error) {
	return s.store.GetSeed(ctx, id)
}

func (s *Service) List(
	ctx context.Context,
	query SeedQuery,
) ([]kdb.Seed, int64, error) {
	return s.store.ListSeeds(ctx, kdb.SeedQuery{
		URLID:  query.URLID,
		Depth:  query.Depth,
		Limit:  query.Limit,
		Offset: query.Offset,
	})
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.store.DeleteSeed(ctx, id)
}

func (s *Service) ListSources(
	ctx context.Context,
	seedID string,
) ([]kdb.SeedSource, error) {
	return s.store.ListSeedSources(ctx, seedID)
}

func (s *Service) CreateConfig(
	ctx context.Context,
	item *kdb.SeedConfig,
) error {
	return s.store.CreateSeedConfig(ctx, item)
}

func (s *Service) UpdateConfig(
	ctx context.Context,
	item *kdb.SeedConfig,
) error {
	return s.store.UpdateSeedConfig(ctx, item)
}

func (s *Service) GetConfig(
	ctx context.Context,
	seedID string,
) (*kdb.SeedConfig, error) {
	return s.store.GetSeedConfig(ctx, seedID)
}

func (s *Service) DeleteConfig(ctx context.Context, seedID string) error {
	return s.store.DeleteSeedConfig(ctx, seedID)
}
