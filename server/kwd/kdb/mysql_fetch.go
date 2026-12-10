package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateFetch(ctx context.Context, fetch *Fetch) error {
	if fetch == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(fetch).Error
}

func (m *mySQL) ListFetches(
	ctx context.Context,
	query FetchQuery,
) ([]Fetch, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Fetch{})

	if query.RunID != "" {
		tx = tx.Where("run_id = ?", query.RunID)
	}
	if query.URLID != "" {
		tx = tx.Where("url_id = ?", query.URLID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.HTTPStatus != nil {
		tx = tx.Where("http_status = ?", *query.HTTPStatus)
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

	var fetches []Fetch
	if err := tx.Find(&fetches).Error; err != nil {
		return nil, 0, err
	}

	return fetches, total, nil
}
