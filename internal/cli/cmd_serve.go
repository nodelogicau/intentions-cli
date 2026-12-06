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

	"github.com/nodelogicau/intentions-cli/internal/api"
	imcp "github.com/nodelogicau/intentions-cli/internal/mcp"
	"github.com/nodelogicau/intentions-cli/internal/serve"
	"github.com/nodelogicau/intentions-cli/internal/store"
)

// EnvHTTPToken carries the bearer token for serve --http. It is never a flag
// value, which would show in process listings.
const EnvHTTPToken = "INTENTIONS_HTTP_TOKEN"

func (a *app) serveCmd() *cobra.Command {
	var useMCP, useAPI, noElicit bool
	var httpAddr, tokenFile string
	var author, harness, model string
	cmd := &cobra.Command{
		Use:   "serve [--mcp] [--api] [--workspace <dir>] [--author] [--harness] [--model] [--http <addr>] [--http-token-file <path>] [--no-elicit]",
		Short: "Serve this workspace to an MCP client over stdio or HTTP, and read-only REST views",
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

With --api (which needs --http) the same listener also serves read-only REST
views under /api/v1/ — intentions, desires, availability, commitments,
unresolved, flags, bounds, validation and status — each the result of the
matching read-only tool, as plain GET resources for a client that needs no
model. GET /api/v1/openapi.json describes them. --api works with or without
--mcp; together they share one workspace and one write lock. The token
guards /api/ as it guards /mcp. This REST API is an intentions-cli extension,
not part of the Intentions Format specification.

GET /healthz answers {"status":"ok","version":...} without the token, for
readiness probes; every other path is 404. A session whose client sends no
name gets source.harness "http", so a remote caller is never taken for the
person. On SIGTERM or SIGINT the server stops accepting connections, lets
calls in flight finish for up to 30 s, and exits 0.

A terminus is the person's word, and no call from a client firms it. When a
client declares the MCP elicitation capability, intention_firm on a tentative
terminus asks the person directly, in the client's own form, and writes the
firm as the person's act, attributed to the server's author (--author,
$INTENTIONS_AUTHOR, then intentions.yaml), never the call's. --no-elicit turns
this off, so a terminus is firmed only in the CLI.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			useHTTP := cmd.Flags().Changed("http")
			if !useMCP && !useAPI {
				return usageErr("serve needs --mcp or --api")
			}
			if useAPI && !useHTTP {
				return usageErr("--api needs --http")
			}
			if !useHTTP && cmd.Flags().Changed("http-token-file") {
				return usageErr("--http-token-file needs --http")
			}
			var token string
			if useHTTP {
				var err error
				if token, err = httpToken(tokenFile); err != nil {
					return err
				}
				loop, err := serve.IsLoopback(httpAddr)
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
			srv := imcp.New(imcp.Options{Workspace: ws, Version: version, Author: author, Harness: harness, Model: model, Remote: useHTTP, NoElicit: noElicit})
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
			opts := serve.Options{Version: version, Token: token}
			var paths []string
			if useMCP {
				opts.MCP = srv.StreamableHandler(token)
				paths = append(paths, "/mcp")
			}
			if useAPI {
				opts.API = api.Handler(srv.CallRead, version)
				paths = append(paths, "/api/v1/")
			}
			auth := "token required"
			if token == "" {
				auth = "no token (loopback only)"
			}
			at := make([]string, len(paths))
			for i, p := range paths {
				at[i] = ln.Addr().String() + p
			}
			fmt.Fprintf(os.Stderr, "intentions %s serving %s over http at %s, %s (found by %s)\n", version, res.Root, strings.Join(at, " and "), auth, res.FoundBy)
			return serve.Run(ctx, ln, opts)
		}),
	}
	cmd.Flags().BoolVar(&useMCP, "mcp", false, "speak MCP")
	cmd.Flags().BoolVar(&useAPI, "api", false, "serve the read-only REST views under /api/v1/ (needs --http)")
	cmd.Flags().StringVar(&httpAddr, "http", "", "speak Streamable HTTP at host:port instead of stdio")
	cmd.Flags().StringVar(&tokenFile, "http-token-file", "", "file holding the bearer token (else $"+EnvHTTPToken+")")
	cmd.Flags().StringVar(&author, "author", "", "default source.author (else $INTENTIONS_AUTHOR, then intentions.yaml)")
	cmd.Flags().StringVar(&harness, "harness", "", "default source.harness (else $INTENTIONS_HARNESS, intentions.yaml, then the client's name)")
	cmd.Flags().StringVar(&model, "model", "", "default source.model")
	cmd.Flags().BoolVar(&noElicit, "no-elicit", false, "never ask the person through the client to firm a terminus; firm termini only in the CLI")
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
