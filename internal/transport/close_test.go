package transport

import (
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type blockedWriteConn struct {
	net.Conn
	block                atomic.Bool
	entered, closed      chan struct{}
	enterOnce, closeOnce sync.Once
}

func (c *blockedWriteConn) Write(p []byte) (int, error) {
	if c.block.Load() {
		c.enterOnce.Do(func() { close(c.entered) })
		<-c.closed
		return 0, net.ErrClosed
	}
	return c.Conn.Write(p)
}
func (c *blockedWriteConn) Close() error {
	c.closeOnce.Do(func() { close(c.closed) })
	return c.Conn.Close()
}
func TestSSHCloseInterruptsBlockedWrite(t *testing.T) {
	endpoint, credentials := localSSH(t)
	address := net.JoinHostPort(endpoint.Host, fmt.Sprint(endpoint.Port))
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	gated := &blockedWriteConn{Conn: conn, entered: make(chan struct{}), closed: make(chan struct{})}
	defer gated.Close()
	config, err := sshConfig(endpoint, credentials)
	if err != nil {
		t.Fatal(err)
	}
	cc, chans, reqs, err := ssh.NewClientConn(gated, address, config)
	if err != nil {
		t.Fatal(err)
	}
	client := ssh.NewClient(cc, chans, reqs)
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	writer, err := session.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stream := &sshStream{Reader: io.NopCloser(strings.NewReader("")), Writer: writer, client: client, session: session}
	gated.block.Store(true)
	written := make(chan error, 1)
	go func() { _, err := writer.Write([]byte("pending input")); written <- err }()
	select {
	case <-gated.entered:
	case <-time.After(time.Second):
		t.Fatal("write did not block")
	}
	closed := make(chan error, 4)
	for range 4 {
		go func() { closed <- stream.Close() }()
	}
	for range 4 {
		select {
		case <-closed:
		case <-time.After(time.Second):
			t.Fatal("Close blocked behind socket write")
		}
	}
	select {
	case <-written:
		// SSH may have accepted the bytes into its bounded transport queue;
		// cancellation promises termination, never proof of device delivery.
	case <-time.After(time.Second):
		t.Fatal("Close did not unblock writer")
	}
}
