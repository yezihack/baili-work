package ainews

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

const cacheSchemaSQL = `
CREATE TABLE IF NOT EXISTS ainews_cache (
    cache_key   TEXT PRIMARY KEY,
    body        BLOB NOT NULL,
    etag        TEXT NOT NULL DEFAULT '',
    fetched_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ainews_cache_fetched ON ainews_cache(fetched_at DESC);
`

const maxCacheEntries = 240

type cacheEntry struct {
	Body      []byte
	ETag      string
	FetchedAt time.Time
	ExpiresAt time.Time
}

// responseCache 提供内存 L1 + 工作台库 SQLite L2 两级缓存。
// db 为 nil 时自动降级为纯内存缓存，不影响模块可用性。
type responseCache struct {
	db  *sql.DB
	mu  sync.RWMutex
	mem map[string]cacheEntry
}

func newResponseCache(db *sql.DB) (*responseCache, error) {
	if db != nil {
		if _, err := db.Exec(cacheSchemaSQL); err != nil {
			return nil, fmt.Errorf("初始化 AI 新闻缓存表失败: %w", err)
		}
	}
	return &responseCache{
		db:  db,
		mem: make(map[string]cacheEntry),
	}, nil
}

func (c *responseCache) get(key string) (cacheEntry, bool) {
	c.mu.RLock()
	if e, ok := c.mem[key]; ok {
		c.mu.RUnlock()
		return cloneEntry(e), true
	}
	c.mu.RUnlock()

	if c.db == nil {
		return cacheEntry{}, false
	}

	var (
		body      []byte
		etag      string
		fetchedAt int64
		expiresAt int64
	)
	err := c.db.QueryRow(
		`SELECT body, etag, fetched_at, expires_at FROM ainews_cache WHERE cache_key = ?`,
		key,
	).Scan(&body, &etag, &fetchedAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) || err != nil || len(body) == 0 {
		return cacheEntry{}, false
	}

	e := cacheEntry{
		Body:      body,
		ETag:      etag,
		FetchedAt: time.Unix(fetchedAt, 0).UTC(),
		ExpiresAt: time.Unix(expiresAt, 0).UTC(),
	}

	c.mu.Lock()
	c.mem[key] = cloneEntry(e)
	c.mu.Unlock()
	return e, true
}

func (c *responseCache) put(key string, e cacheEntry) {
	c.mu.Lock()
	c.mem[key] = cloneEntry(e)
	if len(c.mem) > maxCacheEntries {
		c.pruneMemLocked()
	}
	c.mu.Unlock()

	if c.db == nil {
		return
	}
	_, _ = c.db.Exec(
		`INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at)
		 VALUES(?, ?, ?, ?, ?)
		 ON CONFLICT(cache_key) DO UPDATE SET
		     body = excluded.body,
		     etag = excluded.etag,
		     fetched_at = excluded.fetched_at,
		     expires_at = excluded.expires_at`,
		key, e.Body, e.ETag, e.FetchedAt.UTC().Unix(), e.ExpiresAt.UTC().Unix(),
	)
	c.pruneDB()
}

func (c *responseCache) touch(key string, fetchedAt, expiresAt time.Time, etag string) (cacheEntry, bool) {
	existing, ok := c.get(key)
	if !ok {
		return cacheEntry{}, false
	}
	existing.FetchedAt = fetchedAt.UTC()
	existing.ExpiresAt = expiresAt.UTC()
	if etag != "" {
		existing.ETag = etag
	}
	c.put(key, existing)
	return existing, true
}

func (c *responseCache) pruneMemLocked() {
	// 简单驱逐最旧的一批条目，避免内存无限增长。
	for len(c.mem) > maxCacheEntries {
		var oldestKey string
		var oldestAt time.Time
		first := true
		for k, v := range c.mem {
			if first || v.FetchedAt.Before(oldestAt) {
				oldestKey = k
				oldestAt = v.FetchedAt
				first = false
			}
		}
		if oldestKey == "" {
			break
		}
		delete(c.mem, oldestKey)
	}
}

func (c *responseCache) pruneDB() {
	if c.db == nil {
		return
	}
	_, _ = c.db.Exec(
		`DELETE FROM ainews_cache
		 WHERE cache_key NOT IN (
		     SELECT cache_key FROM ainews_cache ORDER BY fetched_at DESC LIMIT ?
		 )`,
		maxCacheEntries,
	)
}

func cloneEntry(e cacheEntry) cacheEntry {
	cp := make([]byte, len(e.Body))
	copy(cp, e.Body)
	e.Body = cp
	return e
}
