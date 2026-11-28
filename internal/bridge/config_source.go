package bridge

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
)

const configPageBytes = 64 << 10

type ConfigSourcePage struct {
	Text       string `json:"text"`
	Page       int    `json:"page"`
	Pages      int    `json:"pages"`
	TotalBytes int    `json:"totalBytes"`
}

// Only one immutable, redacted source is retained. Switching sources releases
// it; maintenance and import clear it. Raw encrypted evidence stays in storage.
type configSourceCache struct {
	sync.Mutex
	id, source, text string
	offsets          []int
}

func (c *configSourceCache) clear() {
	c.Lock()
	defer c.Unlock()
	c.id, c.source, c.text, c.offsets = "", "", "", nil
}

func (a *App) SnapshotSource(id, source string, page int) (ConfigSourcePage, error) {
	if page < 1 {
		return ConfigSourcePage{}, fmt.Errorf("配置页码无效")
	}
	c := &a.configSource
	c.Lock()
	defer c.Unlock()
	if c.offsets == nil || c.id != id || c.source != source {
		// Release the old source before allocating a replacement.
		c.id, c.source, c.text, c.offsets = "", "", "", nil
		text, err := a.service.SnapshotSource(id, source)
		if err != nil {
			return ConfigSourcePage{}, err
		}
		if len(text) > domain.MaxConfigBytes {
			return ConfigSourcePage{}, fmt.Errorf("配置原文超过 4 MiB 上限")
		}
		// Redact complete lines before pagination, including markers spanning pages.
		text = cli.Redact(text)
		if len(text) > 2*domain.MaxConfigBytes {
			return ConfigSourcePage{}, fmt.Errorf("脱敏配置超过显示上限")
		}
		c.id, c.source, c.text = id, source, text
		c.offsets = configOffsets(text)
	}
	if page >= len(c.offsets) {
		return ConfigSourcePage{}, fmt.Errorf("配置页码超出范围")
	}
	return ConfigSourcePage{Text: c.text[c.offsets[page-1]:c.offsets[page]], Page: page, Pages: len(c.offsets) - 1, TotalBytes: len(c.text)}, nil
}

func configOffsets(text string) []int {
	offsets := []int{0}
	for start := 0; start < len(text); {
		end := min(start+configPageBytes, len(text))
		if end < len(text) {
			if newline := strings.LastIndexByte(text[start:end], '\n'); newline >= 0 {
				end = start + newline + 1
			} else {
				for end > start && !utf8.RuneStart(text[end]) {
					end--
				}
			}
		}
		offsets = append(offsets, end)
		start = end
	}
	if len(offsets) == 1 {
		offsets = append(offsets, 0)
	}
	return offsets
}
