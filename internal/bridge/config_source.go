package bridge

import (
	"fmt"
	"sync"
	"time"
)

// Only one immutable, redacted source is retained. Switching sources releases
// it; one minute without access, maintenance and import clear it.
// Raw encrypted evidence stays in storage.
type configSourceCache struct {
	sync.Mutex
	id, source string
	textPages
	generation uint64
	expiry     *time.Timer
}

func (c *configSourceCache) clear() {
	c.Lock()
	defer c.Unlock()
	c.reset()
}

func (c *configSourceCache) reset() {
	c.generation++
	if c.expiry != nil {
		c.expiry.Stop()
		c.expiry = nil
	}
	c.id, c.source, c.textPages = "", "", textPages{}
}
func (c *configSourceCache) keepAlive(ttl time.Duration) {
	c.generation++
	generation := c.generation
	if c.expiry != nil {
		c.expiry.Stop()
	}
	c.expiry = time.AfterFunc(ttl, func() {
		c.Lock()
		defer c.Unlock()
		if generation == c.generation {
			c.reset()
		}
	})
}

func (a *App) SnapshotSource(id, source string, page int) (TextPage, error) {
	if page < 1 {
		return TextPage{}, fmt.Errorf("配置页码无效")
	}
	c := &a.configSource
	c.Lock()
	defer c.Unlock()
	if c.offsets == nil || c.id != id || c.source != source {
		// Release the old source before allocating a replacement.
		c.reset()
		text, err := a.service.SnapshotSource(id, source)
		if err != nil {
			return TextPage{}, err
		}
		pages, err := newTextPages(text)
		if err != nil {
			return TextPage{}, err
		}
		c.id, c.source, c.textPages = id, source, pages
	}
	c.keepAlive(time.Minute)
	return c.page(page)
}
