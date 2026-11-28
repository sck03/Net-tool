package bridge

import (
	"fmt"
	"sync"
)

// Only one immutable, redacted source is retained. Switching sources releases
// it; maintenance and import clear it. Raw encrypted evidence stays in storage.
type configSourceCache struct {
	sync.Mutex
	id, source string
	textPages
}

func (c *configSourceCache) clear() {
	c.Lock()
	defer c.Unlock()
	c.id, c.source, c.textPages = "", "", textPages{}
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
		c.id, c.source, c.textPages = "", "", textPages{}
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
	return c.page(page)
}
