// Package cli manages bounded, cancellable CLI exchanges over a byte stream.
package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"time"

	"networkworkbench/internal/domain"
)

const MaxOutput = 4 << 20

// RGOS interface views include a space before the slot/port number. Keep the
// hostname capture separate and the whole line anchored for identity checking.
var prompt = regexp.MustCompile(`^(?:<([A-Za-z0-9_.-]+)>|\[[~*]?([A-Za-z0-9_.:/-]+)\]|([A-Za-z0-9_.-]+)(?:\([A-Za-z0-9_/:.-]+(?: [0-9][A-Za-z0-9_/:.-]*)?\))?[>#])\z`)
var hostName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
var rejection = regexp.MustCompile(`(?im)^\s*(?:%\s*(?:Unrecognized|Wrong|Error|Incomplete|Too many|Permission|Invalid|Unknown|Ambiguous)|Error:|Permission denied|Unrecognized command|Wrong parameter|Failed to|Failure:|Invalid command)`)

// A pager occupies a whole control line. Marker text inside descriptions or
// command output is data and must neither trigger input nor be stripped.
var pager = regexp.MustCompile(`(?m)^[ \t]*(?:----[ \t]*More[ \t]*----|--More--)[ \t]*$`)
var question = regexp.MustCompile(`(?i)(?:\[(?:y/n|yes/no)\]\s*[:?]?|^\s*(?:(?:please\s+)?(?:input|enter)\s+)?(?:password|user\s*name|login)\s*:|^\s*press[^\r\n]*(?:enter|return)[^\r\n]*|^\s*(?:continue|confirm)\s*\?)\s*\z`)

func configTerminator(command string) string {
	switch command {
	case "display current-configuration", "display saved-configuration":
		return "return"
	case "show running-config", "show startup-config":
		return "end"
	}
	if strings.HasPrefix(command, "more ") {
		return "return"
	}
	return ""
}

// Free-form configuration values and echoed commands are not control prompts,
// even when a transport fragment ends exactly at "password:" or "[Y/N]".
func dataLine(line []byte, command, terminator string) bool {
	text := bytes.TrimSpace(line)
	if bytes.Equal(text, []byte(command)) {
		return true
	}
	if terminator != "" {
		for _, prefix := range []string{"description ", "name ", "sysname ", "header "} {
			if bytes.HasPrefix(text, []byte(prefix)) {
				return true
			}
		}
	}
	return false
}

type chunk struct {
	b   []byte
	err error
}
type Session struct {
	stream  io.ReadWriteCloser
	chunks  chan chunk
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	host    string
	timeout time.Duration
}

