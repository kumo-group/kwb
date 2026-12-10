// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package kdb

import "context"

// FetchStore defines database operations for fetch records.
type FetchStore interface {
	CreateFetch(ctx context.Context, fetch *Fetch) error
	ListFetches(ctx context.Context, query FetchQuery) ([]Fetch, int64, error)
}
