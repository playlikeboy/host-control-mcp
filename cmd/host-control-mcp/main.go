package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/playlikeboy/host-control-mcp/internal/audit"
	"github.com/playlikeboy/host-control-mcp/internal/config"
	hostmcp "github.com/playlikeboy/host-control-mcp/internal/server"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "init" {
		path := "host-control.yaml"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		if err := config.WriteExample(path); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Wrote %s\n", path)
		return
	}

	flags := flag.NewFlagSet("host-control-mcp", flag.ExitOnError)
	configPath := flags.String("config", "host-control.yaml", "path to the YAML configuration file")
	transport := flags.String("transport", "", "override transport: stdio or http")
	showVersion := flags.Bool("version", false, "print version and exit")
	_ = flags.Parse(os.Args[1:])

	if *showVersion {
		fmt.Printf("host-control-mcp %s\n", version)
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if *transport != "" {
		cfg.Server.Transport = *transport
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	auditLog, err := audit.Open(cfg.Audit.Path)
	if err != nil {
		log.Fatalf("open audit log: %v", err)
	}
	defer auditLog.Close()

	mcpServer := hostmcp.New(cfg, auditLog)
	switch cfg.Server.Transport {
	case "stdio":
		if err := mcpServer.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("MCP server stopped: %v", err)
		}
	case "http":
		if err := serveHTTP(cfg, mcpServer); err != nil {
			log.Fatalf("HTTP server stopped: %v", err)
		}
	default:
		log.Fatalf("unsupported transport %q", cfg.Server.Transport)
	}
}

func serveHTTP(cfg config.Config, mcpServer *mcp.Server) error {
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return mcpServer },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)

	mux := http.NewServeMux()
	mux.Handle(cfg.Server.Endpoint, hostmcp.BearerAuth(cfg.Security.BearerToken, mcpHandler))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{
		Addr:              cfg.Server.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if cfg.Server.TLSCert != "" {
		return server.ListenAndServeTLS(cfg.Server.TLSCert, cfg.Server.TLSKey)
	}
	host, _, err := net.SplitHostPort(cfg.Server.ListenAddr)
	if err != nil {
		return fmt.Errorf("parse listen address: %w", err)
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("refusing non-loopback HTTP listener without TLS")
		}
	}
	return server.ListenAndServe()
}
