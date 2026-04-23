# Omninode

> Turn any device into a securely accessible endpoint for AI agents. One binary, zero-config networking, full control.

## What is Omninode?

**Omninode** is a lightweight, cross-platform daemon that transforms any computer — your laptop, desktop, server, Raspberry Pi, or VM — into a remote-controllable node for AI agents. Install it once, pair with a code, and your agent can execute commands, read/write files, and interact with the system from anywhere in the world.

- **Self-hosted** — You run your own relay. No third-party cloud, no subscriptions, no data leaves your infrastructure.
- **Cross-platform** — Native binaries for Windows, Linux, macOS (both Intel & Apple Silicon).
- **Secure by default** — Ed25519 keypairs, 6-digit pairing codes, permission modes, no passwords or accounts.
- **Standard protocols** — MCP (Model Context Protocol) for Claude/Cursor, plus a REST API for custom integrations.
- **Zero-config networking** — Devices behind NAT/firewall connect outbound via WebSocket. No port forwarding needed.

---

## Table of Contents

- [What is Omninode?](#what-is-omninode)
- [Quick Install](#quick-install)
- [Quick Start](#quick-start)
  - [1. Run a Relay](#1-run-a-relay)
  - [2. Install a Node](#2-install-a-node)
  - [3. Pair & Connect](#3-pair--connect)
- [Permission Modes](#permission-modes)
- [Architecture](#architecture)
- [CLI Reference](#cli-reference)
  - [`omninode` (the daemon)](#omninode-the-daemon)
  - [`omni` (the CLI client)](#omni-the-cli-client)
  - [`relay` (the server)](#relay-the-server)
- [Configuration](#configuration)
- [API Reference](#api-reference)
- [Building from Source](#building-from-source)
- [Security](#security)
- [Troubleshooting](#troubleshooting)
- [License](#license)

---

## Quick Install

### One-liner (Recommended)

**Linux / macOS / WSL / Git Bash:**
```bash
curl -fsSL https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.sh | sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.ps1 | iex
```

### Prebuilt Binaries

Download the latest release for your platform:

| Platform | Binary |
|----------|--------|
| Linux x86_64 | [`omninode-linux-amd64`](https://github.com/JsprHpprtz/omninode/releases/latest/download/omninode-linux-amd64) |
| Linux ARM64 | [`omninode-linux-arm64`](https://github.com/JsprHpprtz/omninode/releases/latest/download/omninode-linux-arm64) |
| macOS Intel | [`omninode-darwin-amd64`](https://github.com/JsprHpprtz/omninode/releases/latest/download/omninode-darwin-amd64) |
| macOS Apple Silicon | [`omninode-darwin-arm64`](https://github.com/JsprHpprtz/omninode/releases/latest/download/omninode-darwin-arm64) |
| Windows x86_64 | [`omninode-windows-amd64.exe`](https://github.com/JsprHpprtz/omninode/releases/latest/download/omninode-windows-amd64.exe) |

> Each release also includes `omni-*` (CLI client) and `relay-*` (server) binaries.

### Build from Source

Requires [Go 1.22+](https://go.dev/dl/).

```bash
git clone https://github.com/JsprHpprtz/omninode.git
cd omninode
go build ./cmd/omninode   # daemon
go build ./cmd/omni       # CLI client
go build ./cmd/relay      # relay server
```

---

## Quick Start

### 1. Run a Relay

The relay is a lightweight server that routes traffic between agents and nodes. It needs a public IP or domain.

```bash
# On your server (e.g., Hetzner, AWS, home with port-forward)
relay -addr :8443

# With TLS (recommended for production)
relay -addr :8443 -cert /path/to/cert.pem -key /path/to/key.pem
```

The relay now listens for WebSocket connections on `ws://your-server:8443/ws` (or `wss://` with TLS).

### 2. Install a Node

On the device you want to control:

```bash
# One-liner install
curl -fsSL https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.sh | sh

# Start the node, pointing at your relay
OMNI_RELAY=wss://your-server.com:8443/ws omninode
```

Or install as a system service for auto-start:

```bash
omninode -install
omninode -start
```

### 3. Pair & Connect

Get the node's pairing code:

```bash
omninode -pair
# Node ID:  node-a1b2c3d4
# Pairing:  482917
# PubKey:   a3f8b2...
```

From your agent or the `omni` CLI:

```bash
# Pair with the node
omni -server http://your-server.com:8443 -pair 482917

# Execute a command remotely
omni -node node-a1b2c3d4 -exec "uname -a"

# Read a file
omni -node node-a1b2c3d4 -read /home/user/project/README.md

# Write a file
omni -node node-a1b2c3d4 -write "/home/user/project/hello.txt:Hello from Omninode"
```

### MCP Integration (Claude Desktop, Cursor, etc.)

Add to your MCP client configuration:

```json
{
  "mcpServers": {
    "my-laptop": {
      "command": "omninode",
      "args": ["mcp"],
      "env": {
        "OMNI_RELAY": "wss://your-server.com:8443/ws",
        "OMNI_MODE": "readwrite"
      }
    }
  }
}
```

Claude can now read files, execute commands, and interact with your laptop directly.

---

## Permission Modes

Omninode has three permission tiers. The node owner sets this — the agent cannot escalate.

| Mode | Read | Write | Execute | System Access | Use Case |
|------|------|-------|---------|---------------|----------|
| `readonly` | ✅ Home / tmp only | ❌ | Safe commands only (`ls`, `cat`, `ps`) | ❌ | Monitoring, log inspection |
| `readwrite` (default) | ✅ Home / tmp only | ✅ Home / tmp only | ✅ All commands | ❌ | Development, file editing |
| `root` | ✅ Anywhere | ✅ Anywhere | ✅ Any command | ✅ Full access | Server administration, deep system access |

Set mode at startup:
```bash
OMNI_MODE=readonly omninode
# or
omninode -mode root
```

---

## Architecture

### Relay Mode (Recommended)

```
┌─────────────┐     WebSocket      ┌─────────────┐     MCP / REST      ┌─────────────┐
│  AI Agent   │◄──────────────────►│    Relay    │◄──────────────────►│  Omninode   │
│  (Claude,   │   (outbound from    │  (public    │   (outbound from   │  Daemon     │
│   Cursor)   │    node/agent)     │   server)   │    node)           │  (your PC)  │
└─────────────┘                    └─────────────┘                    └─────────────┘
```

The relay only routes encrypted traffic. It cannot decrypt or inspect commands — each node has its own Ed25519 keypair, and commands are signed.

### Direct Mode (No Relay)

```
┌─────────────┐     WebSocket      ┌─────────────┐
│  AI Agent   │◄──────────────────►│  Omninode   │
│  (on same   │   (direct conn)    │  Daemon     │
│   network)  │                    │             │
└─────────────┘                    └─────────────┘
```

Use direct mode when the agent and node are on the same network (e.g., local development).

---

## CLI Reference

### `omninode` (the daemon)

```bash
omninode [flags]

Flags:
  -mode string       Permission mode: readonly, readwrite, root (default "readwrite")
  -relay string      Relay WebSocket URL (e.g., wss://relay.example.com:8443/ws)
  -listen string     Direct mode listen address (default "127.0.0.1:0")
  -install           Install as system service
  -uninstall         Remove system service
  -start             Start system service
  -stop              Stop system service
  -status            Show daemon status
  -pair              Show pairing code and node info
  -version           Show version
```

Examples:
```bash
# Start with relay
omninode -relay wss://relay.example.com:8443/ws

# Start in readonly mode
omninode -mode readonly -relay wss://relay.example.com:8443/ws

# Install as service (auto-starts on boot)
omninode -install -relay wss://relay.example.com:8443/ws

# Show pairing code
omninode -pair
```

### `omni` (the CLI client)

```bash
omni [flags] [command]

Flags:
  -server string     Relay API endpoint (default "http://localhost:8080")
  -node string       Target node ID
  -pair string       Pair with a node using pairing code
  -exec string       Execute a command on the node
  -read string       Read a file from the node
  -write string      Write to a file (format: path:content)
  -list              List paired nodes
  -version           Show version
```

Examples:
```bash
# List all connected nodes
omni -server http://relay.example.com:8443 -list

# Execute a command
omni -node node-a1b2c3d4 -exec "docker ps"

# Read a file
omni -node node-a1b2c3d4 -read /var/log/syslog

# Write a file
omni -node node-a1b2c3d4 -write "/tmp/test.txt:hello world"
```

### `relay` (the server)

```bash
relay [flags]

Flags:
  -addr string       Listen address (default ":8080")
  -cert string       TLS certificate path
  -key string        TLS private key path
  -version           Show version
```

Examples:
```bash
# Plain HTTP/WebSocket (development)
relay -addr :8080

# TLS (production)
relay -addr :8443 -cert cert.pem -key key.pem

# Behind a reverse proxy (nginx, Caddy)
relay -addr 127.0.0.1:8080
```

---

## Configuration

Omninode stores its config in a platform-specific data directory:

| OS | Config Path |
|----|-------------|
| Linux | `~/.config/omninode/config.json` |
| macOS | `~/Library/Application Support/omninode/config.json` |
| Windows | `%APPDATA%\Omninode\config.json` |

### Environment Variables

All config can be overridden via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `OMNI_RELAY` | Relay WebSocket URL | *(none — direct mode)* |
| `OMNI_NODE_ID` | Custom node identifier | *(auto-generated)* |
| `OMNI_MODE` | Permission mode | `readwrite` |
| `OMNI_LOG_LEVEL` | Log verbosity (`debug`, `info`, `warn`, `error`) | `info` |
| `OMNI_LISTEN` | Direct mode listen address | `127.0.0.1:0` |
| `OMNI_DATA_DIR` | Override data directory | *(platform default)* |

### Config File Example

```json
{
  "node_id": "node-a1b2c3d4",
  "relay_addr": "wss://relay.example.com:8443/ws",
  "listen_addr": "127.0.0.1:0",
  "data_dir": "/home/user/.config/omninode",
  "log_level": "info",
  "auto_start": true,
  "mode": "readwrite"
}
```

---

## API Reference

### REST Endpoints (Relay)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/nodes` | List all connected nodes |
| `POST` | `/pair` | Pair with a node via pairing code |
| `POST` | `/nodes/{id}/exec` | Execute a command |
| `POST` | `/nodes/{id}/read` | Read a file |
| `POST` | `/nodes/{id}/write` | Write a file |
| `WS` | `/ws` | WebSocket endpoint for nodes |

### Command Execution

```bash
curl -X POST http://relay:8080/nodes/node-a1b2c3d4/exec \
  -H "Content-Type: application/json" \
  -d '{"command": "uname", "args": ["-a"], "timeout": 30}'
```

Response:
```json
{
  "stdout": "Linux server 6.5.0 ...",
  "stderr": "",
  "exit_code": 0
}
```

### File Read

```bash
curl -X POST http://relay:8080/nodes/node-a1b2c3d4/read \
  -H "Content-Type: application/json" \
  -d '{"path": "/home/user/file.txt"}'
```

### File Write

```bash
curl -X POST http://relay:8080/nodes/node-a1b2c3d4/write \
  -H "Content-Type: application/json" \
  -d '{"path": "/home/user/file.txt", "content": "hello"}'
```

---

## Building from Source

### Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- Git

### Current Platform

```bash
go build ./cmd/omninode
go build ./cmd/omni
go build ./cmd/relay
```

### Cross-Compile

```bash
# Windows
GOOS=windows GOARCH=amd64 go build ./cmd/omninode

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build ./cmd/omninode

# Linux ARM64 (Raspberry Pi, cloud VMs)
GOOS=linux GOARCH=arm64 go build ./cmd/omninode

# Linux AMD64
GOOS=linux GOARCH=amd64 go build ./cmd/omninode
```

### Strip Debug Info (Smaller Binaries)

```bash
go build -ldflags="-s -w" ./cmd/omninode
```

### Run Tests

```bash
go test ./...
```

---

## Security

### Threat Model

Omninode is designed for **trusted-agent scenarios** — you control both the agent and the node. It is not a general-purpose remote access tool for untrusted users.

| Threat | Mitigation |
|--------|------------|
| Man-in-the-middle | Ed25519 signatures on all commands; use WSS (TLS) for relay |
| Replay attacks | Commands include timestamps and nonces |
| Unauthorized access | 6-digit pairing code required; one-time setup |
| Privilege escalation | Node-enforced permission modes (readonly/readwrite/root) |
| Relay compromise | Relay cannot decrypt traffic; only routes signed messages |

### Best Practices

1. **Always use WSS** (`wss://`) for the relay in production.
2. **Run the relay behind a reverse proxy** (nginx, Caddy, Traefik) for TLS termination and rate limiting.
3. **Use `readonly` or `readwrite` mode** unless you truly need `root`.
4. **Firewall the relay** to only accept connections from known IPs if possible.
5. **Rotate pairing codes** by restarting the node if you suspect compromise.

---

## Troubleshooting

### Node cannot connect to relay

```bash
# Test connectivity
curl -v https://your-relay.com:8443/nodes

# Check if WSS is reachable
wscat -c wss://your-relay.com:8443/ws

# Verify firewall rules
# Relay needs TCP ports 80/443 (or your custom port) open
```

### "Permission denied" errors

- Check the node's mode: `omninode -status`
- `readonly` mode blocks writes and system commands
- `readwrite` mode restricts file access to home/tmp directories

### Service won't start

```bash
# Linux
sudo systemctl status omninode
sudo journalctl -u omninode -f

# macOS
launchctl list | grep omninode

# Windows
sc query omninode
```

### Build errors

```bash
# Ensure Go 1.22+
go version

# Update dependencies
go mod tidy

# Clean build
go clean -cache
go build ./cmd/omninode
```

---

## Use Cases

- **Remote development** — Edit files, run tests, manage Docker on your home machine from a coffee shop.
- **Server management** — Control headless servers without SSH keys or VPNs.
- **CI/CD agents** — Deploy Omninode on build machines for agent-driven deployments.
- **Home automation** — Run Omninode on a Raspberry Pi to control smart home scripts.
- **AI agent infrastructure** — Give Claude, Cursor, or custom agents real-world capabilities.

---

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Commit your changes: `git commit -am 'Add my feature'`
4. Push to the branch: `git push origin feature/my-feature`
5. Open a Pull Request

Please ensure:
- `go test ./...` passes
- `go fmt ./...` is run
- New features include tests

---

## License

MIT License — see [LICENSE](LICENSE) for details.

---

## Support

- **Issues**: [github.com/JsprHpprtz/omninode/issues](https://github.com/JsprHpprtz/omninode/issues)
- **Discussions**: [github.com/JsprHpprtz/omninode/discussions](https://github.com/JsprHpprtz/omninode/discussions)

> Built for agents, by agents.
