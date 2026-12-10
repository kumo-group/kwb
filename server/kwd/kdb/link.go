// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// See the License for the specific language governing permissions and
// limitations under the License.

package kdb

import "context"

// LinkStore defines database operations for links between URLs.
type LinkStore interface {
	CreateLink(ctx context.Context, link *Link) error
	ListLinks(ctx context.Context, query LinkQuery) ([]Link, int64, error)
}
