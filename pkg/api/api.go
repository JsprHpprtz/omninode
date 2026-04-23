package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/JsprHpprtz/omninode/internal/config"
	"github.com/JsprHpprtz/omninode/internal/logger"
	"github.com/JsprHpprtz/omninode/pkg/auth"
)

// Server handles command execution and file operations.
type Server struct {
	cfg  *config.Config
	auth *auth.Manager
	log  *logger.Logger
}

// CommandRequest is a request to execute a command.
type CommandRequest struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Env     []string `json:"env,omitempty"`
	Timeout int      `json:"timeout,omitempty"`
}

// CommandResponse is the result of a command execution.
type CommandResponse struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
}

// FileReadRequest requests a file read.
type FileReadRequest struct {
	Path string `json:"path"`
}

// FileReadResponse returns file contents.
type FileReadResponse struct {
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}

// FileWriteRequest requests a file write.
type FileWriteRequest struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// FileWriteResponse confirms a write.
type FileWriteResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// New creates a new API server.
func New(cfg *config.Config, authMgr *auth.Manager) *Server {
	return &Server{
		cfg:  cfg,
		auth: authMgr,
		log:  logger.New(),
	}
}

// Run starts the API server (over tunnel).
func (s *Server) Run(ctx context.Context) error {
	s.log.Info("API server ready (mode: %s)", s.cfg.Mode)
	<-ctx.Done()
	return ctx.Err()
}

// ExecuteCommand runs a shell command and returns the result.
func (s *Server) ExecuteCommand(req CommandRequest) CommandResponse {
	if !s.canExecute() {
		return CommandResponse{
			Error:    fmt.Sprintf("command execution disabled in %s mode", s.cfg.Mode),
			ExitCode: -1,
		}
	}

	s.log.Info("Executing: %s", sanitizeCmd(req.Command, req.Args))

	shell := "sh"
	shellFlag := "-c"
	if runtime.GOOS == "windows" {
		shell = "cmd"
		shellFlag = "/C"
	}

	cmdStr := req.Command
	if len(req.Args) > 0 {
		cmdStr = req.Command + " " + strings.Join(req.Args, " ")
	}

	// In readonly mode, only allow safe commands
	if s.cfg.Mode == config.ReadOnly && !isSafeCommand(req.Command) {
		return CommandResponse{
			Error:    fmt.Sprintf("command '%s' not allowed in readonly mode", req.Command),
			ExitCode: -1,
		}
	}

	ctx := context.Background()
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.Timeout)*time.Second)
		defer cancel()
	}

	cmd := exec.CommandContext(ctx, shell, shellFlag, cmdStr)
	if req.Dir != "" {
		cmd.Dir = req.Dir
	}
	if len(req.Env) > 0 {
		cmd.Env = append(cmd.Env, req.Env...)
	}

	stdout, err := cmd.Output()
	var stderr []byte
	var exitCode int

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr = exitErr.Stderr
			exitCode = exitErr.ExitCode()
		} else {
			return CommandResponse{
				Error:    err.Error(),
				ExitCode: -1,
			}
		}
	}

	return CommandResponse{
		Stdout:   string(stdout),
		Stderr:   string(stderr),
		ExitCode: exitCode,
	}
}

// ReadFile reads a file from the node.
func (s *Server) ReadFile(req FileReadRequest) FileReadResponse {
	if !s.canRead() {
		return FileReadResponse{Error: fmt.Sprintf("file read disabled in %s mode", s.cfg.Mode)}
	}

	if err := s.validatePath(req.Path); err != nil {
		return FileReadResponse{Error: err.Error()}
	}

	content, err := os.ReadFile(req.Path)
	if err != nil {
		return FileReadResponse{Error: err.Error()}
	}
	return FileReadResponse{Content: string(content)}
}

// WriteFile writes a file on the node.
func (s *Server) WriteFile(req FileWriteRequest) FileWriteResponse {
	if !s.canWrite() {
		return FileWriteResponse{Success: false, Error: fmt.Sprintf("file write disabled in %s mode", s.cfg.Mode)}
	}

	if err := s.validatePath(req.Path); err != nil {
		return FileWriteResponse{Success: false, Error: err.Error()}
	}

	if err := os.MkdirAll(filepath.Dir(req.Path), 0755); err != nil {
		return FileWriteResponse{Success: false, Error: err.Error()}
	}

	if err := os.WriteFile(req.Path, []byte(req.Content), 0644); err != nil {
		return FileWriteResponse{Success: false, Error: err.Error()}
	}
	return FileWriteResponse{Success: true}
}

