// Package cli is the glance command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/hglattergotz/glance-go/internal/health"
	"github.com/hglattergotz/glance-go/internal/server"
	"github.com/hglattergotz/glance-go/internal/version"
)

const (
	defaultDataDir = "data"
	defaultPort    = "3012"
)

// Main runs glance with args and returns the process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	return mainEnv(args, stdout, stderr, os.Getenv)
}

func mainEnv(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	if err := run(args, stdout, stderr, getenv); err != nil {
		var usage *UsageError
		if errors.As(err, &usage) {
			fmt.Fprintf(stderr, "glance: %s\n", usage.Error())
			return 2
		}
		fmt.Fprintf(stderr, "glance: %s\n", err.Error())
		return 1
	}
	return 0
}

// UsageError is a bad invocation. Main exits 2.
type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return &UsageError{msg: fmt.Sprintf(format, args...)}
}

// NotImplementedError is a command whose flags parse and whose work is later.
type NotImplementedError struct{ Command string }

func (e *NotImplementedError) Error() string {
	return e.Command + ": not implemented"
}

type command struct {
	name    string
	words   []string
	summary string
}

// commands is the operator surface. Keep this order in help text.
var commands = []command{
	{name: "serve", words: []string{"serve"}, summary: "Start the HTTP server"},
	{name: "healthcheck", words: []string{"healthcheck"}, summary: "Check GET /api/health returns status ok"},
	{name: "version", words: []string{"version"}, summary: "Print the build version"},
	{name: "backup", words: []string{"backup"}, summary: "Write an on-demand database backup"},
	{name: "restore", words: []string{"restore"}, summary: "Restore the database from a backup"},
	{name: "db check", words: []string{"db", "check"}, summary: "Check the SQLite database"},
	{name: "geocode retry", words: []string{"geocode", "retry"}, summary: "Retry pending photo geocodes"},
	{name: "thumbnails rebuild", words: []string{"thumbnails", "rebuild"}, summary: "Rebuild slideshow thumbnails"},
	{name: "config validate", words: []string{"config", "validate"}, summary: "Validate config.json"},
}

type invocation struct {
	name    string
	help    bool
	dataDir string
	addr    string
	url     string
	timeout time.Duration
	from    string
	limit   int
}

func run(args []string, stdout, stderr io.Writer, getenv func(string) string) error {
	inv, err := parse(args, getenv)
	if err != nil {
		return err
	}
	if inv.help {
		if inv.name == "" {
			fmt.Fprint(stdout, rootHelp())
		} else if isGroup(inv.name) {
			fmt.Fprint(stdout, groupHelp(inv.name))
		} else {
			fmt.Fprint(stdout, commandHelp(inv.name))
		}
		return nil
	}
	switch inv.name {
	case "serve":
		return runServe(inv, stderr)
	case "healthcheck":
		return runHealth(inv, stdout)
	case "version":
		fmt.Fprintf(stdout, "glance %s\n", version.String())
		return nil
	case "backup", "restore", "db check", "geocode retry", "thumbnails rebuild", "config validate":
		return &NotImplementedError{Command: inv.name}
	default:
		return usagef("unknown command %q\nRun 'glance --help' for the command list.", inv.name)
	}
}

func runServe(inv *invocation, stderr io.Writer) error {
	fmt.Fprintf(stderr, "glance serve: addr %s data-dir %s\n", inv.addr, inv.dataDir)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return server.Run(ctx, inv.addr, inv.dataDir)
}

func runHealth(inv *invocation, stdout io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), inv.timeout)
	defer cancel()
	if err := health.Probe(ctx, inv.url); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "ok")
	return nil
}

func parse(args []string, getenv func(string) string) (*invocation, error) {
	dataDir, help, rest, err := splitGlobal(args)
	if err != nil {
		return nil, err
	}
	if dataDir == "" {
		dataDir = strings.TrimSpace(getenv("GLANCE_DATA_DIR"))
	}
	if dataDir == "" {
		dataDir = defaultDataDir
	}
	if len(rest) == 0 {
		if help {
			return &invocation{help: true, dataDir: dataDir}, nil
		}
		return nil, usagef("a command is required\nRun 'glance --help' for the command list.")
	}
	if rest[0] == "help" {
		if len(rest) == 1 {
			return &invocation{help: true, dataDir: dataDir}, nil
		}
		return parse(append([]string{"--help"}, rest[1:]...), getenv)
	}
	name, groupHelp, cmdArgs, err := match(rest, help)
	if err != nil {
		return nil, err
	}
	if groupHelp || help {
		return &invocation{name: name, help: true, dataDir: dataDir}, nil
	}
	return parseFlags(name, dataDir, cmdArgs, getenv)
}

