package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JsprHpprtz/omninode/internal/config"
)

// Manager handles keys, pairing, and authentication.
type Manager struct {
	nodeID      string
	privateKey  ed25519.PrivateKey
	publicKey   ed25519.PublicKey
	pairingCode string
	dataDir     string
}

// New creates or loads auth keys and pairing state.
func New(cfg *config.Config) (*Manager, error) {
	m := &Manager{
		nodeID:  cfg.NodeID,
		dataDir: cfg.DataDir,
	}

	if err := m.loadOrGenerateKeys(); err != nil {
		return nil, fmt.Errorf("keys: %w", err)
	}

	if cfg.PairingCode != "" {
		m.pairingCode = cfg.PairingCode
	} else {
		m.pairingCode = generatePairingCode()
		cfg.PairingCode = m.pairingCode
		if err := config.Save(cfg); err != nil {
			return nil, fmt.Errorf("save pairing code: %w", err)
		}
	}

	return m, nil
}

// NodeID returns the node's unique identifier.
func (m *Manager) NodeID() string {
	return m.nodeID
}

// PairingCode returns the current pairing code.
func (m *Manager) PairingCode() string {
	return m.pairingCode
}

// PublicKey returns the node's public key.
func (m *Manager) PublicKey() ed25519.PublicKey {
	return m.publicKey
}

// Sign signs data with the node's private key.
func (m *Manager) Sign(data []byte) []byte {
	return ed25519.Sign(m.privateKey, data)
}

// Verify verifies a signature against the given public key.
func (m *Manager) Verify(pubKey, data, sig []byte) bool {
	return ed25519.Verify(pubKey, data, sig)
}

func (m *Manager) loadOrGenerateKeys() error {
	privPath := filepath.Join(m.dataDir, "node.key")
	pubPath := filepath.Join(m.dataDir, "node.pub")

	privData, err := os.ReadFile(privPath)
	if err == nil {
		m.privateKey = ed25519.PrivateKey(privData)
		m.publicKey = m.privateKey.Public().(ed25519.PublicKey)
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}

	// Generate new keypair
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate: %w", err)
	}
	m.privateKey = priv
	m.publicKey = priv.Public().(ed25519.PublicKey)

	if err := os.WriteFile(privPath, priv, 0600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}
	if err := os.WriteFile(pubPath, m.publicKey, 0644); err != nil {
		return fmt.Errorf("write public key: %w", err)
	}

	return nil
}

func generatePairingCode() string {
	const digits = "0123456789"
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = digits[int(b[i])%len(digits)]
	}
	return string(b)
}

// HexPubKey returns the public key as a hex string.
func (m *Manager) HexPubKey() string {
	return hex.EncodeToString(m.publicKey)
}
