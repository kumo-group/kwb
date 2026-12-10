package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateLink(ctx context.Context, link *Link) error {
	if link == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(link).Error
}

func (m *mySQL) ListLinks(
	ctx context.Context,
	query LinkQuery,
) ([]Link, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Link{})

	if query.SourceURLID != "" {
		tx = tx.Where("source_url_id = ?", query.SourceURLID)
	}
	if query.TargetURLID != "" {
		tx = tx.Where("target_url_id = ?", query.TargetURLID)
	}
	if query.LinkType != "" {
		tx = tx.Where("link_type = ?", query.LinkType)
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

	var links []Link
	if err := tx.Find(&links).Error; err != nil {
		return nil, 0, err
	}

	return links, total, nil
}
