package seed

import (
	"xygo/kwd/config"
	"xygo/kwd/kdb"
)

// API defines the local Seed module API.
type API interface {
	SeedAPI
	ImportAPI
}

// Service implements the Seed module API.
type Service struct {
	store     kdb.Store
	importDir string
}

// New creates a Seed module service.
//
// The supplied KDB store must already be connected.
// Database connection and schema initialization remain the caller's responsibility.
func New(store kdb.Store, conf config.SeedConfig) *Service {
	return &Service{
		store:     store,
		importDir: conf.Import.DataDir,
	}
}