func New(stream io.ReadWriteCloser) *Session {
	s := &Session{stream: stream, chunks: make(chan chunk, 32), done: make(chan struct{}), timeout: 30 * time.Second}
	go s.read()
	return s
}
func (s *Session) read() {
	defer close(s.chunks)
	defer s.Close()
	buffer := make([]byte, 4096)
	for {
		n, e := s.stream.Read(buffer)
		if n > 0 {
			select {
			case s.chunks <- chunk{b: bytes.Clone(buffer[:n])}:
			case <-s.done:
				return
			}
		}
		if e != nil {
			select {
			case s.chunks <- chunk{err: e}:
			case <-s.done:
			}
			return
		}
		if n == 0 {
			select {
			case <-s.done:
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
}
func (s *Session) Close() error {
	var err error
	s.once.Do(func() { close(s.done); err = s.stream.Close() })
	return err
}
func (s *Session) Sync(ctx context.Context) error {
	_, err := s.Execute(ctx, domain.Step{Command: "", Purpose: "同步提示符"})
	return err
}
func (s *Session) Closed() bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}
func (s *Session) Execute(parent context.Context, step domain.Step) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	timeout := s.timeout
	if step.RestartPrompt != "" {
		if !hostName.MatchString(step.RestartPrompt) || len(step.Replies) == 0 {
			return "", fmt.Errorf("重启提示符必须带有明确确认规则")
		}
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	select {
	case <-s.done:
		return "", errors.New("会话已关闭，请重新连接")
	default:
	}
	if strings.ContainsAny(step.Command, "\r\n") {
		return "", fmt.Errorf("命令必须为单行")
	}
	if len(step.Replies) > 8 {
		return "", fmt.Errorf("交互规则超过 8 条")
	}
	rules := make([]*regexp.Regexp, len(step.Replies))
	for i, reply := range step.Replies {
		re, err := regexp.Compile(reply.Pattern)
		if err != nil || strings.ContainsAny(reply.Answer, "\r\n") {
			return "", fmt.Errorf("交互规则无效")
		}
		rules[i] = re
	}
	// Pending asynchronous output cannot be used as completion of a new command.
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case c, ok := <-s.chunks:
			if !ok || c.err != nil {
				return "", fmt.Errorf("连接已断开")
			}
		default:
			goto drained
		}
	}
drained:
	// Closing the stream interrupts both a blocked Read and a blocked Write.
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()
	if err := s.send(ctx, step.Command+"\r\n"); err != nil {
		return "", err
	}
	output := normalizer{lineLimit: maxControlLine}
	received := 0
	pages := 0
	handled := make([]bool, len(rules))
	pageAt := -1
	replyAt := 0
	rejected := false
	terminator := configTerminator(step.Command)
	for {
		select {
		case <-ctx.Done():
			s.Close()
			return string(output.data), fmt.Errorf("命令超时或已取消；需要重连并核对现状: %w", ctx.Err())
		case c, ok := <-s.chunks:
			if !ok || c.err != nil {
				s.Close()
				return string(output.data), fmt.Errorf("读取中断；设备结果未知")
			}
			received += len(c.b)
			if received > MaxOutput {
				s.Close()
				return "", fmt.Errorf("设备输出超过 4 MiB，会话已停止")
			}
			scanFrom := output.lineStart
			if !output.append(c.b) {
				s.Close()
				return "", fmt.Errorf("CLI 单行输出超过 64 KiB，会话已停止")
			}
			if !rejected && rejection.Match(output.data[scanFrom:]) {
				rejected = true
			}
			if output.state != textState {
				continue
			}
			tail, tailStart := output.tail()
			if dataLine(tail, step.Command, terminator) {
				continue
			}
			last := pager.FindIndex(tail)
			if last != nil && tailStart+last[0] != pageAt && last[1] == len(tail) {
				pages++
				if pages > 1000 {
					s.Close()
					return string(output.data), fmt.Errorf("分页超过限制")
				}
				pageAt = tailStart + last[0]
				if err := s.send(ctx, " "); err != nil {
					return string(output.data), err
				}
				continue
			}
			replied := false
			for k, re := range rules {
				if handled[k] {
					continue
				}
				// Declared prompts are matched on the current line, never against
				// old configuration text or an already answered question.
				start := max(replyAt, tailStart)
				if start <= len(output.data) && re.Match(output.data[start:]) {
					handled[k] = true
					if err := s.send(ctx, step.Replies[k].Answer+"\r\n"); err != nil {
						return string(output.data), err
					}
					replied = true
					replyAt = len(output.data)
					break
				}
			}
			if replied {
				continue
			}
			m := prompt.FindSubmatch(tail)
			if m != nil {
				name := ""
				for _, group := range m[1:] {
					if len(group) > 0 {
						name = string(group)
						break
					}
				}
				if s.host == "" {
					s.host = name
				}
				expected := s.host
				if step.RestartPrompt != "" && !rejected {
					// The final declared reply confirms the restart. Optional save
					// questions may be absent; arbitrary prompts remain invalid.
					if !handled[len(handled)-1] || name != step.RestartPrompt {
						continue
					}
					expected = step.RestartPrompt
				}
				if strings.HasPrefix(step.Command, "sysname ") && !rejected {
					expected = strings.TrimPrefix(step.Command, "sysname ")
				}
				// Only square-bracket system views append a view to the hostname.
				// User prompts and RGOS prompts must match the complete hostname.
				if name != expected && !(len(m[2]) > 0 && strings.HasPrefix(name, expected+"-")) {
					continue
				}
				s.host = expected
				body := bytes.TrimSpace(output.data[:tailStart])
				// A running/startup dump needs its structural terminator as well as a prompt.
				lastLine := body[bytes.LastIndexByte(body, '\n')+1:]
				if !rejected && terminator != "" && string(bytes.TrimSpace(lastLine)) != terminator {
					continue
				}
				if rejected {
					return string(output.data), domain.ErrCommandRejected
				}
				if err := ctx.Err(); err != nil {
					s.Close()
					return string(output.data), err
				}
				text := strings.ToValidUTF8(string(body), "\ufffd")
				first, rest, _ := strings.Cut(text, "\n")
				if strings.TrimSpace(first) == step.Command {
					text = rest
				}
				if pages > 0 {
					text = pager.ReplaceAllString(text, "")
				}
				return strings.TrimSpace(text), nil
			}
			if question.Match(tail) {
				s.Close()
				return string(output.data), fmt.Errorf("出现未声明的确认或登录提示；已停止自动交互")
			}
		}
	}
}

func (s *Session) send(ctx context.Context, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n, err := io.WriteString(s.stream, value)
	if err == nil && n != len(value) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		s.Close()
		return fmt.Errorf("发送失败；设备结果可能未知: %w", err)
	}
	return nil
}