func splitGlobal(args []string) (dataDir string, help bool, rest []string, err error) {
	for len(args) > 0 {
		a := args[0]
		switch {
		case a == "--":
			return dataDir, help, args[1:], nil
		case a == "--help" || a == "-h":
			help = true
			args = args[1:]
		case a == "--data-dir" || strings.HasPrefix(a, "--data-dir="):
			var v string
			if a == "--data-dir" {
				if len(args) < 2 || strings.HasPrefix(args[1], "-") {
					return "", false, nil, usagef("--data-dir requires a value")
				}
				v = args[1]
				args = args[2:]
			} else {
				v = strings.TrimPrefix(a, "--data-dir=")
				args = args[1:]
			}
			if v == "" {
				return "", false, nil, usagef("--data-dir must not be empty")
			}
			dataDir = v
		case strings.HasPrefix(a, "-"):
			return "", false, nil, usagef("unknown flag %q\nFlags for a command go after the command name.\nRun 'glance --help' for usage.", a)
		default:
			return dataDir, help, args, nil
		}
	}
	return dataDir, help, nil, nil
}

func match(args []string, wantHelp bool) (name string, groupHelp bool, rest []string, err error) {
	word := args[0]
	var exact *command
	grouped := false
	for i := range commands {
		c := &commands[i]
		if c.words[0] != word {
			continue
		}
		if len(c.words) == 1 {
			exact = c
		} else {
			grouped = true
		}
	}
	if exact == nil && !grouped {
		return "", false, nil, usagef("unknown command %q\nRun 'glance --help' for the command list.", word)
	}
	if exact != nil {
		return exact.name, false, args[1:], nil
	}
	if len(args) == 1 || isHelp(args[1]) {
		if wantHelp || (len(args) > 1 && isHelp(args[1])) {
			return word, true, nil, nil
		}
		return "", false, nil, usagef("%s: subcommand required (%s)\nRun 'glance %s --help' for usage.", word, strings.Join(subcommands(word), ", "), word)
	}
	sub := args[1]
	for i := range commands {
		c := &commands[i]
		if len(c.words) == 2 && c.words[0] == word && c.words[1] == sub {
			return c.name, false, args[2:], nil
		}
	}
	return "", false, nil, usagef("unknown command %q\nRun 'glance %s --help' for usage.", word+" "+sub, word)
}

func subcommands(group string) []string {
	var out []string
	for _, c := range commands {
		if len(c.words) == 2 && c.words[0] == group {
			out = append(out, c.words[1])
		}
	}
	return out
}

func isGroup(name string) bool {
	for _, c := range commands {
		if c.name == name {
			return false
		}
	}
	return len(subcommands(name)) > 0
}

func isHelp(s string) bool {
	return s == "--help" || s == "-h"
}

func parseFlags(name, dataDir string, args []string, getenv func(string) string) (*invocation, error) {
	inv := &invocation{name: name, dataDir: dataDir}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	// failf calls Usage for a bad flag as well as for -h. Only ErrHelp is help.
	fs.Usage = func() {}
	fs.StringVar(&inv.dataDir, "data-dir", dataDir, "")
	switch name {
	case "serve":
		fs.StringVar(&inv.addr, "addr", defaultAddr(getenv), "")
	case "healthcheck":
		fs.StringVar(&inv.url, "url", defaultHealthURL(getenv), "")
		fs.DurationVar(&inv.timeout, "timeout", 5*time.Second, "")
	case "restore":
		fs.StringVar(&inv.from, "from", "", "")
	case "geocode retry":
		fs.IntVar(&inv.limit, "limit", 50, "")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			inv.help = true
			return inv, nil
		}
		return nil, usagef("%s: %s\nRun 'glance %s --help' for usage.", name, err.Error(), name)
	}
	if fs.NArg() > 0 {
		return nil, usagef("%s: unexpected argument %q\nRun 'glance %s --help' for usage.", name, fs.Arg(0), name)
	}
	if inv.dataDir == "" {
		return nil, usagef("%s: --data-dir must not be empty", name)
	}
	switch name {
	case "serve":
		if strings.TrimSpace(inv.addr) == "" {
			return nil, usagef("serve: --addr must not be empty")
		}
	case "healthcheck":
		if strings.TrimSpace(inv.url) == "" {
			return nil, usagef("healthcheck: --url must not be empty")
		}
		if inv.timeout <= 0 {
			return nil, usagef("healthcheck: --timeout must be > 0")
		}
	case "restore":
		if inv.from == "" {
			return nil, usagef("restore: --from is required\nRun 'glance restore --help' for usage.")
		}
	case "geocode retry":
		if inv.limit < 1 {
			return nil, usagef("geocode retry: --limit must be >= 1")
		}
	}
	return inv, nil
}

