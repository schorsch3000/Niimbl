package plugins

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/schorsch3000/Niimbl/pkg/plugin"
)

// Cache stores manifests keyed by plugin path, invalidated when the
// executable's size or mtime changes. Shell completion calls niimbl on
// every TAB, so running each plugin's "describe" every time would be slow.
type Cache struct {
	path    string
	mu      sync.Mutex
	entries map[string]cacheEntry
	dirty   bool
}

type cacheEntry struct {
	Size     int64            `json:"size"`
	ModTime  int64            `json:"mtime"`
	Manifest *plugin.Manifest `json:"manifest"`
}

// CacheFile is $XDG_CACHE_HOME/niimbl/manifests.json.
func CacheFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "niimbl", "manifests.json")
}

// OpenCache loads the cache. An empty path disables persistence.
func OpenCache(path string) *Cache {
	c := &Cache{path: path, entries: map[string]cacheEntry{}}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &c.entries)
		}
	}
	return c
}

// Manifest returns the plugin's manifest, from cache when still valid.
func (c *Cache) Manifest(ctx context.Context, p Plugin) (*plugin.Manifest, error) {
	c.mu.Lock()
	e, ok := c.entries[p.Path]
	c.mu.Unlock()
	if ok && p.info != nil && e.Size == p.info.Size() && e.ModTime == p.info.ModTime().UnixNano() && e.Manifest != nil {
		m := *e.Manifest
		m.Name = p.Name
		return &m, nil
	}
	m, err := p.Describe(ctx)
	if err != nil {
		return nil, err
	}
	if p.info != nil {
		c.mu.Lock()
		c.entries[p.Path] = cacheEntry{Size: p.info.Size(), ModTime: p.info.ModTime().UnixNano(), Manifest: m}
		c.dirty = true
		c.mu.Unlock()
	}
	return m, nil
}

// Save writes the cache if it changed. Entries for missing plugins are
// dropped.
func (c *Cache) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.dirty || c.path == "" {
		return nil
	}
	for p := range c.entries {
		if _, err := os.Stat(p); err != nil {
			delete(c.entries, p)
		}
	}
	b, err := json.Marshal(c.entries)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}
