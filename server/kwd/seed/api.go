// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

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
