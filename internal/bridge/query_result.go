package bridge

import (
	"context"
	"fmt"
	"networkworkbench/internal/domain"
	"sync"
	"time"
)

// One result, independent of the configuration cache. Newer requests supersede
// older completions. Explicit release and a five-minute lifetime bound retained memory.
type queryResultCache struct {
	sync.Mutex
	generation uint64
	id         string
	textPages
	expiry *time.Timer
}
type QueryResultPage struct {
	ID      string   `json:"id"`
	Content TextPage `json:"content"`
}

func (c *queryResultCache) reset() {
	if c.expiry != nil {
		c.expiry.Stop()
		c.expiry = nil
	}
	c.id, c.textPages = "", textPages{}
}
func (c *queryResultCache) clear() {
	c.Lock()
	defer c.Unlock()
	c.generation++
	c.reset()
}
func (a *App) RunQuery(id, q string) (QueryResultPage, error) {
	c := &a.queryResult
	c.Lock()
	c.generation++
	generation := c.generation
	c.reset()
	c.Unlock()
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	out, err := a.service.RunQuery(ctx, id, q)
	if err != nil {
		return QueryResultPage{}, err
	}
	pages, err := newTextPages(out)
	if err != nil {
		return QueryResultPage{}, err
	}
	c.Lock()
	defer c.Unlock()
	if generation != c.generation {
		return QueryResultPage{}, fmt.Errorf("查询已被较新的请求替代，请重新查询")
	}
	c.id, c.textPages = domain.ID(), pages
	resultID := c.id
	c.expiry = time.AfterFunc(5*time.Minute, func() { a.ReleaseQuery(resultID) })
	page, _ := pages.page(1)
	return QueryResultPage{ID: resultID, Content: page}, nil
}
func (a *App) QueryPage(id string, page int) (TextPage, error) {
	c := &a.queryResult
	c.Lock()
	defer c.Unlock()
	if id == "" || id != c.id {
		return TextPage{}, fmt.Errorf("查询结果已释放或过期，请重新查询")
	}
	return c.page(page)
}
func (a *App) ReleaseQuery(id string) {
	c := &a.queryResult
	c.Lock()
	defer c.Unlock()
	if id == c.id {
		c.reset()
	}
}
