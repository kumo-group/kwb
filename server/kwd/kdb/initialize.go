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
	"github.com/kumo-go/kutils/status"

	"xygo/kwd/config"
)

// Initialize initializes the KWD database schema.
//
// It is an independent operation and does not share the lifecycle of
// a DataBase instance. The function establishes its own connection,
// initializes the schema, and releases the connection before returning.
func Initialize(conf *config.DatabaseConfig) status.Status {
	if conf == nil {
		return status.InvalidArgumentErrorf("database config is nil")
	}

	if !IsMySQLConfig(conf) {
		return status.InvalidArgumentErrorf(
			"unsupported database configuration: %q",
			conf.Link,
		)
	}

	return initializeMySQL(conf)
}
