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

package kdb

import (
	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
)

// DataBase defines the public KDB database interface.
type DataBase interface {
	// Open connects to an existing database.
	// It does not initialize or modify the database schema.
	Open(conf *config.DatabaseConfig) status.Status

	// Close closes the database connection.
	Close() status.Status

	// DBName returns the connected database name.
	DBName() string

	// Tables returns the names of existing tables.
	Tables() []string

	// Data operations.
	Store
}
