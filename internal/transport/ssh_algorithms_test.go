package transport

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"networkworkbench/internal/domain"
)

// A legacy-only server exercises actual negotiation, not just list membership.
func TestLegacySSHRequiresOptInAndStillPinsHostKey(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	legacySigner, err := ssh.NewSignerWithAlgorithms(signer.(ssh.AlgorithmSigner), []string{ssh.KeyAlgoRSA})
	if err != nil {
		t.Fatal(err)
	}
	var authenticated atomic.Int32
	serverConfig := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, _ []byte) (*ssh.Permissions, error) {
		authenticated.Add(1)
		return nil, nil
	}}
	serverConfig.KeyExchanges = []string{"diffie-hellman-group1-sha1"}
	serverConfig.Ciphers = []string{"aes128-cbc"}
	serverConfig.MACs = []string{"hmac-sha1"}
	serverConfig.AddHostKey(legacySigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var connections sync.Map
	t.Cleanup(func() {
		listener.Close()
		connections.Range(func(k, _ any) bool { k.(net.Conn).Close(); return true })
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
				conn.SetDeadline(time.Now().Add(5 * time.Second))
				server, _, requests, err := ssh.NewServerConn(conn, serverConfig)
				if err != nil {
					return
				}
				defer server.Close()
				ssh.DiscardRequests(requests)
			}()
		}
	}()
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	if _, err := ProbeWithOptions(context.Background(), host, port, false); err == nil {
		t.Fatal("default probe negotiated legacy-only server")
	}
	fp, err := ProbeWithOptions(context.Background(), host, port, true)
	if err != nil || fp != ssh.FingerprintSHA256(signer.PublicKey()) {
		t.Fatalf("legacy probe failed: %q %v", fp, err)
	}
	if authenticated.Load() != 0 {
		t.Fatal("probe attempted authentication")
	}
	for _, tc := range []struct {
		name        string
		legacy      bool
		fingerprint string
		ok          bool
	}{
		{"default rejects", false, fp, false},
		{"opt in connects", true, fp, true},
		{"wrong key rejects", true, "SHA256:wrong", false},
		{"default remains secure", false, fp, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config, err := sshConfig(domain.Endpoint{Fingerprint: tc.fingerprint, LegacySSH: tc.legacy}, domain.Credentials{Username: "test", Password: "test"})
			if err != nil {
				t.Fatal(err)
			}
			conn, err := net.DialTimeout("tcp", listener.Addr().String(), 3*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(5 * time.Second))
			client, _, _, err := ssh.NewClientConn(conn, listener.Addr().String(), config)
			if client != nil {
				client.Close()
			}
			if (err == nil) != tc.ok {
				t.Fatalf("handshake success=%v, want %v: %v", err == nil, tc.ok, err)
			}
		})
	}
	if authenticated.Load() != 1 {
		t.Fatalf("untrusted or default client reached auth: %d", authenticated.Load())
	}
}
