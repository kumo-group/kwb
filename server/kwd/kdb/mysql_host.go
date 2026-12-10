package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateHost(ctx context.Context, host *Host) error {
	if host == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(host).Error
}

func (m *mySQL) UpdateHost(ctx context.Context, host *Host) error {
	if host == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&Host{}).
		Where("id = ?", host.ID).
		Updates(map[string]any{
			"host":            host.Host,
			"status":          host.Status,
			"fetch_time":      host.FetchTime,
			"next_fetch_time": host.NextFetchTime,
			"retries":         host.Retries,
			"score":           host.Score,
			"metadata":        host.Metadata,
			"created_at":      host.CreatedAt,
			"updated_at":      host.UpdatedAt,
		}).Error
}

func (m *mySQL) GetHost(ctx context.Context, id int64) (*Host, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var host Host
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&host).Error; err != nil {
		return nil, err
	}

	return &host, nil
}

func (m *mySQL) ListHosts(
	ctx context.Context,
	query HostQuery,
) ([]Host, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Host{})

	if query.Host != "" {
		tx = tx.Where("host = ?", query.Host)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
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

	var hosts []Host
	if err := tx.Find(&hosts).Error; err != nil {
		return nil, 0, err
	}

	return hosts, total, nil
}

func (m *mySQL) DeleteHost(ctx context.Context, id int64) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Host{}).Error
}
