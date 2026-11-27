package transport

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"networkworkbench/internal/domain"
)

func localSSH(t *testing.T, shell ...func(ssh.Channel)) (domain.Endpoint, domain.Credentials) {
	return localSSHWithStall(t, "", shell...)
}

func localSSHWithStall(t *testing.T, stall string, shell ...func(ssh.Channel)) (domain.Endpoint, domain.Credentials) {
	t.Helper()
	_, hostKey, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(hostKey)
	_, clientKey, _ := ed25519.GenerateKey(rand.Reader)
	pub, _ := ssh.NewPublicKey(clientKey.Public())
	pkcs8, _ := x509.MarshalPKCS8PrivateKey(clientKey)
	credentials := domain.Credentials{Username: "engineer", Password: "integration-only", PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))}
	config := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, b []byte) (*ssh.Permissions, error) {
		if c.User() == credentials.Username && string(b) == credentials.Password {
			return nil, nil
		}
		return nil, fmt.Errorf("rejected")
	}, PublicKeyCallback: func(c ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
		if c.User() == credentials.Username && string(k.Marshal()) == string(pub.Marshal()) {
			return nil, nil
		}
		return nil, fmt.Errorf("rejected")
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var connections sync.Map
	t.Cleanup(func() {
		listener.Close()
		connections.Range(func(key, value any) bool { key.(net.Conn).Close(); return true })
	})
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			connections.Store(conn, true)
			go func() {
				defer conn.Close()
				defer connections.Delete(conn)
				conn.SetDeadline(time.Now().Add(3 * time.Second))
				if stall != "" {
					conn.SetDeadline(time.Now().Add(25 * time.Second))
				}
				server, chans, reqs, err := ssh.NewServerConn(conn, config)
				if err != nil {
					return
				}
				defer server.Close()
				go ssh.DiscardRequests(reqs)
				for channel := range chans {
					if stall == "channel" {
						continue
					}
					if channel.ChannelType() != "session" {
						channel.Reject(ssh.UnknownChannelType, "session only")
						continue
					}
					ch, requests, err := channel.Accept()
					if err != nil {
						return
					}
					go func() {
						defer ch.Close()
						for req := range requests {
							if req.Type == stall {
								continue
							}
							switch req.Type {
							case "pty-req":
								req.Reply(true, nil)
							case "shell":
								req.Reply(true, nil)
								if len(shell) > 0 {
									go func() { defer ch.Close(); shell[0](ch) }()
									continue
								}
								reader := bufio.NewReader(ch)
								for {
									line, err := reader.ReadString('\n')
									if err != nil {
										return
									}
									q := strings.TrimSpace(line)
									if q == "" {
										io.WriteString(ch, "\r\n<H3C>")
									} else {
										io.WriteString(ch, q+"\r\nlocal-test-response\r\n<H3C>")
									}
								}
							case "window-change":
								req.Reply(true, nil)
							default:
								req.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	host, portString, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portString)
	return domain.Endpoint{Kind: "ssh", Host: host, Port: port, Fingerprint: ssh.FingerprintSHA256(signer.PublicKey())}, credentials
}

func TestSSHSetupTimeoutCoversChannelPTYAndShell(t *testing.T) {
	for _, phase := range []string{"channel", "pty-req", "shell"} {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()
			ep, credentials := localSSHWithStall(t, phase)
			started := time.Now()
			stream, err := openSSHSize(context.Background(), ep, credentials, 80, 24)
			if stream != nil {
				stream.Close()
			}
			if err == nil || time.Since(started) > 20*time.Second {
				t.Fatalf("stalled %s escaped setup timeout: elapsed=%s error=%v", phase, time.Since(started), err)
			}
		})
	}
}
func TestSSHProbeTrustPasswordAndPrivateKey(t *testing.T) {
	ep, c := localSSH(t)
	fp, err := ProbeWithOptions(context.Background(), ep.Host, ep.Port, false)
	if err != nil || fp != ep.Fingerprint {
		t.Fatal("probe", fp, err)
	}
	for _, kind := range []string{"password", "key"} {
		t.Run(kind, func(t *testing.T) {
			cred := c
			if kind == "password" {
				cred.PrivateKey = ""
			} else {
				cred.Password = ""
			}
			s, err := (Connector{}).Open(context.Background(), domain.Device{}, ep, cred)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			out, err := s.Execute(context.Background(), domain.Step{Command: "display version"})
			if err != nil || out != "local-test-response" {
				t.Fatalf("%q %v", out, err)
			}
		})
	}
	bad := ep
	bad.Fingerprint = "SHA256:not-trusted"
	if s, err := (Connector{}).Open(context.Background(), domain.Device{}, bad, c); err == nil {
		s.Close()
		t.Fatal("host key mismatch accepted")
	}
	bad = ep
	bad.Fingerprint = ""
	if _, err = (Connector{}).Open(context.Background(), domain.Device{}, bad, c); err == nil {
		t.Fatal("missing host trust accepted")
	}
}

func TestInteractiveSSHSupportsLoginControlsAndStderr(t *testing.T) {
	received := make(chan string, 1)
	ep, credentials := localSSH(t, func(ch ssh.Channel) {
		io.WriteString(ch, "Username:")
		io.WriteString(ch.Stderr(), "stderr-visible")
		b := make([]byte, 4)
		_, err := io.ReadFull(ch, b)
		if err != nil {
			return
		}
		received <- string(b)
		io.WriteString(ch, "\x1b[31m登录\x1b[0m")
		io.Copy(io.Discard, ch)
	})
	s, err := (Connector{}).OpenTerminal(context.Background(), domain.Device{}, ep, credentials, 120, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Resize(context.Background(), 90, 25); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(context.Background(), 1, []byte{3, 27, 'A', '\r'}); err != nil {
		t.Fatal(err)
	}
	select {
	case value := <-received:
		if value != "\x03\x1bA\r" {
			t.Fatalf("%q", value)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("raw input was not forwarded")
	}
	var cursor uint64
	var output strings.Builder
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		out, err := s.Read(cursor)
		if err != nil {
			t.Fatal(err)
		}
		cursor = out.Cursor
		output.Write(out.Data)
		if strings.Contains(output.String(), "Username:") && strings.Contains(output.String(), "stderr-visible") && strings.Contains(output.String(), "\x1b[31m登录\x1b[0m") {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("missing raw SSH output: %q", output.String())
}
