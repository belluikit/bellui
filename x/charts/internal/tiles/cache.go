// Package tiles provides an async tile cache for map tile downloading and caching.
package tiles

import (
	"bytes"
	"container/list"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	// Register JPEG decoder for tile sources that serve JPEG
	_ "image/jpeg"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// DefaultTileURL is the OpenStreetMap tile server URL template.
const DefaultTileURL = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"

// The limits a downloaded tile is held to. A tile is 256 or 512 pixels
// square; these leave room for larger ones while refusing a response that
// would make the decoder allocate far more than a tile (#1824).
const (
	maxTileBytes  = 8 << 20     // the response body read at most
	maxTilePixels = 2048 * 2048 // the image size decoded at most
)

// tileClient fetches tiles. Its timeout ends a hung request, which would
// otherwise leave the tile marked in flight, never to be asked for again.
var tileClient = &http.Client{Timeout: 30 * time.Second}

// Cache manages map tile downloading and in-memory caching. It holds at most
// maxTiles tiles, dropping the least recently used.
type Cache struct {
	baseURL  string
	inflight sync.Map // coord.TileCoord → bool
	onLoaded func()   // callback when a tile finishes downloading
	client   *http.Client

	mu       sync.Mutex
	maxTiles int
	tiles    map[coord.TileCoord]*list.Element // of *cachedTile, in lru
	lru      list.List                         // most recently used first

	// listeners are the per-consumer repaint callbacks. A cache is shared by
	// URL across every map using that tile server, while the repaint seam is
	// per chart, so arrival has to fan out rather than notify a single owner.
	listeners map[any]func()
}

// NewCache creates a tile cache with the given base URL and a callback
// that fires when a tile finishes downloading (typically chart.Refresh).
func NewCache(baseURL string, onLoaded func()) *Cache {
	if baseURL == "" {
		baseURL = DefaultTileURL
	}
	return &Cache{
		baseURL:  baseURL,
		onLoaded: onLoaded,
		client:   tileClient,
		maxTiles: 256,
		tiles:    map[coord.TileCoord]*list.Element{},
	}
}

type cachedTile struct {
	tc  coord.TileCoord
	img *image.NRGBA
}

// lookup returns the cached tile tc, marking it the most recently used.
func (c *Cache) lookup(tc coord.TileCoord) (*image.NRGBA, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.tiles[tc]
	if !ok {
		return nil, false
	}
	c.lru.MoveToFront(e)
	return e.Value.(*cachedTile).img, true
}

// store caches img as tile tc, dropping the least recently used tiles beyond
// maxTiles. A map drawing a tile it got from Get keeps it until it next asks.
func (c *Cache) store(tc coord.TileCoord, img *image.NRGBA) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.tiles[tc]; ok {
		e.Value.(*cachedTile).img = img
		c.lru.MoveToFront(e)
		return
	}
	c.tiles[tc] = c.lru.PushFront(&cachedTile{tc: tc, img: img})
	for c.lru.Len() > c.maxTiles {
		oldest := c.lru.Back()
		delete(c.tiles, oldest.Value.(*cachedTile).tc)
		c.lru.Remove(oldest)
	}
}

// Len is the number of tiles cached.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lru.Len()
}

// SetListener registers fn to be called after each tile finishes downloading,
// replacing any previous registration for key; a nil fn removes it. Callbacks
// run on the downloading goroutine, so they must be safe off the render
// goroutine — pass something that marshals back, like RenderContext.Invalidate.
func (c *Cache) SetListener(key any, fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if fn == nil {
		delete(c.listeners, key)
		return
	}
	if c.listeners == nil {
		c.listeners = map[any]func(){}
	}
	c.listeners[key] = fn
}

// HasListener reports whether key currently has a registration. Consumers use
// it to check that a one-shot registration has been consumed.
func (c *Cache) HasListener(key any) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.listeners[key]
	return ok
}

// notifyLoaded tells every registered consumer that the tile set has changed.
func (c *Cache) notifyLoaded() {
	c.mu.Lock()
	fns := make([]func(), 0, len(c.listeners)+1)
	if c.onLoaded != nil {
		fns = append(fns, c.onLoaded)
	}
	for _, fn := range c.listeners {
		fns = append(fns, fn)
	}
	c.mu.Unlock()

	for _, fn := range fns {
		fn()
	}
}

// Get returns a cached tile image, or nil if not yet downloaded.
// If the tile isn't cached, an async download is started.
func (c *Cache) Get(tc coord.TileCoord) *image.NRGBA {
	if img, ok := c.lookup(tc); ok {
		return img
	}

	// Check if already downloading
	if _, ok := c.inflight.LoadOrStore(tc, true); ok {
		return nil // download in progress
	}

	// Start async download
	go c.download(tc)
	return nil
}

// Seed inserts a tile directly, bypassing the network. Intended for tests and
// benchmarks that need a populated cache.
func (c *Cache) Seed(tc coord.TileCoord, img *image.NRGBA) {
	c.store(tc, img)
}

// Prefetch starts downloading tiles that aren't cached yet.
func (c *Cache) Prefetch(tiles []coord.TileCoord) {
	for _, tc := range tiles {
		if _, ok := c.lookup(tc); !ok {
			if _, ok := c.inflight.LoadOrStore(tc, true); !ok {
				go c.download(tc)
			}
		}
	}
}

func (c *Cache) download(tc coord.TileCoord) {
	defer c.inflight.Delete(tc)

	url := c.tileURL(tc)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("x/charts: tile request creation failed for %s: %v", url, err)
		return
	}
	req.Header.Set("User-Agent", "fycharts/1.0 (github.com/belluikit/bellui/x/charts)")
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("x/charts: tile download failed for %s: %v", url, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Printf("x/charts: tile download returned status %d for %s", resp.StatusCode, url)
		return
	}

	nrgba, err := decodeTile(resp.Body)
	if err != nil {
		log.Printf("x/charts: tile image decode failed for %s: %v", url, err)
		return
	}

	c.store(tc, nrgba)
	c.notifyLoaded()
}

// decodeTile decodes a tile image of at most maxTileBytes and maxTilePixels,
// reading its size before decoding it, so a response declaring a huge image
// is refused without allocating it.
func decodeTile(r io.Reader) (*image.NRGBA, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxTileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxTileBytes {
		return nil, fmt.Errorf("tile is over %d bytes", maxTileBytes)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxTilePixels/cfg.Height {
		return nil, fmt.Errorf("tile is %d×%d pixels, over %d", cfg.Width, cfg.Height, maxTilePixels)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	nrgba := image.NewNRGBA(img.Bounds())
	draw.Draw(nrgba, nrgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return nrgba, nil
}

func (c *Cache) tileURL(tc coord.TileCoord) string {
	url := c.baseURL
	url = strings.Replace(url, "{z}", fmt.Sprintf("%d", tc.Z), 1)
	url = strings.Replace(url, "{x}", fmt.Sprintf("%d", tc.X), 1)
	url = strings.Replace(url, "{y}", fmt.Sprintf("%d", tc.Y), 1)
	return url
}

// Suppress unused import warning for png
var _ = png.Decode
