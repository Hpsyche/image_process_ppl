package pplvips

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

// CacheConfig holds configuration for the watermark cache
type CacheConfig struct {
	MaxEntries      int           // Maximum number of cache entries
	CleanupInterval time.Duration // Interval for cache cleanup
	DownloadTimeout time.Duration // Timeout for image downloads
}

// DefaultConfig returns the default cache configuration
func DefaultConfig() CacheConfig {
	return CacheConfig{
		MaxEntries:      500,
		CleanupInterval: 5 * time.Minute,
		DownloadTimeout: 15 * time.Second,
	}
}

var (
	gloWMCache *WatermarkCache
)

// WatermarkCache manages a thread-safe cache for watermark images
type WatermarkCache struct {
	sync.RWMutex
	cache    map[string]*WatermarkInfo
	config   CacheConfig
	stopChan chan struct{}
}

// WatermarkInfo stores watermark image data and dimensions
type WatermarkInfo struct {
	Data      []byte    // Watermark image data
	Width     int       // Watermark width
	Height    int       // Watermark height
	CreatedAt time.Time // When the entry was created
}

func init() {
	gloWMCache = NewWatermarkCache(DefaultConfig())
}

// NewWatermarkCache creates a new watermark cache with the given configuration
func NewWatermarkCache(config CacheConfig) *WatermarkCache {
	cache := &WatermarkCache{
		cache:    make(map[string]*WatermarkInfo),
		config:   config,
		stopChan: make(chan struct{}),
	}
	go cache.startCleanup()
	return cache
}

// startCleanup periodically cleans up old cache entries
func (c *WatermarkCache) startCleanup() {
	ticker := time.NewTicker(c.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanup()
		case <-c.stopChan:
			return
		}
	}
}

// cleanup removes old entries when cache is full
func (c *WatermarkCache) cleanup() {
	c.Lock()
	defer c.Unlock()

	if len(c.cache) <= c.config.MaxEntries {
		return
	}

	// Remove oldest entries
	entriesToRemove := len(c.cache) - c.config.MaxEntries
	for k, v := range c.cache {
		if entriesToRemove <= 0 {
			break
		}
		if time.Since(v.CreatedAt) > 24*time.Hour {
			delete(c.cache, k)
			entriesToRemove--
		}
	}
}

// GetWatermarkInfo retrieves watermark information from cache or downloads it if not cached
func GetWatermarkInfo(url string) (*WatermarkInfo, error) {
	return gloWMCache.GetWatermarkInfo(url)
}

// GetWatermarkInfo retrieves watermark information from cache or downloads it if not cached
func (c *WatermarkCache) GetWatermarkInfo(url string) (*WatermarkInfo, error) {
	if url == "" {
		return nil, fmt.Errorf("empty URL provided")
	}

	// Try to get from cache first
	if info, ok := c.get(url); ok {
		return info, nil
	}

	// Download and cache if not found
	info, err := c.getFile(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get watermark: %w", err)
	}

	c.set(url, info)
	return info, nil
}

// get retrieves a watermark from cache with read lock
func (c *WatermarkCache) get(key string) (*WatermarkInfo, bool) {
	c.RLock()
	defer c.RUnlock()
	val, ok := c.cache[key]
	return val, ok
}

// set adds a watermark to cache with write lock
func (c *WatermarkCache) set(key string, info *WatermarkInfo) {
	c.Lock()
	defer c.Unlock()

	if len(c.cache) >= c.config.MaxEntries {
		c.cleanup()
	}

	info.CreatedAt = time.Now()
	c.cache[key] = info
}

// getFile downloads and processes a watermark image from URL
func (c *WatermarkCache) getFile(url string) (*WatermarkInfo, error) {
	var data []byte
	var err error
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		ctx, cancel := context.WithTimeout(context.Background(), c.config.DownloadTimeout)
		defer cancel()

		data, err = downloadImage(ctx, url)
	} else {
		data, err = os.ReadFile(url)
	}
	if err != nil {
		return nil, utils.ErrDownloadImage
	}

	imgMeta, err := vips.NewImage(data).Meta()
	if err != nil {
		return nil, err
	}

	return &WatermarkInfo{
		Data:      data,
		Width:     imgMeta.Width,
		Height:    imgMeta.Height,
		CreatedAt: time.Now(),
	}, nil
}

// downloadImage fetches image data from a URL with context timeout
func downloadImage(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to GET url: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return data, nil
}

// Close stops the cleanup goroutine
func (c *WatermarkCache) Close() {
	close(c.stopChan)
}
