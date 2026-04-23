package tunnel

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/JsprHpprtz/omninode/internal/config"
	"github.com/JsprHpprtz/omninode/internal/logger"
	"github.com/JsprHpprtz/omninode/pkg/api"
	"github.com/JsprHpprtz/omninode/pkg/auth"
)

// Tunnel manages the connection to the relay or direct listeners.
type Tunnel struct {
	cfg     *config.Config
	auth    *auth.Manager
	api     *api.Server
	log     *logger.Logger
	conn    *websocket.Conn
	session *Session
}

// Session represents an active agent session.
type Session struct {
	AgentID   string
	PublicKey []byte
}

// New creates a new tunnel manager.
func New(cfg *config.Config, authMgr *auth.Manager, apiServer *api.Server) (*Tunnel, error) {
	return &Tunnel{
		cfg:  cfg,
		auth: authMgr,
		api:  apiServer,
		log:  logger.New(),
	}, nil
}

// Run starts the tunnel and maintains the connection.
func (t *Tunnel) Run(ctx context.Context) error {
	u, err := url.Parse(t.cfg.RelayAddr)
	if err != nil {
		return fmt.Errorf("parse relay addr: %w", err)
	}

	if u.Scheme == "wss" || u.Scheme == "ws" {
		return t.runWebsocket(ctx, u)
	}

	// Default to direct mode if no relay specified
	return t.runDirect(ctx)
}

func (t *Tunnel) runWebsocket(ctx context.Context, u *url.URL) error {
	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		HandshakeTimeout: 10 * time.Second,
	}

	// Add node identification to URL
	q := u.Query()
	q.Set("node_id", t.auth.NodeID())
	q.Set("pubkey", t.auth.HexPubKey())
	u.RawQuery = q.Encode()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		t.log.Info("Connecting to relay: %s", u.String())

		conn, _, err := dialer.DialContext(ctx, u.String(), nil)
		if err != nil {
			t.log.Error("Dial failed: %v, retrying in 5s", err)
			time.Sleep(5 * time.Second)
			continue
		}

		t.conn = conn
		t.log.Info("Connected to relay")

		if err := t.handleConnection(ctx, conn); err != nil {
			t.log.Error("Connection error: %v", err)
		}

		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

func (t *Tunnel) runDirect(ctx context.Context) error {
	// Direct mode: HTTP server for health checks + WebSocket for commands
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		t.handleWebSocket(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "omninode %s | pairing: %s\n", t.auth.NodeID(), t.auth.PairingCode())
	})

	addr := t.cfg.ListenAddr
	if addr == "" {
		addr = "127.0.0.1:0"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	t.log.Info("Listening on %s", listener.Addr())

	server := &http.Server{Handler: mux}
	go server.Serve(listener)

	<-ctx.Done()
	return server.Shutdown(context.Background())
}

func (t *Tunnel) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		t.log.Error("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	t.handleConnection(r.Context(), conn)
}

func (t *Tunnel) handleConnection(ctx context.Context, conn *websocket.Conn) error {
	// Handle welcome message from relay (or direct connection)
	_, welcome, err := conn.ReadMessage()
	if err == nil {
		var welcomeMsg map[string]interface{}
		if json.Unmarshal(welcome, &welcomeMsg) == nil {
			if msgType, ok := welcomeMsg["type"].(string); ok && msgType == "relay_welcome" {
				t.log.Info("Relay welcome received")
			}
		}
	}

	// Main loop: receive commands from agent via relay, execute, respond
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return nil
			}
			return err
		}

		t.log.Info("Received command: %v", msg)

		// Check if this is an API request from an agent
		if method, ok := msg["method"].(string); ok && method != "" {
			// Forward to API server
			reqData, _ := json.Marshal(msg)
			respData, err := t.api.HandleJSON(reqData)
			if err != nil {
				t.log.Error("API error: %v", err)
				respData, _ = json.Marshal(map[string]string{"error": err.Error()})
			}

			// Send response back through relay
			if err := conn.WriteJSON(map[string]interface{}{
				"type":     "response",
				"request":  msg,
				"response": json.RawMessage(respData),
			}); err != nil {
				t.log.Error("Write error: %v", err)
				return err
			}
		} else {
			// Just log non-command messages
			t.log.Info("Non-command message: %v", msg)
		}
	}
}

// Session returns the active session if any.
func (t *Tunnel) Session() *Session {
	return t.session
}

// LocalAddr returns the local listening address.
func (t *Tunnel) LocalAddr() net.Addr {
	// TODO: implement for direct mode
	return nil
}
