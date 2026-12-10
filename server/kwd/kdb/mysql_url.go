package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateURL(ctx context.Context, url *URL) error {
	if url == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(url).Error
}

func (m *mySQL) UpdateURL(ctx context.Context, url *URL) error {
	if url == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&URL{}).
		Where("id = ?", url.ID).
		Updates(map[string]any{
			"host_id":         url.HostID,
			"url":             url.URL,
			"status":          url.Status,
			"depth":           url.Depth,
			"score":           url.Score,
			"fetch_time":      url.FetchTime,
			"next_fetch_time": url.NextFetchTime,
			"fetch_interval":  url.FetchInterval,
			"retries":         url.Retries,
			"signature":       url.Signature,
			"modified_time":   url.ModifiedTime,
			"metadata":        url.Metadata,
			"created_at":      url.CreatedAt,
			"updated_at":      url.UpdatedAt,
		}).Error
}

func (m *mySQL) GetURL(ctx context.Context, id string) (*URL, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var url URL
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&url).Error; err != nil {
		return nil, err
	}

	return &url, nil
}

func (m *mySQL) ListURLs(
	ctx context.Context,
	query URLQuery,
) ([]URL, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&URL{})

	if query.HostID != nil {
		tx = tx.Where("host_id = ?", *query.HostID)
	}
	if query.URL != "" {
		tx = tx.Where("url = ?", query.URL)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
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

	var urls []URL
	if err := tx.Find(&urls).Error; err != nil {
		return nil, 0, err
	}

	return urls, total, nil
}

func (m *mySQL) DeleteURL(ctx context.Context, id string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&URL{}).Error
}
