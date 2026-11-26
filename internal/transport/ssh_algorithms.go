package transport

import (
	"slices"

	"golang.org/x/crypto/ssh"
)

// Legacy algorithms are an explicit endpoint choice, never an automatic retry.
// Probe and authenticated connections must negotiate the same algorithm set.
func configureSSHAlgorithms(config *ssh.ClientConfig, legacy bool) {
	modern := ssh.SupportedAlgorithms()
	config.KeyExchanges = slices.Clone(modern.KeyExchanges)
	config.Ciphers = slices.Clone(modern.Ciphers)
	config.MACs = slices.Clone(modern.MACs)
	config.HostKeyAlgorithms = slices.Clone(modern.HostKeys)
	if !legacy {
		return
	}
	config.KeyExchanges = appendUnique(config.KeyExchanges, "diffie-hellman-group14-sha1", "diffie-hellman-group1-sha1")
	config.Ciphers = appendUnique(config.Ciphers, "aes128-cbc", "3des-cbc")
	config.MACs = appendUnique(config.MACs, "hmac-sha1", "hmac-sha1-96")
	config.HostKeyAlgorithms = appendUnique(config.HostKeyAlgorithms, "ssh-rsa")
}

func appendUnique(values []string, additions ...string) []string {
	for _, value := range additions {
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	return values
}
