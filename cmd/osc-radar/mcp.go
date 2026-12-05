package main

import (
	"context"
	"flag"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lathuthavarajah/osc-radar/internal/mcpserver"
)

// runMCP serves the reports as MCP tools over stdin and stdout until the
// client disconnects. Stdout belongs to the protocol, so anything else goes
// to stderr.
func runMCP(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	noCache := cacheFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	client := newSession(ctx, *noCache)
	defer client.close()
	return mcpserver.New(client.Client, version).Run(ctx, &mcp.StdioTransport{})
}
