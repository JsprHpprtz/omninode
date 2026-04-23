package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const version = "0.1.0"

type nodeInfo struct {
	NodeID      string `json:"node_id"`
	PairingCode string `json:"pairing_code"`
	PubKey      string `json:"pubkey"`
	Mode        string `json:"mode"`
	Relay       string `json:"relay_addr"`
}

func main() {
	var (
		server     = flag.String("server", "http://localhost:8080", "Omninode API endpoint")
		pair       = flag.String("pair", "", "Pair with a node using pairing code")
		execCmd    = flag.String("exec", "", "Execute a command on the node")
		readFile   = flag.String("read", "", "Read a file from the node")
		writeFile  = flag.String("write", "", "Write to a file (format: path:content)")
		listNodes  = flag.Bool("list", false, "List paired nodes")
		nodeID     = flag.String("node", "", "Target node ID")
	)
	flag.Parse()

	client := &http.Client{Timeout: 30 * time.Second}

	if *listNodes {
		list(client, *server)
		return
	}

	if *pair != "" {
		pairNode(client, *server, *pair)
		return
	}

	if *nodeID == "" {
		fmt.Fprintln(os.Stderr, "Error: -node required")
		flag.Usage()
		os.Exit(1)
	}

	if *execCmd != "" {
		execute(client, *server, *nodeID, *execCmd, flag.Args())
		return
	}

	if *readFile != "" {
		read(client, *server, *nodeID, *readFile)
		return
	}

	if *writeFile != "" {
		write(client, *server, *nodeID, *writeFile)
		return
	}

	fmt.Printf("omni v%s - Universal Agent Node CLI\n", version)
	fmt.Println("Usage: omni -node <id> [options]")
	flag.Usage()
}

func list(client *http.Client, server string) {
	resp, err := client.Get(server + "/nodes")
	if err != nil {
		fmt.Fprintf(os.Stderr, "request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var nodes []nodeInfo
	if err := json.NewDecoder(resp.Body).Decode(&nodes); err != nil {
		fmt.Fprintf(os.Stderr, "decode failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Paired nodes:")
	for _, n := range nodes {
		fmt.Printf("  %s  mode=%s  relay=%s\n", n.NodeID, n.Mode, n.Relay)
	}
}

func pairNode(client *http.Client, server, code string) {
	body, _ := json.Marshal(map[string]string{"pairing_code": code})
	resp, err := client.Post(server+"/pair", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Fprintf(os.Stderr, "pair failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var info nodeInfo
	json.NewDecoder(resp.Body).Decode(&info)
	fmt.Printf("Paired with %s (mode: %s)\n", info.NodeID, info.Mode)
}

func execute(client *http.Client, server, nodeID, cmd string, args []string) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"command": cmd,
		"args":    args,
	})
	resp, err := client.Post(
		fmt.Sprintf("%s/nodes/%s/exec", server, nodeID),
		"application/json",
		bytes.NewReader(reqBody),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "exec failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if out, ok := result["stdout"].(string); ok && out != "" {
		fmt.Print(out)
	}
	if errStr, ok := result["error"].(string); ok && errStr != "" {
		fmt.Fprintf(os.Stderr, "Error: %s\n", errStr)
	}
	if stderr, ok := result["stderr"].(string); ok && stderr != "" {
		fmt.Fprint(os.Stderr, stderr)
	}
}

func read(client *http.Client, server, nodeID, path string) {
	reqBody, _ := json.Marshal(map[string]string{"path": path})
	resp, err := client.Post(
		fmt.Sprintf("%s/nodes/%s/read", server, nodeID),
		"application/json",
		bytes.NewReader(reqBody),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)

	if content, ok := result["content"]; ok {
		fmt.Print(content)
	} else if errStr, ok := result["error"]; ok {
		fmt.Fprintf(os.Stderr, "Error: %s\n", errStr)
	}
}

func write(client *http.Client, server, nodeID, spec string) {
	parts := strings.SplitN(spec, ":", 2)
	if len(parts) != 2 {
		fmt.Fprintln(os.Stderr, "write format: path:content")
		os.Exit(1)
	}
	path, content := parts[0], parts[1]

	reqBody, _ := json.Marshal(map[string]string{
		"path":    path,
		"content": content,
	})
	resp, err := client.Post(
		fmt.Sprintf("%s/nodes/%s/write", server, nodeID),
		"application/json",
		bytes.NewReader(reqBody),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if success, ok := result["success"].(bool); ok && success {
		fmt.Println("Written successfully.")
	} else if errStr, ok := result["error"].(string); ok {
		fmt.Fprintf(os.Stderr, "Error: %s\n", errStr)
	}
}
