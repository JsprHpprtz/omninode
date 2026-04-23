package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// PermissionMode controls what the agent can do.
type PermissionMode string

const (
	// ReadOnly — agent can only read files and execute non-destructive commands
	ReadOnly PermissionMode = "readonly"
	// ReadWrite — agent can read/write files in user directories
	ReadWrite PermissionMode = "readwrite"
	// Root — agent has full system access (dangerous)
	Root PermissionMode = "root"
)

// Config holds all omninode configuration.
type Config struct {
	NodeID      string         `json:"node_id"`
	RelayAddr   string         `json:"relay_addr"`
	ListenAddr  string         `json:"listen_addr"`
	DataDir     string         `json:"data_dir"`
	LogLevel    string         `json:"log_level"`
	AutoStart   bool           `json:"auto_start"`
	PairingCode string         `json:"pairing_code,omitempty"`
	Mode        PermissionMode `json:"mode"`
}

// DefaultRelay is the default relay endpoint (empty = no relay, run in direct mode).
// Users can set their own relay via OMNI_RELAY env var or config.
const DefaultRelay = ""

// Load reads config from disk or creates defaults.
func Load() (*Config, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, fmt.Errorf("data dir: %w", err)
	}

	path := filepath.Join(dir, "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := defaults(dir)
			if err := Save(cfg); err != nil {
				return nil, fmt.Errorf("save default config: %w", err)
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Apply env overrides
	cfg.applyEnv()

	return &cfg, nil
}

// Save writes config to disk.
func Save(cfg *Config) error {
	dir, err := DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	path := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(path, data, 0600)
}

// DataDir returns the platform-specific data directory.
func DataDir() (string, error) {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("LOCALAPPDATA")
		if appData == "" {
			return "", fmt.Errorf("LOCALAPPDATA not set")
		}
		return filepath.Join(appData, "Omninode"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "omninode"), nil
}

func (cfg *Config) applyEnv() {
	if v := os.Getenv("OMNI_RELAY"); v != "" {
		cfg.RelayAddr = v
	}
	if v := os.Getenv("OMNI_NODE_ID"); v != "" {
		cfg.NodeID = v
	}
	if v := os.Getenv("OMNI_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("OMNI_LISTEN"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("OMNI_MODE"); v != "" {
		cfg.Mode = PermissionMode(v)
	}
}

func defaults(dir string) *Config {
	cfg := &Config{
		NodeID:     generateNodeID(),
		RelayAddr:  DefaultRelay,
		ListenAddr: "127.0.0.1:0",
		DataDir:    dir,
		LogLevel:   "info",
		AutoStart:  true,
		Mode:       ReadWrite, // Default: readwrite (safe but useful)
	}
	cfg.applyEnv()
	return cfg
}

func generateNodeID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return "node-" + hex.EncodeToString(b)
}
