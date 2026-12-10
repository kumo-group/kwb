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
	"fmt"
	"strings"

	"xygo/kwd/config"
)

// IsMySQLConfig reports whether the database configuration uses MySQL.
func IsMySQLConfig(conf *config.DatabaseConfig) bool {
	return conf != nil &&
		strings.HasPrefix(strings.TrimSpace(conf.Link), "mysql:")
}

// CreateDatabase creates a database implementation for the given configuration.
// It does not establish a connection or initialize the database schema.
func CreateDatabase(conf *config.DatabaseConfig) (DataBase, error) {
	if conf == nil {
		return nil, fmt.Errorf("database config is nil")
	}

	link := strings.TrimSpace(conf.Link)
	if link == "" {
		return nil, fmt.Errorf("database link is empty")
	}

	if !IsMySQLConfig(conf) {
		return nil, fmt.Errorf("unsupported database configuration: %q", link)
	}

	return &mySQL{}, nil
}
