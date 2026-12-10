
#!/usr/bin/env bash
set -euo pipefail

if [[ -d "kwd/kdb" ]]; then
    KDB="kwd/kdb"
elif [[ -d "server/kwd/kdb" ]]; then
    KDB="server/kwd/kdb"
else
    echo "error: cannot find kwd/kdb; run from repository root or server/" >&2
    exit 1
fi

cat > "$KDB/mysql_host.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateHost(ctx context.Context, host *Host) error {
	if host == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(host).Error
}

func (m *mySQL) UpdateHost(ctx context.Context, host *Host) error {
	if host == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&Host{}).
		Where("id = ?", host.ID).
		Updates(map[string]any{
			"host":            host.Host,
			"status":          host.Status,
			"fetch_time":      host.FetchTime,
			"next_fetch_time": host.NextFetchTime,
			"retries":         host.Retries,
			"score":           host.Score,
			"metadata":        host.Metadata,
			"created_at":      host.CreatedAt,
			"updated_at":      host.UpdatedAt,
		}).Error
}

func (m *mySQL) GetHost(ctx context.Context, id int64) (*Host, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var host Host
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&host).Error; err != nil {
		return nil, err
	}

	return &host, nil
}

func (m *mySQL) ListHosts(
	ctx context.Context,
	query HostQuery,
) ([]Host, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Host{})

	if query.Host != "" {
		tx = tx.Where("host = ?", query.Host)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var hosts []Host
	if err := tx.Find(&hosts).Error; err != nil {
		return nil, 0, err
	}

	return hosts, total, nil
}

func (m *mySQL) DeleteHost(ctx context.Context, id int64) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Host{}).Error
}
EOF

cat > "$KDB/mysql_url.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateURL(ctx context.Context, url *URL) error {
	if url == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(url).Error
}

func (m *mySQL) UpdateURL(ctx context.Context, url *URL) error {
	if url == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&URL{}).
		Where("id = ?", url.ID).
		Updates(map[string]any{
			"host_id":         url.HostID,
			"url":             url.URL,
			"status":          url.Status,
			"depth":           url.Depth,
			"score":           url.Score,
			"fetch_time":      url.FetchTime,
			"next_fetch_time": url.NextFetchTime,
			"fetch_interval":  url.FetchInterval,
			"retries":         url.Retries,
			"signature":       url.Signature,
			"modified_time":   url.ModifiedTime,
			"metadata":        url.Metadata,
			"created_at":      url.CreatedAt,
			"updated_at":      url.UpdatedAt,
		}).Error
}

func (m *mySQL) GetURL(ctx context.Context, id string) (*URL, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var url URL
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&url).Error; err != nil {
		return nil, err
	}

	return &url, nil
}

func (m *mySQL) ListURLs(
	ctx context.Context,
	query URLQuery,
) ([]URL, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&URL{})

	if query.HostID != nil {
		tx = tx.Where("host_id = ?", *query.HostID)
	}
	if query.URL != "" {
		tx = tx.Where("url = ?", query.URL)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.Depth != nil {
		tx = tx.Where("depth = ?", *query.Depth)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var urls []URL
	if err := tx.Find(&urls).Error; err != nil {
		return nil, 0, err
	}

	return urls, total, nil
}

func (m *mySQL) DeleteURL(ctx context.Context, id string) error {
	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&URL{}).Error
}
EOF

cat > "$KDB/mysql_discovery.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateDiscovery(
	ctx context.Context,
	discovery *Discovery,
) error {
	if discovery == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(discovery).Error
}

func (m *mySQL) ListDiscoveries(
	ctx context.Context,
	query DiscoveryQuery,
) ([]Discovery, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Discovery{})

	if query.TargetURLID != "" {
		tx = tx.Where("target_url_id = ?", query.TargetURLID)
	}
	if query.SourceURLID != "" {
		tx = tx.Where("source_url_id = ?", query.SourceURLID)
	}
	if query.SeedID != "" {
		tx = tx.Where("seed_id = ?", query.SeedID)
	}
	if query.SourceType != "" {
		tx = tx.Where("source_type = ?", query.SourceType)
	}
	if query.SourceKey != "" {
		tx = tx.Where("source_key = ?", query.SourceKey)
	}
	if query.Depth != nil {
		tx = tx.Where("depth = ?", *query.Depth)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var discoveries []Discovery
	if err := tx.Find(&discoveries).Error; err != nil {
		return nil, 0, err
	}

	return discoveries, total, nil
}
EOF