func defaultAddr(getenv func(string) string) string {
	if addr := strings.TrimSpace(getenv("GLANCE_ADDR")); addr != "" {
		return addr
	}
	host := strings.TrimSpace(getenv("HOST"))
	port := strings.TrimSpace(getenv("PORT"))
	if host == "" && port == "" {
		return "127.0.0.1:" + defaultPort
	}
	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = defaultPort
	}
	return net.JoinHostPort(host, port)
}

func defaultHealthURL(getenv func(string) string) string {
	port := strings.TrimSpace(getenv("PORT"))
	if port == "" {
		port = defaultPort
	}
	return "http://127.0.0.1:" + port + "/api/health"
}

func rootHelp() string {
	var b strings.Builder
	b.WriteString(`glance — wall display and management console

Usage:
  glance [--data-dir DIR] <command> [flags]

--data-dir is the data directory (config, database, photos, backups).
It may appear before the command or after it. The default is "data",
or $GLANCE_DATA_DIR when that is set.

Commands:
`)
	for _, c := range commands {
		fmt.Fprintf(&b, "  %-22s %s\n", c.name, c.summary)
	}
	b.WriteString(`
Run 'glance <command> --help' for flags.
db, geocode, thumbnails, and config take a subcommand
(for example 'glance db --help').

  glance serve --data-dir ./data
  glance healthcheck
`)
	return b.String()
}

func groupHelp(group string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Usage:\n  glance %s <command>\n\nCommands:\n", group)
	for _, c := range commands {
		if len(c.words) == 2 && c.words[0] == group {
			fmt.Fprintf(&b, "  %-12s %s\n", c.words[1], c.summary)
		}
	}
	fmt.Fprintf(&b, "\nRun 'glance %s <command> --help' for flags.\n", group)
	return b.String()
}

func commandHelp(name string) string {
	switch name {
	case "serve":
		return `Usage:
  glance serve [flags]

Start the HTTP server. It serves the embedded frontend at / and /manage
and answers GET /api/health.

The database is not opened yet. /api/health reports status ok so this
process can be probed; checks.database is not_implemented until SQLite lands.

--addr defaults to 127.0.0.1:3012. $GLANCE_ADDR wins when set; otherwise
$HOST and $PORT are used when either is set (unset host is 127.0.0.1,
unset port is 3012).

Flags:
  --addr ADDR      Listen address
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "healthcheck":
		return `Usage:
  glance healthcheck [flags]

GET /api/health and exit 0 only when the response is HTTP 200 and the
JSON status is "ok". Prints ok on success.

--url defaults to http://127.0.0.1:$PORT/api/health, and to port 3012
when PORT is unset. The probe does not read the data directory.

Flags:
  --url URL            Endpoint to probe
  --timeout DURATION   Request timeout (default 5s)
  --data-dir DIR       Accepted so every command takes the same global flag
  -h, --help           Show this help
`
	case "version":
		return `Usage:
  glance version [flags]

Print "glance <version>". A build may append the git commit.

Flags:
  --data-dir DIR   Accepted so every command takes the same global flag
  -h, --help       Show this help
`
	case "backup":
		return `Usage:
  glance backup [flags]

Write an on-demand SQLite backup to <data-dir>/backups/manual-<timestamp>.db.
That name sits outside the nightly prune pattern. Not implemented yet.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "restore":
		return `Usage:
  glance restore --from PATH [flags]

Restore <data-dir>/glance.db from --from. The WAL has to stay consistent,
and a restore must refuse to run while a server has the database open.
Not implemented yet.

Flags:
  --from PATH      Backup file to restore (required)
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "db check":
		return `Usage:
  glance db check [flags]

Open <data-dir>/glance.db and run an integrity check. Not implemented yet.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "geocode retry":
		return `Usage:
  glance geocode retry [flags]

Retry photos whose geocode_status is pending or failed and that have
coordinates. Not implemented yet.

Flags:
  --limit N        Maximum photos this run retries (default 50)
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "thumbnails rebuild":
		return `Usage:
  glance thumbnails rebuild [flags]

Rebuild JPEG thumbnails under <data-dir>/slideshow/.thumbnails/, keeping
each original filename. Not implemented yet.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "config validate":
		return `Usage:
  glance config validate [flags]

Read <data-dir>/config.json and report whether it parses. Not implemented yet.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	default:
		return fmt.Sprintf("no help for %q\n", name)
	}
}
