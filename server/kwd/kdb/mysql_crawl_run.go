package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateCrawlRun(
	ctx context.Context,
	run *CrawlRun,
) error {
	if run == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(run).Error
}

func (m *mySQL) UpdateCrawlRun(
	ctx context.Context,
	run *CrawlRun,
) error {
	if run == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&CrawlRun{}).
		Where("id = ?", run.ID).
		Updates(map[string]any{
			"status":       run.Status,
			"started_at":   run.StartedAt,
			"completed_at": run.CompletedAt,
			"total":        run.Total,
			"processed":    run.Processed,
			"success":      run.Success,
			"failed":       run.Failed,
			"metadata":     run.Metadata,
			"created_at":   run.CreatedAt,
		}).Error
}

func (m *mySQL) GetCrawlRun(
	ctx context.Context,
	id string,
) (*CrawlRun, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var run CrawlRun
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&run).Error; err != nil {
		return nil, err
	}

	return &run, nil
}

func (m *mySQL) ListCrawlRuns(
	ctx context.Context,
	query CrawlRunQuery,
) ([]CrawlRun, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&CrawlRun{})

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

	var runs []CrawlRun
	if err := tx.Find(&runs).Error; err != nil {
		return nil, 0, err
	}

	return runs, total, nil
}
