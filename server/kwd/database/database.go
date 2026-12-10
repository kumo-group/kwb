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
	"fmt"
	"strings"
	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
)

type DataBase interface {

	// Open initializes the MySQL database.
	///////////////////////////////////////////////////
	// 1. Connect to MySQL server.
	// 2. Check whether the database exists.
	// 3. If the database does not exist, create it.
	// 4. Connect to the target database.
	// 5. Check whether required tables exist.
	// 6. Create missing tables.
	// 7. Initialize database metadata.
	// 8. Open done.
	///////////////////////////////////////////////////
	Open(conf *config.DatabaseConfig) status.Status

	Close() status.Status

	DBName() string

	Tables() []string
}

// IsMySQLConfig reports whether the database configuration uses MySQL.
func IsMySQLConfig(conf *config.DatabaseConfig) bool {
	return conf != nil && strings.HasPrefix(conf.Link, "mysql:")
}

// IsPostgreSQLConfig reports whether the database configuration uses PostgreSQL.
func IsPostgreSQLConfig(conf *config.DatabaseConfig) bool {
	return conf != nil &&
		(strings.HasPrefix(conf.Link, "postgres:") ||
			strings.HasPrefix(conf.Link, "postgresql:"))
}

// IsSQLiteConfig reports whether the database configuration uses SQLite.
func IsSQLiteConfig(conf *config.DatabaseConfig) bool {
	return conf != nil && strings.HasPrefix(conf.Link, "sqlite:")
}

func CreateDatabase(conf *config.DatabaseConfig) (DataBase, error) {
	switch {
	case IsMySQLConfig(conf):
		return &mySQL{}, nil
	case IsPostgreSQLConfig(conf):
		return &postgres{}, nil
	case IsSQLiteConfig(conf):
		return &sqlite{}, nil
	default:
		return nil, fmt.Errorf("unsupported database configuration")
	}
}
