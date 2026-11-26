package cli

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// normalizer retains parsing state across arbitrary transport fragments. Only the
// current line can be edited by backspace; completed lines are never rescanned.
type normalizer struct {
	data       []byte
	lineStart  int
	lineLimit  int
	tailStart  int
	tailEnd    int
	priorStart int
	priorEnd   int
	state      byte
	csiParam   byte // 0: empty, 1: exactly "1", 2: any other parameters
	cr         bool
}

const (
	textState byte = iota
	escapeState
	csiState
	oscState
	oscEscapeState
	charsetState
)

const maxControlLine = 64 << 10

func (n *normalizer) append(p []byte) bool {
	for _, b := range p {
		switch n.state {
		case escapeState:
			n.state = textState
			switch b {
			case '[':
				n.state = csiState
				n.csiParam = 0
			case ']':
				n.state = oscState
			case '(', ')', '*', '+':
				n.state = charsetState
			case 0x1b:
				n.state = escapeState
			}
			continue
		case csiState:
			if b >= 0x40 && b <= 0x7e {
				// Huawei inserts a formatting space followed by CSI 1 D. Remove
				// only that space; this collector is not a terminal cursor emulator.
				if b == 'D' && n.csiParam == 1 && len(n.data) > n.lineStart && n.data[len(n.data)-1] == ' ' {
					n.data = n.data[:len(n.data)-1]
				}
				n.state = textState
			} else if b == 0x1b {
				n.state = escapeState
			} else if b == '1' && n.csiParam == 0 {
				n.csiParam = 1
			} else {
				n.csiParam = 2
			}
			continue
		case oscState:
			if b == 7 {
				n.state = textState
			} else if b == 0x1b {
				n.state = oscEscapeState
			}
			continue
		case oscEscapeState:
			if b == '\\' || b == 7 {
				n.state = textState
			} else if b != 0x1b {
				n.state = oscState
			}
			continue
		case charsetState:
			n.state = textState
			continue
		}
		if b == 0x1b {
			n.state = escapeState
			continue
		}
		if b == '\n' && n.cr {
			n.cr = false
			continue
		}
		n.cr = b == '\r'
		switch b {
		case '\r', '\n':
			n.data = append(n.data, '\n')
			n.lineStart = len(n.data)
			n.priorStart, n.priorEnd = n.tailStart, n.tailEnd
		case '\b':
			if len(n.data) > n.lineStart {
				_, size := utf8.DecodeLastRune(n.data[n.lineStart:])
				n.data = n.data[:len(n.data)-size]
				if len(n.data) < n.tailEnd {
					line := bytes.TrimRight(n.data[n.lineStart:], " \t")
					if len(line) == 0 {
						n.tailStart, n.tailEnd = n.priorStart, n.priorEnd
					} else {
						n.tailStart, n.tailEnd = n.lineStart, n.lineStart+len(line)
					}
				}
			}
		default:
			if b == '\t' || b >= 32 && b != 127 {
				n.data = append(n.data, b)
				if b != ' ' && b != '\t' {
					n.tailStart, n.tailEnd = n.lineStart, len(n.data)
				}
			}
		}
		if n.lineLimit > 0 && len(n.data)-n.lineStart > n.lineLimit {
			return false
		}
	}
	return true
}

// tail returns the last nonblank line and its absolute byte offset. CLI control
// tokens must end the response, never match an earlier line in a data dump.
func (n *normalizer) tail() ([]byte, int) {
	return n.data[n.tailStart:n.tailEnd], n.tailStart
}

func Normalize(v string) string {
	// Collected configuration is already normalized in Execute. Keep ordinary
	// UTF-8 text unchanged instead of rebuilding it byte by byte for every DTO.
	needsNormalization := false
	for i := 0; i < len(v); i++ {
		b := v[i]
		if b < 32 && b != '\n' && b != '\t' || b == 127 {
			needsNormalization = true
			break
		}
	}
	if !needsNormalization {
		return strings.ToValidUTF8(v, "\ufffd")
	}
	n := normalizer{}
	n.append([]byte(v))
	return strings.ToValidUTF8(string(n.data), "\ufffd")
}
