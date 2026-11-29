package cli

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	imcp "github.com/nodelogicau/intentions-cli/internal/mcp"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

// EnvHTTPToken carries the bearer token for serve --http. It is never a flag
// value, which would show in process listings.
const EnvHTTPToken = "INTENTIONS_HTTP_TOKEN"

func (a *app) serveCmd() *cobra.Command {
	var useMCP bool
	var httpAddr, tokenFile string
	var author, harness, model string
	cmd := &cobra.Command{
		Use:   "serve --mcp [--workspace <dir>] [--author] [--harness] [--model] [--http <addr>] [--http-token-file <path>]",
		Short: "Serve this workspace to an MCP client over stdio or HTTP",
		Long: `Runs a Model Context Protocol server bound to one workspace, resolved as every
verb does (--workspace, $INTENTIONS_WORKSPACE, then intentions.yaml or a
.intentions pointer from the working directory). One tool per CLI operation;
results equal the CLI's --json output. Stdout carries only the protocol;
diagnostics go to stderr. A second workspace is a second server entry in your
client.

Without --http the server speaks stdio. With --http <host:port> it speaks MCP
Streamable HTTP at /mcp instead, and writes nothing to stdout; a bare :port
listens on every interface. Every session shares the one workspace and its
write lock.

HTTP requests to /mcp need "Authorization: Bearer <token>". The token is the
trimmed contents of --http-token-file, else $` + EnvHTTPToken + `; it is never a
flag value. With no token the server listens only on 127.0.0.1, ::1 or
localhost, and refuses any other address. TLS is left to a proxy or platform
in front of the server.

GET /healthz answers {"status":"ok","version":...} without the token, for
readiness probes; every other path is 404. A session whose client sends no
name gets source.harness "http", so a remote caller is never taken for the
person. On SIGTERM or SIGINT the server stops accepting connections, lets
calls in flight finish for up to 30 s, and exits 0.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			if !useMCP {
				return usageErr("serve requires --mcp")
			}
			useHTTP := cmd.Flags().Changed("http")
			if !useHTTP && cmd.Flags().Changed("http-token-file") {
				return usageErr("--http-token-file needs --http")
			}
			var token string
			if useHTTP {
				var err error
				if token, err = httpToken(tokenFile); err != nil {
					return err
				}
				loop, err := imcp.IsLoopback(httpAddr)
				if err != nil {
					return usageErr("--http %q: want host:port (%v)", httpAddr, err)
				}
				if token == "" && !loop {
					return usageErr("--http %s: a token is required off loopback; set %s or pass --http-token-file, or listen on 127.0.0.1", httpAddr, EnvHTTPToken)
				}
			}
			ws, res, err := store.Discover(imcp.Clean(a.workspace))
			if err != nil {
				return err
			}
			srv := imcp.New(imcp.Options{Workspace: ws, Version: version, Author: author, Harness: harness, Model: model, Remote: useHTTP})
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if !useHTTP {
				_, _ = os.Stderr.WriteString("intentions " + version + " serving " + res.Root + " over stdio (found by " + res.FoundBy + ")\n")
				return srv.Run(ctx, &sdk.StdioTransport{})
			}
			ln, err := net.Listen("tcp", httpAddr)
			if err != nil {
				return err
			}
			auth := "token required"
			if token == "" {
				auth = "no token (loopback only)"
			}
			fmt.Fprintf(os.Stderr, "intentions %s serving %s over http at %s/mcp, %s (found by %s)\n", version, res.Root, ln.Addr(), auth, res.FoundBy)
			return srv.RunHTTP(ctx, ln, token)
		}),
	}
	cmd.Flags().BoolVar(&useMCP, "mcp", false, "speak MCP (required)")
	cmd.Flags().StringVar(&httpAddr, "http", "", "speak Streamable HTTP at host:port instead of stdio")
	cmd.Flags().StringVar(&tokenFile, "http-token-file", "", "file holding the bearer token (else $"+EnvHTTPToken+")")
	cmd.Flags().StringVar(&author, "author", "", "default source.author (else $INTENTIONS_AUTHOR, then intentions.yaml)")
	cmd.Flags().StringVar(&harness, "harness", "", "default source.harness (else $INTENTIONS_HARNESS, intentions.yaml, then the client's name)")
	cmd.Flags().StringVar(&model, "model", "", "default source.model")
	return cmd
}

// httpToken is the trimmed contents of file when one is named, else
// $INTENTIONS_HTTP_TOKEN. An empty token counts as none; a named file wins
// even when empty, so the environment is not consulted.
func httpToken(file string) (string, error) {
	if file == "" {
		return strings.TrimSpace(os.Getenv(EnvHTTPToken)), nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", usageErr("--http-token-file: %v", err)
	}
	return strings.TrimSpace(string(b)), nil
}
