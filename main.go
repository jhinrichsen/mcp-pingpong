package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version is set via ldflags during build
var Version = "dev"

type Config struct {
	protocol string
	server   string
	port     int
}

func (a Config) Address() string {
	return fmt.Sprintf("%s://%s:%d", a.protocol, a.server, a.port)
}

// Ping is the JSON schema for the ping tool input.
type Ping struct {
	Msg string `json:"msg,omitempty" jsonschema:"optional message to echo back"`
}

// Pong is the JSON schema for the ping tool output.
type Pong struct {
	Pong string `json:"pong" jsonschema:"pong reply or echoed message"`
	Time string `json:"time" jsonschema:"RFC3339 UTC timestamp on the server"`
}

// ping is a minimal MCP tool. If Msg is empty it returns "pong".
func ping(ctx context.Context, req *mcp.CallToolRequest, in Ping) (*mcp.CallToolResult, Pong, error) {
	pong := in.Msg
	if pong == "" {
		pong = "pong"
	}
	return nil, Pong{Pong: pong, Time: time.Now().UTC().Format(time.RFC3339)}, nil
}

func main() {
	const (
		name        = "mcp-pingpong"
		URLBasePath = "/mcp"
	)

	var cfg Config
	var showVersion bool
	flag.StringVar(&cfg.protocol, "protocol", "http", "which protocol")
	flag.StringVar(&cfg.server, "server", "localhost", "listen server")
	flag.IntVar(&cfg.port, "port", 8081, "listen port")
	flag.BoolVar(&showVersion, "version", false, "show version and exit")
	flag.Parse()

	if showVersion {
		fmt.Println(Version)
		return
	}

	impl := &mcp.Implementation{Name: name, Version: Version}
	server := mcp.NewServer(impl, nil)

	// Register the ping tool with typed input/output schemas.
	mcp.AddTool(server, &mcp.Tool{
		Name:        "ping",
		Description: "Simple ping that echoes an optional message and returns a timestamp",
	}, ping)

	// Build the Streamable HTTP handler. We purposely do NOT register SSE.
	base := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server { return server }, nil)

	// Wrap to explicitly refuse SSE-style GETs per spec (405), so this server is
	// strictly Streamable HTTP (POST for messages; optional GET is disabled).
	strict := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Allow", http.MethodPost)
			w.WriteHeader(http.StatusMethodNotAllowed) // 405
			_, _ = w.Write([]byte("SSE not supported on purpose. Use Streamable HTTP (POST)."))
			return
		}
		base.ServeHTTP(w, r)
	})

	mux := http.NewServeMux()
	// The MCP Streamable HTTP endpoint. Most agents expect root or /mcp; choose one.
	mux.Handle(URLBasePath, strict)
	mux.Handle("/", strict) // convenience: allow root as well

	log.Printf("%s up on endpoint %s%s", name, cfg.Address(), URLBasePath)
	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", cfg.server, cfg.port), mux); err != nil {
		log.Fatal(err)
	}
}
