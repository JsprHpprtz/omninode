package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/JsprHpprtz/omninode/internal/config"
	"github.com/JsprHpprtz/omninode/internal/logger"
	"github.com/JsprHpprtz/omninode/pkg/api"
	"github.com/JsprHpprtz/omninode/pkg/auth"
	"github.com/JsprHpprtz/omninode/pkg/mcp"
	"github.com/JsprHpprtz/omninode/pkg/platform"
	"github.com/JsprHpprtz/omninode/pkg/tunnel"
)

func main() {
	var (
		mode       = flag.String("mode", "readwrite", "Permission mode: readonly, readwrite, root")
		relay      = flag.String("relay", "", "Relay address (ws://host:port or wss://host:port)")
		install    = flag.Bool("install", false, "Install as system service")
		uninstall  = flag.Bool("uninstall", false, "Uninstall system service")
		startSvc   = flag.Bool("start", false, "Start system service")
		stopSvc    = flag.Bool("stop", false, "Stop system service")
		status     = flag.Bool("status", false, "Show status")
		pair       = flag.Bool("pair", false, "Show pairing code")
	)
	flag.Parse()

	if *install {
		if err := platform.InstallDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "install failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Omninode installed as system service.")
		return
	}

	if *uninstall {
		if err := platform.UninstallDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "uninstall failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Omninode uninstalled.")
		return
	}

	if *startSvc {
		if err := platform.StartDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "start failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Omninode started.")
		return
	}

	if *stopSvc {
		if err := platform.StopDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "stop failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Omninode stopped.")
		return
	}

	if *status {
		platform.PrintStatus()
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	if *relay != "" {
		cfg.RelayAddr = *relay
	}
	cfg.Mode = config.PermissionMode(*mode)

	if *pair {
		authMgr, err := auth.New(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "auth: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Node ID:  %s\n", authMgr.NodeID())
		fmt.Printf("Pairing:  %s\n", authMgr.PairingCode())
		fmt.Printf("PubKey:   %s\n", authMgr.HexPubKey())
		return
	}

	log := logger.New()
	log.Info("Omninode v0.1.0 starting...")

	authMgr, err := auth.New(cfg)
	if err != nil {
		log.Error("auth init: %v", err)
		os.Exit(1)
	}

	apiServer := api.New(cfg, authMgr)
	tunnelMgr, err := tunnel.New(cfg, authMgr, apiServer)
	if err != nil {
		log.Error("tunnel init: %v", err)
		os.Exit(1)
	}

	mcpServer := mcp.New(cfg, apiServer)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Info("Shutting down...")
		cancel()
	}()

	// Run tunnel and MCP concurrently
	errCh := make(chan error, 2)
	go func() { errCh <- tunnelMgr.Run(ctx) }()
	go func() { errCh <- mcpServer.Run(ctx) }()

	<-ctx.Done()
	<-errCh
	log.Info("Omninode stopped.")
}