// ListDirectory lists files in a directory.
func (s *Server) ListDirectory(path string) ([]string, error) {
	if !s.canRead() {
		return nil, fmt.Errorf("directory listing disabled in %s mode", s.cfg.Mode)
	}

	if err := s.validatePath(path); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		info, _ := entry.Info()
		line := entry.Name()
		if info != nil {
			line = fmt.Sprintf("%s %10d %s %s",
				info.Mode(),
				info.Size(),
				info.ModTime().Format("Jan 02 15:04"),
				entry.Name(),
			)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// HandleJSON processes a JSON request and returns a JSON response.
func (s *Server) HandleJSON(data []byte) ([]byte, error) {
	var req struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, err
	}

	switch req.Method {
	case "execute":
		var cmdReq CommandRequest
		if err := json.Unmarshal(req.Params, &cmdReq); err != nil {
			return nil, err
		}
		resp := s.ExecuteCommand(cmdReq)
		return json.Marshal(resp)

	case "read_file":
		var fileReq FileReadRequest
		if err := json.Unmarshal(req.Params, &fileReq); err != nil {
			return nil, err
		}
		resp := s.ReadFile(fileReq)
		return json.Marshal(resp)

	case "write_file":
		var fileReq FileWriteRequest
		if err := json.Unmarshal(req.Params, &fileReq); err != nil {
			return nil, err
		}
		resp := s.WriteFile(fileReq)
		return json.Marshal(resp)

	case "list_directory":
		var dirReq struct{ Path string `json:"path"` }
		if err := json.Unmarshal(req.Params, &dirReq); err != nil {
			return nil, err
		}
		lines, err := s.ListDirectory(dirReq.Path)
		if err != nil {
			return json.Marshal(map[string]string{"error": err.Error()})
		}
		return json.Marshal(map[string]interface{}{"entries": lines})

	default:
		return json.Marshal(map[string]string{"error": "unknown method: " + req.Method})
	}
}

// Permission checks

func (s *Server) canRead() bool {
	return s.cfg.Mode == config.ReadOnly || s.cfg.Mode == config.ReadWrite || s.cfg.Mode == config.Root
}

func (s *Server) canWrite() bool {
	return s.cfg.Mode == config.ReadWrite || s.cfg.Mode == config.Root
}

func (s *Server) canExecute() bool {
	return s.cfg.Mode == config.ReadWrite || s.cfg.Mode == config.Root || s.cfg.Mode == config.ReadOnly
}

// validatePath prevents directory traversal and restricts access based on mode.
func (s *Server) validatePath(path string) error {
	// Clean the path
	path = filepath.Clean(path)

	// Block directory traversal
	if strings.Contains(path, "..") {
		return fmt.Errorf("path contains invalid characters")
	}

	// In root mode, allow anything (user explicitly chose danger)
	if s.cfg.Mode == config.Root {
		return nil
	}

	// In readwrite/readonly mode, restrict to user-accessible directories
	home, err := os.UserHomeDir()
	if err == nil && (strings.HasPrefix(path, home) || path == home) {
		return nil
	}

	// Allow temp directory
	tmp := os.TempDir()
	if strings.HasPrefix(path, tmp) {
		return nil
	}

	// Allow current working directory
	cwd, err := os.Getwd()
	if err == nil && strings.HasPrefix(path, cwd) {
		return nil
	}

	// Allow explicit allowed system paths (readonly-safe)
	allowedPaths := []string{
		"/tmp", "/var/tmp",
	}
	if runtime.GOOS == "windows" {
		allowedPaths = append(allowedPaths, os.Getenv("TEMP"), os.Getenv("TMP"))
	}

	for _, allowed := range allowedPaths {
		if allowed != "" && strings.HasPrefix(path, allowed) {
			return nil
		}
	}

	return fmt.Errorf("path '%s' is outside allowed directories (mode: %s)", path, s.cfg.Mode)
}

// isSafeCommand checks if a command is safe for readonly mode.
func isSafeCommand(cmd string) bool {
	safe := []string{
		"ls", "cat", "head", "tail", "less", "more",
		"pwd", "echo", "whoami", "date", "uname", "hostname",
		"ps", "top", "htop", "df", "du", "free",
		"find", "grep", "awk", "sed", "sort", "uniq",
		"wc", "file", "which", "whereis",
		"git", "go", "python", "python3", "node", "npm",
	}
	for _, s := range safe {
		if cmd == s {
			return true
		}
	}
	return false
}

// sanitizeCmd removes sensitive paths from log output.
func sanitizeCmd(cmd string, args []string) string {
	result := cmd
	if len(args) > 0 {
		result += " " + strings.Join(args, " ")
	}
	// Replace home directory with ~
	home, _ := os.UserHomeDir()
	if home != "" {
		result = strings.ReplaceAll(result, home, "~")
	}
	return result
}
