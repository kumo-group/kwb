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

package database

import (
	"sync"

	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
)

// sqlite implements the DataBase interface.
type sqlite struct {
	mu     sync.RWMutex
	name   string
	tables []string
	// db *sql.DB
}

// Open initializes the SQLite database.
func (s *sqlite) Open(conf *config.DatabaseConfig) status.Status {
	return status.OkStatus()
}

// Close closes the SQLite database.
func (s *sqlite) Close() status.Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.name = ""
	s.tables = nil

	return status.OkStatus()
}

// DBName returns the database name.
func (s *sqlite) DBName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.name
}

// Tables returns the database table names.
func (s *sqlite) Tables() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return append([]string(nil), s.tables...)
}

var _ DataBase = (*sqlite)(nil)
