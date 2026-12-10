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
	return nil
}

func (s *Service) Update(ctx context.Context, item *kdb.Seed) error {
	return nil
}

func (s *Service) Get(ctx context.Context, id string) (*kdb.Seed, error) {
	return nil, nil
}

func (s *Service) List(
	ctx context.Context,
	query SeedQuery,
) ([]kdb.Seed, int64, error) {
	return nil, 0, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return nil
}

func (s *Service) ListSources(
	ctx context.Context,
	seedID string,
) ([]kdb.SeedSource, error) {
	return nil, nil
}

func (s *Service) CreateConfig(
	ctx context.Context,
	item *kdb.SeedConfig,
) error {
	return nil
}

func (s *Service) UpdateConfig(
	ctx context.Context,
	item *kdb.SeedConfig,
) error {
	return nil
}

func (s *Service) GetConfig(
	ctx context.Context,
	seedID string,
) (*kdb.SeedConfig, error) {
	return nil, nil
}

func (s *Service) DeleteConfig(ctx context.Context, seedID string) error {
	return nil
}
