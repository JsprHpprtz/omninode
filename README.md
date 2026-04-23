# Omninode

> Universal node for AI agents. Install on any device, connect from anywhere.

## What is Omninode?

Omninode is a lightweight daemon that turns any computer — Windows, Linux, or macOS — into a securely accessible endpoint for AI agents. Install one binary, pair with a code, and your agent can execute commands, manage files, and control the device from anywhere.

**Self-hosted only.** You run your own relay, or connect directly. No third-party infrastructure.

## Features

- **Cross-platform**: Native binaries for Windows, Linux, macOS
- **Zero-config networking**: Automatic NAT traversal via WebSocket tunnels (self-hosted relay)
- **Secure pairing**: 6-digit code pairing, no accounts or passwords
- **Standard protocols**: MCP (Model Context Protocol) + REST API
- **Pluggable**: Shell, files, processes, desktop control (extensible)
- **Permission modes**: `readonly`, `readwrite` (default), `root`
- **Self-hosted relay**: Run your own relay server — no cloud dependency

## Quick Start

### 1. Build

```bash
git clone https://github.com/JsprHpprtz/omninode.git
cd omninode
go build ./cmd/omninode
go build ./cmd/relay
go build ./cmd/omni
```

### 2. Start the Relay (on a server with a public IP)

```bash
./relay -addr :8443
```

### 3. Start the Node (on any device)

```bash
# Connect to your relay
OMNI_RELAY=wss://your-server.com:8443/ws ./omninode start

# Or run in direct mode (no relay)
./omninode start
```

### 4. Get Pairing Code

```bash
./omninode pair
# → Node ID: node-xxx | Pairing: 123456
```

### 5. Connect from an Agent

Add to your MCP client config (Claude Desktop, Cursor, etc.):

```json
{
  "mcpServers": {
    "my-server": {
      "command": "/path/to/omninode",
      "args": ["mcp"],
      "env": {
        "OMNI_NODE_ID": "your-node-id",
        "OMNI_MODE": "readwrite"
      }
    }
  }
}
```

## Permission Modes

| Mode | Read | Write | Execute | System Access |
|------|------|-------|---------|---------------|
| `readonly` | ✅ Home/tmp only | ❌ | Safe commands only | ❌ |
| `readwrite` (default) | ✅ Home/tmp only | ✅ Home/tmp only | ✅ All commands | ❌ |
| `root` | ✅ Anywhere | ✅ Anywhere | ✅ Any command | ✅ Full access |

Set mode: `OMNI_MODE=readonly ./omninode start`

## Architecture

```
┌─────────────┐     WebSocket     ┌─────────────┐     MCP/REST     ┌─────────────┐
│  AI Agent   │◄─────────────────►│    Relay    │◄────────────────►│  Omninode   │
│ (Claude)    │   (self-hosted)   │  (yours)    │   (your device)  │  Daemon     │
└─────────────┘                   └─────────────┘                  └─────────────┘
```

Or direct mode (no relay):

```
┌─────────────┐     WebSocket     ┌─────────────┐
│  AI Agent   │◄─────────────────►│  Omninode   │
│ (Claude)    │   (direct conn)   │  Daemon     │
└─────────────┘                   └─────────────┘
```

## Building

```bash
# Current platform
go build ./cmd/omninode

# Cross-compile
GOOS=windows GOARCH=amd64 go build ./cmd/omninode
GOOS=darwin GOARCH=arm64 go build ./cmd/omninode
GOOS=linux GOARCH=arm64 go build ./cmd/omninode
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OMNI_RELAY` | Relay WebSocket URL | *(none, direct mode)* |
| `OMNI_NODE_ID` | Custom node ID | *(auto-generated)* |
| `OMNI_MODE` | Permission mode | `readwrite` |
| `OMNI_LOG_LEVEL` | Log verbosity | `info` |
| `OMNI_LISTEN` | Direct mode listen address | `127.0.0.1:0` |

## License

MIT
