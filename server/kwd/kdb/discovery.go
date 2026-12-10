// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is provided "AS IS", WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package kdb

import "context"

// DiscoveryStore defines database operations for URL discovery records.
type DiscoveryStore interface {
	CreateDiscovery(ctx context.Context, discovery *Discovery) error
	ListDiscoveries(ctx context.Context, query DiscoveryQuery) ([]Discovery, int64, error)
}
