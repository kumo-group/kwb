package seed

import (
	"context"

	"xygo/kwd/kdb"
)

// ImportAPI defines operations for importing seeds and inspecting import results.
type ImportAPI interface {
	Import(ctx context.Context, input ImportInput) (*kdb.SeedImport, error)
	GetImport(ctx context.Context, id string) (*kdb.SeedImport, error)
	ListImports(ctx context.Context, query ImportQuery) ([]kdb.SeedImport, int64, error)
	ListImportItems(
		ctx context.Context,
		query ImportItemQuery,
	) ([]kdb.SeedImportItem, int64, error)
}

// ImportInput contains the original JSON input submitted for import.
// FileName is optional for non-file submissions.
type ImportInput struct {
	FileName string
	Content  []byte
}

// ImportQuery defines filters for listing import batches.
type ImportQuery struct {
	BatchNo string
	Status  string
	Limit   int
	Offset  int
}

// ImportItemQuery defines filters for listing import items.
type ImportItemQuery struct {
	ImportID   string
	Status     string
	SourceType string
	SourceKey  string
	Host       string
	Limit      int
	Offset     int
}

func (s *Service) Import(
	ctx context.Context,
	input ImportInput,
) (*kdb.SeedImport, error) {
	return nil, nil
}

func (s *Service) GetImport(
	ctx context.Context,
	id string,
) (*kdb.SeedImport, error) {
	return s.store.GetImport(ctx, id)
}

func (s *Service) ListImports(
	ctx context.Context,
	query ImportQuery,
) ([]kdb.SeedImport, int64, error) {
	return s.store.ListImports(ctx, kdb.SeedImportQuery{
		BatchNo: query.BatchNo,
		Status:  query.Status,
		Limit:   query.Limit,
		Offset:  query.Offset,
	})
}

func (s *Service) ListImportItems(
	ctx context.Context,
	query ImportItemQuery,
) ([]kdb.SeedImportItem, int64, error) {
	return s.store.ListImportItems(ctx, kdb.SeedImportItemQuery{
		ImportID:   query.ImportID,
		Status:     query.Status,
		SourceType: query.SourceType,
		SourceKey:  query.SourceKey,
		Host:       query.Host,
		Limit:      query.Limit,
		Offset:     query.Offset,
	})
}
