package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type relayServer struct {
	nodes map[string]*nodeConn
}

type nodeConn struct {
	nodeID string
	pubKey string
	conn   *websocket.Conn
}

func main() {
	addr := flag.String("addr", ":8080", "Listen address")
	flag.Parse()

	r := &relayServer{nodes: make(map[string]*nodeConn)}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", r.handleWS)
	mux.HandleFunc("/nodes", r.handleListNodes)
	mux.HandleFunc("/nodes/", r.handleNodeAPI)
	mux.HandleFunc("/pair", r.handlePair)

	srv := &http.Server{Addr: *addr, Handler: mux}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down relay...")
		srv.Shutdown(ctx)
		cancel()
	}()

	log.Printf("Relay listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("relay: %v", err)
	}
}

func (r *relayServer) handleWS(w http.ResponseWriter, req *http.Request) {
	nodeID := req.URL.Query().Get("node_id")
	pubKey := req.URL.Query().Get("pubkey")
	if nodeID == "" {
		http.Error(w, "node_id required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Printf("upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	nc := &nodeConn{nodeID: nodeID, pubKey: pubKey, conn: conn}
	r.nodes[nodeID] = nc
	log.Printf("Node connected: %s", nodeID)

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Node %s disconnected: %v", nodeID, err)
			delete(r.nodes, nodeID)
			return
		}
	}
}

func (r *relayServer) handleListNodes(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var list []map[string]string
	for id, nc := range r.nodes {
		list = append(list, map[string]string{
			"node_id": id,
			"pubkey":  nc.pubKey,
		})
	}
	json.NewEncoder(w).Encode(list)
}

func (r *relayServer) handleNodeAPI(w http.ResponseWriter, req *http.Request) {
	http.Error(w, "not yet implemented", http.StatusNotImplemented)
}

func (r *relayServer) handlePair(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "paired"})
}
