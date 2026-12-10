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
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the top-level KWD configuration.
type Config struct {
	Version int        `yaml:"version"`
	KWD     KWDConfig  `yaml:"kwd"`
	Seed    SeedConfig `yaml:"seed"`
}

// KWDConfig contains settings shared by the KWD framework.
type KWDConfig struct {
	DataDir  string         `yaml:"data_dir"`
	Database DatabaseConfig `yaml:"database"`
}

// DatabaseConfig
// link: "postgres://postgres:123456@127.0.0.1:5432/kwd?sslmode=disable"
// link: "postgresql://user:password@localhost:5432/kwd"
// link: "mysql:root:123456@tcp(127.0.0.1:3306)/kwd?loc=Local&parseTime=true" describes the database connection used by KWD modules.
// link: "sqlite:/var/lib/kwd/kwd.db"
// link: "sqlite::memory:"
type DatabaseConfig struct {
	Link string `yaml:"link"`
}

// SeedConfig contains settings for the Seed module.
type SeedConfig struct {
	Import SeedImportConfig `yaml:"import"`
}

// SeedImportConfig contains settings for Seed import batches.
type SeedImportConfig struct {
	DataDir string `yaml:"data_dir"`
}

// Load reads and validates a KWD configuration file in YAML format.
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open KWD config %q: %w", path, err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode KWD config %q: %w", path, err)
	}

	// A configuration file must contain exactly one YAML document.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf(
				"decode KWD config %q: multiple YAML documents are not supported",
				path,
			)
		}
		return nil, fmt.Errorf("decode KWD config %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate KWD config %q: %w", path, err)
	}

	return &cfg, nil
}

// Validate checks the required KWD configuration fields.
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	if c.Version != 1 {
		return fmt.Errorf("unsupported config version %d", c.Version)
	}
	if strings.TrimSpace(c.KWD.Database.Link) == "" {
		return errors.New("kwd.database.link is required")
	}
	return nil
}