cat > "$KDB/mysql_link.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateLink(ctx context.Context, link *Link) error {
	if link == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(link).Error
}

func (m *mySQL) ListLinks(
	ctx context.Context,
	query LinkQuery,
) ([]Link, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Link{})

	if query.SourceURLID != "" {
		tx = tx.Where("source_url_id = ?", query.SourceURLID)
	}
	if query.TargetURLID != "" {
		tx = tx.Where("target_url_id = ?", query.TargetURLID)
	}
	if query.LinkType != "" {
		tx = tx.Where("link_type = ?", query.LinkType)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var links []Link
	if err := tx.Find(&links).Error; err != nil {
		return nil, 0, err
	}

	return links, total, nil
}
EOF

cat > "$KDB/mysql_crawl_run.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateCrawlRun(
	ctx context.Context,
	run *CrawlRun,
) error {
	if run == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(run).Error
}

func (m *mySQL) UpdateCrawlRun(
	ctx context.Context,
	run *CrawlRun,
) error {
	if run == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).
		Model(&CrawlRun{}).
		Where("id = ?", run.ID).
		Updates(map[string]any{
			"status":        run.Status,
			"started_at":    run.StartedAt,
			"completed_at":  run.CompletedAt,
			"total":         run.Total,
			"processed":     run.Processed,
			"success":       run.Success,
			"failed":        run.Failed,
			"metadata":      run.Metadata,
			"created_at":    run.CreatedAt,
		}).Error
}

func (m *mySQL) GetCrawlRun(
	ctx context.Context,
	id string,
) (*CrawlRun, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, err
	}
	defer release()

	var run CrawlRun
	if err := db.WithContext(ctx).Where("id = ?", id).Take(&run).Error; err != nil {
		return nil, err
	}

	return &run, nil
}

func (m *mySQL) ListCrawlRuns(
	ctx context.Context,
	query CrawlRunQuery,
) ([]CrawlRun, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&CrawlRun{})

	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var runs []CrawlRun
	if err := tx.Find(&runs).Error; err != nil {
		return nil, 0, err
	}

	return runs, total, nil
}
EOF

cat > "$KDB/mysql_fetch.go" <<'EOF'
package kdb

import (
	"context"

	"gorm.io/gorm"
)

func (m *mySQL) CreateFetch(ctx context.Context, fetch *Fetch) error {
	if fetch == nil {
		return gorm.ErrInvalidData
	}

	db, release, err := m.acquire()
	if err != nil {
		return err
	}
	defer release()

	return db.WithContext(ctx).Create(fetch).Error
}

func (m *mySQL) ListFetches(
	ctx context.Context,
	query FetchQuery,
) ([]Fetch, int64, error) {
	db, release, err := m.acquire()
	if err != nil {
		return nil, 0, err
	}
	defer release()

	tx := db.WithContext(ctx).Model(&Fetch{})

	if query.RunID != "" {
		tx = tx.Where("run_id = ?", query.RunID)
	}
	if query.URLID != "" {
		tx = tx.Where("url_id = ?", query.URLID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.HTTPStatus != nil {
		tx = tx.Where("http_status = ?", *query.HTTPStatus)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if query.Limit > 0 {
		tx = tx.Limit(query.Limit)
	}
	if query.Offset > 0 {
		tx = tx.Offset(query.Offset)
	}

	var fetches []Fetch
	if err := tx.Find(&fetches).Error; err != nil {
		return nil, 0, err
	}

	return fetches, total, nil
}
EOF

gofmt -w \
	"$KDB/mysql_host.go" \
	"$KDB/mysql_url.go" \
	"$KDB/mysql_discovery.go" \
	"$KDB/mysql_link.go" \
	"$KDB/mysql_crawl_run.go" \
	"$KDB/mysql_fetch.go"

echo "MySQL store implementations added."
echo "Run: go test ./kwd/kdb/..."
