package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateDiscovery(
	ctx context.Context,
	discovery *Discovery,
) error {
	if discovery == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(discovery).Error
}

func (m *mySQL) ListDiscoveries(
	ctx context.Context,
	query DiscoveryQuery,
) ([]Discovery, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Discovery{})

	if query.TargetURLID != "" {
		tx = tx.Where("target_url_id = ?", query.TargetURLID)
	}
	if query.SourceURLID != "" {
		tx = tx.Where("source_url_id = ?", query.SourceURLID)
	}
	if query.SeedID != "" {
		tx = tx.Where("seed_id = ?", query.SeedID)
	}
	if query.SourceType != "" {
		tx = tx.Where("source_type = ?", query.SourceType)
	}
	if query.SourceKey != "" {
		tx = tx.Where("source_key = ?", query.SourceKey)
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

	var discoveries []Discovery
	if err := tx.Find(&discoveries).Error; err != nil {
		return nil, 0, err
	}

	return discoveries, total, nil
}
