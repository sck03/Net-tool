// Package transport adapts SSH and serial streams without vendor commands.
package transport

import (
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
	"golang.org/x/crypto/ssh"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
	"networkworkbench/internal/session/cli"
	"networkworkbench/internal/session/terminal"
)

type Connector struct{}

func (Connector) ValidateConnection(e domain.Endpoint, c domain.Credentials) error {
	if e.Kind == "ssh" {
		_, err := sshConfig(e, c)
		return err
	}
	return nil
}

func (Connector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, c domain.Credentials) (ports.Session, error) {
	stream, err := openStream(ctx, e, c, 160, 40)
	if err != nil {
		return nil, err
	}
	s := cli.New(stream)
	if err = s.Sync(ctx); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (Connector) OpenTerminal(ctx context.Context, _ domain.Device, e domain.Endpoint, c domain.Credentials, cols, rows int) (ports.InteractiveSession, error) {
	if !domain.ValidTerminalSize(cols, rows) {
		return nil, fmt.Errorf("终端尺寸超出范围")
	}
	stream, err := openStream(ctx, e, c, cols, rows)
	if err != nil {
		return nil, err
	}
	var resize func(int, int) error
	if ssh, ok := stream.(*sshStream); ok {
		resize = func(cols, rows int) error { return ssh.session.WindowChange(rows, cols) }
	}
	return terminal.New(stream, resize), nil
}

func openStream(ctx context.Context, e domain.Endpoint, c domain.Credentials, cols, rows int) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var stream io.ReadWriteCloser
	var err error
	switch e.Kind {
	case "ssh":
		stream, err = openSSHSize(ctx, e, c, cols, rows)
	case "serial":
		stream, err = openSerial(e)
	default:
		return nil, fmt.Errorf("真实连接不支持 %s", e.Kind)
	}
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		stream.Close()
		return nil, err
	}
	return stream, nil
}

type sshStream struct {
	io.Reader
	io.Writer
	client    *ssh.Client
	session   *ssh.Session
	closeOnce sync.Once
	closeErr  error
}

func (s *sshStream) Close() error {
	s.closeOnce.Do(func() {
		// Close the transport first: session.Close can block behind a socket write.
		s.closeErr = s.client.Close()
		if closer, ok := s.Reader.(io.Closer); ok {
			closer.Close()
		}
	})
	return s.closeErr
}
func sshConfig(e domain.Endpoint, c domain.Credentials) (*ssh.ClientConfig, error) {
	if e.Fingerprint == "" {
		return nil, fmt.Errorf("请先获取并核对 SSH 主机指纹")
	}
	if c.Username == "" {
		return nil, fmt.Errorf("SSH 用户名必填")
	}
	methods := []ssh.AuthMethod{}
	if c.Password != "" {
		methods = append(methods, ssh.Password(c.Password))
	}
	if c.PrivateKey != "" {
		var signer ssh.Signer
		var err error
		if c.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(c.PrivateKey), []byte(c.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(c.PrivateKey))
		}
		if err != nil {
			return nil, fmt.Errorf("私钥或私钥口令无效")
		}
		methods = append(methods, ssh.PublicKeys(signer))
	}
	if len(methods) == 0 {
		return nil, fmt.Errorf("需要密码或私钥")
	}
	config := &ssh.ClientConfig{User: c.Username, Auth: methods, Timeout: 10 * time.Second, HostKeyCallback: func(host string, remote net.Addr, key ssh.PublicKey) error {
		if ssh.FingerprintSHA256(key) != e.Fingerprint {
			return fmt.Errorf("SSH 主机密钥与信任指纹不一致，已拒绝连接")
		}
		return nil
	}}
	configureSSHAlgorithms(config, e.LegacySSH)
	return config, nil
}
func openSSHSize(ctx context.Context, e domain.Endpoint, c domain.Credentials, cols, rows int) (io.ReadWriteCloser, error) {
	config, err := sshConfig(e, c)
	if err != nil {
		return nil, err
	}
	address := net.JoinHostPort(e.Host, strconv.Itoa(e.Port))
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("SSH 地址无法连接: %w", err)
	}
	// Cover authentication, channel creation, PTY and shell requests with one
	// deadline. A peer may authenticate successfully and then stop replying.
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		conn.Close()
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	cc, chans, reqs, err := ssh.NewClientConn(conn, address, config)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("SSH 握手或认证失败: %w", err)
	}
	client := ssh.NewClient(cc, chans, reqs)
	session, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, err
	}
	reader, output := io.Pipe()
	opened := false
	defer func() {
		if !opened {
			reader.Close()
			output.Close()
			client.Close()
		}
	}()
	session.Stdout, session.Stderr = output, output
	writer, err := session.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err = session.RequestPty("xterm", rows, cols, ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 9600, ssh.TTY_OP_OSPEED: 9600}); err != nil {
		return nil, err
	}
	if err = session.Shell(); err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	// Established streams have their own operation deadlines and idle policy.
	if err = conn.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	opened = true
	go func() { session.Wait(); output.Close() }()
	return &sshStream{Reader: reader, Writer: writer, client: client, session: session}, nil
}

// ProbeWithOptions returns a candidate fingerprint without authenticating or trusting it.
func ProbeWithOptions(ctx context.Context, host string, port int, legacy bool) (string, error) {
	if host == "" || port < 1 || port > 65535 {
		return "", fmt.Errorf("地址或端口无效")
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	fp := ""
	config := &ssh.ClientConfig{User: "fingerprint-probe", HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
		fp = ssh.FingerprintSHA256(k)
		return fmt.Errorf("指纹探测结束")
	}}
	configureSSHAlgorithms(config, legacy)
	_, _, _, err = ssh.NewClientConn(conn, address, config)
	if fp != "" {
		return fp, nil
	}
	return "", fmt.Errorf("无法读取 SSH 指纹: %w", err)
}
func openSerial(e domain.Endpoint) (io.ReadWriteCloser, error) {
	parity := serial.NoParity
	switch e.Parity {
	case "even":
		parity = serial.EvenParity
	case "odd":
		parity = serial.OddParity
	}
	stop := serial.OneStopBit
	if e.StopBits == 2 {
		stop = serial.TwoStopBits
	}
	p, err := serial.Open(e.SerialPort, &serial.Mode{BaudRate: e.Baud, DataBits: e.DataBits, Parity: parity, StopBits: stop})
	if err != nil {
		return nil, fmt.Errorf("无法打开串口（检查占用、驱动和参数）: %w", err)
	}
	if err = p.SetReadTimeout(250 * time.Millisecond); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

type SerialPort struct {
	Name         string `json:"name"`
	USB          bool   `json:"usb"`
	VID          string `json:"vid"`
	PID          string `json:"pid"`
	SerialNumber string `json:"serialNumber"`
}

func Ports() ([]SerialPort, error) {
	ps, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	result := []SerialPort{}
	for _, p := range ps {
		result = append(result, SerialPort{p.Name, p.IsUSB, p.VID, p.PID, p.SerialNumber})
	}
	return result, nil
}
