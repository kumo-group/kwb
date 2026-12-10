package kdb

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

func (m *mySQL) CreateImport(
	ctx context.Context,
	item *SeedImport,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if item == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).Create(item).Error
}

func (m *mySQL) UpdateImport(
	ctx context.Context,
	item *SeedImport,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if item == nil {
		return gorm.ErrInvalidData
	}

	return db.WithContext(ctx).
		Model(&SeedImport{}).
		Where("id = ?", item.ID).
		Updates(map[string]any{
			"batch_no":     item.BatchNo,
			"file_name":    item.FileName,
			"file_path":    item.FilePath,
			"file_size":    item.FileSize,
			"status":       item.Status,
			"total":        item.Total,
			"processed":    item.Processed,
			"success":      item.Success,
			"failed":       item.Failed,
			"created_at":   item.CreatedAt,
			"completed_at": item.CompletedAt,
		}).Error
}

func (m *mySQL) GetImport(
	ctx context.Context,
	id string,
) (*SeedImport, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var item SeedImport
	err = db.WithContext(ctx).
		Where("id = ?", id).
		Take(&item).Error
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (m *mySQL) ListImports(
	ctx context.Context,
	query SeedImportQuery,
) ([]SeedImport, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&SeedImport{})

	if query.BatchNo != "" {
		tx = tx.Where("batch_no = ?", query.BatchNo)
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

	var items []SeedImport
	if err := tx.Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (m *mySQL) CreateImportItems(
	ctx context.Context,
	items []SeedImportItem,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if len(items) == 0 {
		return nil
	}

	for i := range items {
		if !json.Valid(items[i].RawData) {
			return fmt.Errorf("item %d: raw_data must contain valid JSON", i)
		}
	}

	return db.WithContext(ctx).Create(&items).Error
}

func (m *mySQL) UpdateImportItem(
	ctx context.Context,
	item *SeedImportItem,
) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	if item == nil {
		return gorm.ErrInvalidData
	}
	if !json.Valid(item.RawData) {
		return fmt.Errorf("raw_data must contain valid JSON")
	}

	return db.WithContext(ctx).
		Model(&SeedImportItem{}).
		Where("id = ?", item.ID).
		Updates(map[string]any{
			"import_id":    item.ImportID,
			"row_no":       item.RowNo,
			"url":          item.URL,
			"host":         item.Host,
			"source_type":  item.SourceType,
			"source_key":   item.SourceKey,
			"seed_id":      item.SeedID,
			"status":       item.Status,
			"error":        item.Error,
			"raw_data":     item.RawData,
			"created_at":   item.CreatedAt,
			"processed_at": item.ProcessedAt,
		}).Error
}

func (m *mySQL) GetImportItem(
	ctx context.Context,
	id string,
) (*SeedImportItem, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var item SeedImportItem
	err = db.WithContext(ctx).
		Where("id = ?", id).
		Take(&item).Error
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (m *mySQL) ListImportItems(
	ctx context.Context,
	query SeedImportItemQuery,
) ([]SeedImportItem, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&SeedImportItem{})

	if query.ImportID != "" {
		tx = tx.Where("import_id = ?", query.ImportID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.SourceType != "" {
		tx = tx.Where("source_type = ?", query.SourceType)
	}
	if query.SourceKey != "" {
		tx = tx.Where("source_key = ?", query.SourceKey)
	}
	if query.Host != "" {
		tx = tx.Where("host = ?", query.Host)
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

	var items []SeedImportItem
	if err := tx.Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}
