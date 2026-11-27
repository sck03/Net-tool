// Package terminal forwards raw bytes with bounded buffers and ordered input.
// It deliberately has no CLI parser, automatic answers, or configuration policy.
package terminal

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"networkworkbench/internal/domain"
)

const MaxBuffered = 1 << 20
const MaxRead = 32 << 10
const MaxInput = 4 << 10

type Session struct {
	stream   io.ReadWriteCloser
	resize   func(int, int) error
	mu       sync.Mutex
	input    sync.Mutex
	buffer   []byte
	head     int
	pending  int
	base     uint64
	sequence uint64
	closed   bool
	reason   string
	done     chan struct{}
	space    chan struct{}
	once     sync.Once
	idle     *time.Timer
}

func New(stream io.ReadWriteCloser, resize func(int, int) error) *Session {
	s := &Session{stream: stream, resize: resize, done: make(chan struct{}), space: make(chan struct{}, 1)}
	s.idle = time.AfterFunc(30*time.Minute, func() { s.stop("30 分钟无输入，终端已关闭") })
	go s.receive()
	return s
}

func (s *Session) receive() {
	buf := make([]byte, 8192)
	for {
		n, err := s.stream.Read(buf)
		if n > 0 {
			for {
				s.mu.Lock()
				if s.closed {
					s.mu.Unlock()
					return
				}
				if s.pending+n <= MaxBuffered {
					s.appendOutput(buf[:n])
					s.mu.Unlock()
					break
				}
				s.mu.Unlock()
				// Backpressure: no dropped bytes and no unbounded output queue.
				select {
				case <-s.done:
					return
				case <-s.space:
				}
			}
		}
		if err != nil {
			s.stop("远端连接已结束；设备连接已释放，请重新连接")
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

// Grow only when needed. Once allocated, the ring reuses acknowledged space
// without moving the backlog on every read. Caller holds mu.
func (s *Session) appendOutput(data []byte) {
	if len(data) == 0 {
		return
	}
	if s.pending+len(data) > len(s.buffer) {
		capacity := min(MaxBuffered, max(s.pending+len(data), 2*len(s.buffer)))
		buffer := make([]byte, capacity)
		s.copyOutput(buffer[:s.pending])
		s.buffer = buffer
		s.head = 0
	}
	tail := (s.head + s.pending) % len(s.buffer)
	n := copy(s.buffer[tail:], data)
	copy(s.buffer, data[n:])
	s.pending += len(data)
}

// Copy at most two contiguous segments in logical output order.
func (s *Session) copyOutput(dst []byte) {
	n := copy(dst, s.buffer[s.head:])
	copy(dst[n:], s.buffer)
}

func (s *Session) Read(cursor uint64) (domain.TerminalOutput, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cursor < s.base || cursor > s.base+uint64(s.pending) {
		return domain.TerminalOutput{}, fmt.Errorf("终端输出游标无效或已被其他窗口消费，请关闭重连")
	}
	ack := int(cursor - s.base)
	if ack > 0 {
		s.head = (s.head + ack) % len(s.buffer)
		s.pending -= ack
		if s.pending == 0 {
			s.head = 0
		}
		s.base = cursor
		select {
		case s.space <- struct{}{}:
		default:
		}
	}
	n := min(s.pending, MaxRead)
	data := make([]byte, n)
	s.copyOutput(data)
	return domain.TerminalOutput{Data: data, Cursor: cursor + uint64(n), Closed: s.closed && n == s.pending, Reason: s.reason}, nil
}

func (s *Session) Position() (cursor, sequence uint64) {
	s.input.Lock()
	defer s.input.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.base, s.sequence
}

func (s *Session) Done() <-chan struct{} { return s.done }

func (s *Session) operation(ctx context.Context, fn func() error) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-s.done:
		return fmt.Errorf("终端已关闭")
	default:
	}
	stop := context.AfterFunc(ctx, func() { s.stop("输入或尺寸调整超时，连接已关闭") })
	defer stop()
	if err := fn(); err != nil {
		s.stop("终端传输中断；最后一次输入结果可能未知")
		return fmt.Errorf("终端传输中断；不要自动重发输入")
	}
	if err := ctx.Err(); err != nil {
		s.stop("输入或尺寸调整超时，连接已关闭")
		return err
	}
	select {
	case <-s.done:
		return fmt.Errorf("终端已关闭；最后一次操作结果可能未知，不要自动重发")
	default:
		return nil
	}
}

func (s *Session) Write(ctx context.Context, sequence uint64, data []byte) error {
	if len(data) == 0 || len(data) > MaxInput {
		return fmt.Errorf("单次输入须为 1–4096 字节")
	}
	if !s.input.TryLock() {
		return fmt.Errorf("上一次终端输入尚未完成")
	}
	defer s.input.Unlock()
	if sequence != s.sequence+1 {
		return fmt.Errorf("输入序号不连续，禁止重复发送；请关闭重连")
	}
	err := s.operation(ctx, func() error {
		n, err := s.stream.Write(data)
		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}
		return err
	})
	if err == nil {
		s.sequence = sequence
		s.mu.Lock()
		if !s.closed {
			s.idle.Reset(30 * time.Minute)
		}
		s.mu.Unlock()
	}
	return err
}

func (s *Session) Resize(ctx context.Context, cols, rows int) error {
	if !domain.ValidTerminalSize(cols, rows) {
		return fmt.Errorf("终端尺寸超出范围")
	}
	return s.operation(ctx, func() error {
		if s.resize == nil {
			return nil // Serial has no PTY, but still honors cancellation/closure.
		}
		return s.resize(cols, rows)
	})
}

func (s *Session) stop(reason string) {
	s.once.Do(func() {
		s.mu.Lock()
		s.closed = true
		s.reason = reason
		s.idle.Stop()
		s.mu.Unlock()
		close(s.done)
		s.stream.Close()
	})
}

func (s *Session) Close() error { s.stop("终端已关闭"); return nil }
