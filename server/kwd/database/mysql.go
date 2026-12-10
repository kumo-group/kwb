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
	"xygo/kwd/config"

	"github.com/kumo-go/kutils/status"
)

// mySQL implements the DataBase interface.
type mySQL struct{}

// Open initializes the mySQL database.
func (m *mySQL) Open(conf config.Config) status.Status {
	return status.OkStatus()
}

// Close closes the mySQL database.
func (m *mySQL) Close() status.Status {
	return status.OkStatus()
}

// DBName returns the database name.
func (m *mySQL) DBName() string {
	return ""
}

// Tables returns the database table names.
func (m *mySQL) Tables() []string {
	return nil
}
