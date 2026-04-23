package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/JsprHpprtz/omninode/internal/config"
	"github.com/JsprHpprtz/omninode/internal/logger"
	"github.com/JsprHpprtz/omninode/pkg/api"
)

// Server implements the Model Context Protocol for agent integration.
type Server struct {
	cfg    *config.Config
	api    *api.Server
	log    *logger.Logger
	stdin  io.Reader
	stdout io.Writer
}

// New creates a new MCP server.
func New(cfg *config.Config, apiServer *api.Server) *Server {
	return &Server{
		cfg:    cfg,
		api:    apiServer,
		log:    logger.New(),
		stdin:  os.Stdin,
		stdout: os.Stdout,
	}
}

// Run starts the MCP server over tunnel.
func (s *Server) Run(ctx context.Context) error {
	s.log.Info("MCP server ready (tunnel mode)")
	<-ctx.Done()
	return ctx.Err()
}

// RunStdio runs the MCP server over stdin/stdout for local agent integration.
func (s *Server) RunStdio(ctx context.Context) error {
	return s.runStream(ctx, s.stdin, s.stdout)
}

func (s *Server) runStream(ctx context.Context, r io.Reader, w io.Writer) error {
	go func() {
		<-ctx.Done()
		// Close stdin to unblock reader
		if f, ok := r.(*os.File); ok {
			f.Close()
		}
	}()

	return s.ReadLoop(r, w)
}

// HandleMessage processes an MCP JSON-RPC message.
func (s *Server) HandleMessage(data []byte) ([]byte, error) {
	var req struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      interface{}     `json:"id,omitempty"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params,omitempty"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return s.makeError(nil, -32700, "Parse error", err.Error())
	}

	if req.JSONRPC != "2.0" {
		return s.makeError(req.ID, -32600, "Invalid Request", "jsonrpc must be 2.0")
	}

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req.ID)
	case "tools/list":
		return s.handleToolsList(req.ID)
	case "tools/call":
		return s.handleToolsCall(req.ID, req.Params)
	default:
		return s.makeError(req.ID, -32601, "Method not found", req.Method)
	}
}

func (s *Server) handleInitialize(id interface{}) ([]byte, error) {
	result := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]bool{},
		},
		"serverInfo": map[string]string{
			"name":    "omninode",
			"version": "0.1.0",
		},
	}
	return s.makeResponse(id, result)
}

func (s *Server) handleToolsList(id interface{}) ([]byte, error) {
	tools := []map[string]interface{}{
		{
			"name":        "execute_command",
			"description": fmt.Sprintf("Execute a shell command on the node (mode: %s)", s.cfg.Mode),
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"command": map[string]string{"type": "string", "description": "Command to execute"},
					"args":    map[string]string{"type": "array", "description": "Command arguments"},
					"timeout": map[string]string{"type": "integer", "description": "Timeout in seconds"},
				},
				"required": []string{"command"},
			},
		},
		{
			"name":        "read_file",
			"description": "Read a file from the node",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]string{"type": "string", "description": "File path"},
				},
				"required": []string{"path"},
			},
		},
	}

	if s.cfg.Mode == config.ReadWrite || s.cfg.Mode == config.Root {
		tools = append(tools, map[string]interface{}{
			"name":        "write_file",
			"description": "Write a file on the node",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path":    map[string]string{"type": "string", "description": "File path"},
					"content": map[string]string{"type": "string", "description": "File content"},
				},
				"required": []string{"path", "content"},
			},
		})
	}

	if s.cfg.Mode == config.Root {
		tools = append(tools, map[string]interface{}{
			"name":        "list_directory",
			"description": "List files in a directory",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]string{"type": "string", "description": "Directory path"},
				},
				"required": []string{"path"},
			},
		})
	}

	result := map[string]interface{}{
		"tools": tools,
	}
	return s.makeResponse(id, result)
}

func (s *Server) handleToolsCall(id interface{}, params json.RawMessage) ([]byte, error) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return s.makeError(id, -32602, "Invalid params", err.Error())
	}

	// Forward to API server
	apiReq := struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}{
		Method: call.Name,
		Params: call.Arguments,
	}

	apiReqData, _ := json.Marshal(apiReq)
	respData, err := s.api.HandleJSON(apiReqData)
	if err != nil {
		return s.makeError(id, -32603, "Internal error", err.Error())
	}

	var apiResp map[string]interface{}
	json.Unmarshal(respData, &apiResp)

	result := map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": fmt.Sprintf("%v", apiResp),
			},
		},
		"isError": false,
	}

	if errStr, ok := apiResp["error"].(string); ok && errStr != "" {
		result["isError"] = true
	}

	return s.makeResponse(id, result)
}

func (s *Server) makeResponse(id interface{}, result interface{}) ([]byte, error) {
	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	}
	return json.Marshal(resp)
}

func (s *Server) makeError(id interface{}, code int, message, data string) ([]byte, error) {
	errObj := map[string]interface{}{
		"code":    code,
		"message": message,
	}
	if data != "" {
		errObj["data"] = data
	}
	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   errObj,
	}
	return json.Marshal(resp)
}

// ReadLoop reads MCP messages from a reader and dispatches them.
func (s *Server) ReadLoop(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		resp, err := s.HandleMessage(line)
		if err != nil {
			s.log.Error("Handle error: %v", err)
			continue
		}

		if resp != nil {
			resp = append(resp, '\n')
			if _, err := w.Write(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
