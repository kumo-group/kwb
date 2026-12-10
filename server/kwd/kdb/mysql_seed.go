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
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateSeed(ctx context.Context, seed *Seed) error {
	if seed == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(seed).Error
}

func (m *mySQL) UpdateSeed(ctx context.Context, seed *Seed) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if seed == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).
		Model(&Seed{}).
		Where("id = ?", seed.ID).
		Updates(map[string]any{
			"url_id":     seed.URLID,
			"depth":      seed.Depth,
			"created_at": seed.CreatedAt,
		}).Error
}

func (m *mySQL) GetSeed(ctx context.Context, id string) (*Seed, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var seed Seed
	err = db.WithContext(ctx).
		Where("id = ?", id).
		Take(&seed).Error
	if err != nil {
		return nil, err
	}

	return &seed, nil
}

func (m *mySQL) ListSeeds(
	ctx context.Context,
	query SeedQuery,
) ([]Seed, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Seed{})

	if query.URLID != "" {
		tx = tx.Where("url_id = ?", query.URLID)
	}
	if query.Depth != nil {
		tx = tx.Where("depth = ?", *query.Depth)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var seeds []Seed
	if err := tx.Find(&seeds).Error; err != nil {
		return nil, 0, err
	}

	return seeds, total, nil
}

func (m *mySQL) DeleteSeed(ctx context.Context, id string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Seed{}).Error
}

func (m *mySQL) CreateSeedSource(
	ctx context.Context,
	source *SeedSource,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if source == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).Create(source).Error
}

func (m *mySQL) ListSeedSources(
	ctx context.Context,
	seedID string,
) ([]SeedSource, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var sources []SeedSource
	err = db.WithContext(ctx).
		Where("seed_id = ?", seedID).
		Find(&sources).Error
	if err != nil {
		return nil, err
	}

	return sources, nil
}

func (m *mySQL) DeleteSeedSource(ctx context.Context, id string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&SeedSource{}).Error
}

func (m *mySQL) CreateSeedConfig(
	ctx context.Context,
	config *SeedConfig,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if config == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).Create(config).Error
}

func (m *mySQL) UpdateSeedConfig(
	ctx context.Context,
	config *SeedConfig,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if config == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).
		Model(&SeedConfig{}).
		Where("id = ?", config.ID).
		Updates(map[string]any{
			"seed_id":        config.SeedID,
			"fetch_interval": config.FetchInterval,
			"max_depth":      config.MaxDepth,
			"created_at":     config.CreatedAt,
			"updated_at":     config.UpdatedAt,
		}).Error
}

func (m *mySQL) GetSeedConfig(
	ctx context.Context,
	seedID string,
) (*SeedConfig, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var config SeedConfig
	err = db.WithContext(ctx).
		Where("seed_id = ?", seedID).
		Take(&config).Error
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (m *mySQL) DeleteSeedConfig(ctx context.Context, seedID string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("seed_id = ?", seedID).
		Delete(&SeedConfig{}).Error
}
