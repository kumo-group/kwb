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

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validConfigYAML = `
version: 1

kwd:
  data_dir: ./data/kwd
  database:
    link: "mysql:root:123456@tcp(127.0.0.1:3306)/kwd?loc=Local&parseTime=true"

seed:
  import:
    data_dir: ./data/kwd/seed/imports
`

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "kwd.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeConfig(t, validConfigYAML)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Version != 1 {
		t.Errorf("Version = %d, want 1", cfg.Version)
	}
	if cfg.KWD.DataDir != "./data/kwd" {
		t.Errorf("KWD.DataDir = %q, want %q", cfg.KWD.DataDir, "./data/kwd")
	}

	wantLink := "mysql:root:123456@tcp(127.0.0.1:3306)/kwd?loc=Local&parseTime=true"
	if cfg.KWD.Database.Link != wantLink {
		t.Errorf("KWD.Database.Link = %q, want %q", cfg.KWD.Database.Link, wantLink)
	}

	if cfg.Seed.Import.DataDir != "./data/kwd/seed/imports" {
		t.Errorf(
			"Seed.Import.DataDir = %q, want %q",
			cfg.Seed.Import.DataDir,
			"./data/kwd/seed/imports",
		)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want file-not-found error")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := writeConfig(t, `
version: [
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want YAML decoding error")
	}
}

func TestLoadUnknownField(t *testing.T) {
	path := writeConfig(t, `
version: 1
kwd:
  database:
    link: mysql:test
    unknown: value
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want unknown-field error")
	}
	if !strings.Contains(err.Error(), "unknown") {
		t.Errorf("Load() error = %q, want unknown-field error", err)
	}
}

func TestLoadMultipleDocuments(t *testing.T) {
	path := writeConfig(t, validConfigYAML+`
---
version: 1
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want multiple-document error")
	}
	if !strings.Contains(err.Error(), "multiple YAML documents") {
		t.Errorf("Load() error = %q, want multiple-document error", err)
	}
}

func TestLoadInvalidVersion(t *testing.T) {
	path := writeConfig(t, strings.Replace(
		validConfigYAML,
		"version: 1",
		"version: 2",
		1,
	))

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want unsupported-version error")
	}
	if !strings.Contains(err.Error(), "unsupported config version") {
		t.Errorf("Load() error = %q, want unsupported-version error", err)
	}
}

func TestLoadMissingDatabaseLink(t *testing.T) {
	path := writeConfig(t, `
version: 1
kwd:
  data_dir: ./data/kwd
  database: {}
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() error = nil, want missing-database-link error")
	}
	if !strings.Contains(err.Error(), "kwd.database.link is required") {
		t.Errorf("Load() error = %q, want missing-database-link error", err)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr string
	}{
		{
			name:   "valid",
			config: &Config{Version: 1, KWD: KWDConfig{Database: DatabaseConfig{Link: "mysql:test"}}},
		},
		{
			name:    "nil config",
			config:  nil,
			wantErr: "config is nil",
		},
		{
			name:    "unsupported version",
			config:  &Config{Version: 2, KWD: KWDConfig{Database: DatabaseConfig{Link: "mysql:test"}}},
			wantErr: "unsupported config version",
		},
		{
			name:    "empty database link",
			config:  &Config{Version: 1},
			wantErr: "kwd.database.link is required",
		},
		{
			name:    "whitespace database link",
			config:  &Config{Version: 1, KWD: KWDConfig{Database: DatabaseConfig{Link: "   "}}},
			wantErr: "kwd.database.link is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("Validate() error = nil, want %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
