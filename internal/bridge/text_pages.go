package bridge

import (
	"fmt"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/session/cli"
	"strings"
	"unicode/utf8"
)

const textPageBytes = 64 << 10

type TextPage struct {
	Text       string `json:"text"`
	Page       int    `json:"page"`
	Pages      int    `json:"pages"`
	TotalBytes int    `json:"totalBytes"`
}

type textPages struct {
	text    string
	offsets []int
}

func newTextPages(text string) (textPages, error) {
	if len(text) > domain.MaxConfigBytes {
		return textPages{}, fmt.Errorf("原文超过 4 MiB 上限")
	}
	// Redact whole lines before splitting, so secrets cannot cross page boundaries.
	text = cli.Redact(strings.ToValidUTF8(text, "�"))
	if len(text) > 2*domain.MaxConfigBytes {
		return textPages{}, fmt.Errorf("脱敏原文超过显示上限")
	}
	return textPages{text: text, offsets: textOffsets(text)}, nil
}
func (p textPages) page(page int) (TextPage, error) {
	if page < 1 || page >= len(p.offsets) {
		return TextPage{}, fmt.Errorf("原文页码超出范围")
	}
	return TextPage{Text: p.text[p.offsets[page-1]:p.offsets[page]], Page: page, Pages: len(p.offsets) - 1, TotalBytes: len(p.text)}, nil
}

func textOffsets(text string) []int {
	offsets := []int{0}
	for start := 0; start < len(text); {
		end := min(start+textPageBytes, len(text))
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
