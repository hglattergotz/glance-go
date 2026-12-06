// Package cli is the glance command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/hglattergotz/glance-go/internal/appdb"
	"github.com/hglattergotz/glance-go/internal/backup"
	"github.com/hglattergotz/glance-go/internal/configstore"
	"github.com/hglattergotz/glance-go/internal/geocode"
	"github.com/hglattergotz/glance-go/internal/health"
	"github.com/hglattergotz/glance-go/internal/imageproc"
	"github.com/hglattergotz/glance-go/internal/jsonx"
	"github.com/hglattergotz/glance-go/internal/recipes"
	"github.com/hglattergotz/glance-go/internal/server"
	"github.com/hglattergotz/glance-go/internal/version"
)

const (
	defaultDataDir = "data"
	defaultPort    = "3012"
)

// Main runs glance with args and returns the process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	return mainEnv(args, os.Stdin, stdout, stderr, os.Getenv)
}

func mainEnv(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	if err := run(args, stdin, stdout, stderr, getenv); err != nil {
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
	{name: "recipe search", words: []string{"recipe", "search"}, summary: "Search recipes by title and body"},
	{name: "recipe create", words: []string{"recipe", "create"}, summary: "Store a recipe from JSON"},
	{name: "recipe update", words: []string{"recipe", "update"}, summary: "Apply a partial recipe update"},
	{name: "recipe prompt", words: []string{"recipe", "prompt"}, summary: "Print the recipe ingestion prompt"},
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
	file    string
	args    []string
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) error {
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
		return runHealth(inv, stdout, getenv)
	case "version":
		fmt.Fprintf(stdout, "glance %s\n", version.String())
		return nil
	case "backup":
		return runBackup(inv, stdout, getenv)
	case "restore":
		return runRestore(inv, stdout, getenv)
	case "db check":
		return runDBCheck(inv, stdout, getenv)
	case "geocode retry":
		return runGeocode(inv, stdout, getenv)
	case "config validate":
		return runConfigValidate(inv, stdout)
	case "thumbnails rebuild":
		return runThumbnails(inv, stdout)
	case "recipe search":
		return runRecipeSearch(inv, stdout, getenv)
	case "recipe create":
		return runRecipeCreate(inv, stdin, stdout, getenv)
	case "recipe update":
		return runRecipeUpdate(inv, stdin, stdout, getenv)
	case "recipe prompt":
		fmt.Fprintln(stdout, recipes.IngestionPrompt())
		return nil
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

func runHealth(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	ctx, cancel := context.WithTimeout(context.Background(), inv.timeout)
	defer cancel()
	if err := health.Probe(ctx, inv.url); err != nil {
		return err
	}
	path := databasePath(inv, getenv)
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(stdout, "ok")
			return nil
		}
		return fmt.Errorf("healthcheck: database: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("healthcheck: database: %s is a directory", path)
	}
	if err := appdb.PingFile(path); err != nil {
		return fmt.Errorf("healthcheck: database: %w", err)
	}
	fmt.Fprintln(stdout, "ok")
	return nil
}

func databasePath(inv *invocation, getenv func(string) string) string {
	if path := strings.TrimSpace(getenv("DATABASE_PATH")); path != "" {
		return path
	}
	return filepath.Join(inv.dataDir, "glance.db")
}

func runBackup(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	path := databasePath(inv, getenv)
	db, err := appdb.Open(path)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	defer db.Close()
	dir := filepath.Join(filepath.Dir(path), "backups")
	result := backup.Run(db, dir, time.Now().In(backup.Zone), backup.RetentionDays, true)
	if !result.Success {
		return fmt.Errorf("backup: %s", result.Error)
	}
	fmt.Fprintln(stdout, result.Path)
	return nil
}

func runRestore(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	if err := backup.Restore(inv.dataDir, databasePath(inv, getenv), inv.from); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "ok")
	return nil
}

func runDBCheck(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	path := databasePath(inv, getenv)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("db check: %w", err)
	}
	db, err := appdb.Open(path)
	if err != nil {
		return fmt.Errorf("db check: %w", err)
	}
	defer db.Close()
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		return fmt.Errorf("db check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("db check: %s", result)
	}
	fmt.Fprintln(stdout, "ok")
	return nil
}

func runGeocode(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	db, err := appdb.Open(databasePath(inv, getenv))
	if err != nil {
		return fmt.Errorf("geocode retry: %w", err)
	}
	defer db.Close()
	store := configstore.Open(filepath.Join(inv.dataDir, "config.json"), "")
	key := ""
	if cfg, err := store.Load(); err == nil {
		key, _ = cfg.Get("google").Get("apiKey").String()
	}
	stats := geocode.Retry(context.Background(), db, key, &http.Client{Timeout: 30 * time.Second}, inv.limit, 200*time.Millisecond)
	if stats.Skipped {
		fmt.Fprintln(stdout, "skipped")
		return nil
	}
	fmt.Fprintf(stdout, "processed %d succeeded %d failed %d\n", stats.Processed, stats.Succeeded, stats.Failed)
	return nil
}

func runThumbnails(inv *invocation, stdout io.Writer) error {
	res, err := imageproc.Rebuild(filepath.Join(inv.dataDir, "slideshow"))
	if err != nil {
		return fmt.Errorf("thumbnails rebuild: %w", err)
	}
	fmt.Fprintf(stdout, "created %d skipped %d\n", res.Created, res.Skipped)
	if len(res.Errors) > 0 {
		return fmt.Errorf("thumbnails rebuild: %s", strings.Join(res.Errors, "; "))
	}
	return nil
}

func runConfigValidate(inv *invocation, stdout io.Writer) error {
	path := filepath.Join(inv.dataDir, "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config validate: %w", err)
	}
	if _, err := jsonx.Parse(data); err != nil {
		return fmt.Errorf("config validate: %w", err)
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
	if strings.HasPrefix(name, "recipe ") {
		return parseRecipeFlags(name, dataDir, args)
	}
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
db, geocode, thumbnails, config, and recipe take a subcommand
(for example 'glance db --help').

  glance serve --data-dir ./data
  glance healthcheck
`)
	return b.String()
}

func groupHelp(group string) string {
	if group == "recipe" {
		return recipeGroupHelp()
	}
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
and the JSON API under /api.

The server opens glance.db, holds data/glance.lock, and runs the nightly
backup and the geocode retry job. GET /api/health runs SELECT 1.
checks.database is "ok" or the response is HTTP 503.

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
JSON status is "ok". When glance.db is present under the data directory
(or $DATABASE_PATH), the command also opens that file and runs SELECT 1.
Prints ok on success.

--url defaults to http://127.0.0.1:$PORT/api/health, and to port 3012
when PORT is unset.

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
That name sits outside the nightly prune pattern. The snapshot includes
rows that are still in the WAL. Prints the backup path.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "restore":
		return `Usage:
  glance restore --from PATH [flags]

Restore <data-dir>/glance.db from --from. Refuses while a server holds
glance.lock. Removes glance.db-wal and glance.db-shm so they cannot
replay onto the restored file.

Flags:
  --from PATH      Backup file to restore (required)
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "db check":
		return `Usage:
  glance db check [flags]

Open glance.db and run PRAGMA integrity_check. Prints ok when the
result is ok. $DATABASE_PATH overrides the file.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "geocode retry":
		return `Usage:
  glance geocode retry [flags]

Retry photos whose geocode_status is pending or failed and that have
coordinates. Prints skipped when google.apiKey is not set. A failed
lookup leaves the photo failed. ZERO_RESULTS is stored as success
with an empty place.

Flags:
  --limit N        Maximum photos this run retries (default 50)
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "thumbnails rebuild":
		return `Usage:
  glance thumbnails rebuild [flags]

Rebuild JPEG thumbnails under <data-dir>/slideshow/.thumbnails/, keeping
each original filename. A thumbnail that already exists is left in place.
Missing thumbnails are written as JPEG. Prints created N skipped N.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "config validate":
		return `Usage:
  glance config validate [flags]

Read <data-dir>/config.json and exit 0 when it is JSON. Prints ok.

Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "recipe search":
		return "Usage:\n  glance recipe search [query...]\n\n" + recipes.SearchHelpBody() + `
Flags:
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "recipe create":
		return `Usage:
  glance recipe create [flags]

Read one recipe JSON object from --file, or from stdin when --file is omitted, and store it.
This command does not fetch a URL and does not call OpenAI.

Primary path: write the recipe into <data-dir>/glance.db (default directory "data", or $GLANCE_DATA_DIR).
$DATABASE_PATH overrides the database file. Pass --url http://127.0.0.1:3012 to POST the same JSON to that server's /api/recipe/json instead.

The ingestion prompt is printed by "glance recipe prompt". Follow it when turning a page into this JSON.
Do not send the page URL to POST /api/recipe/create-from-url.

` + recipes.RecipeShapeHelp() + `
Flags:
  --file PATH      JSON file. Omit to read stdin.
  --url URL        Server origin, for example http://127.0.0.1:3012
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "recipe update":
		return `Usage:
  glance recipe update [flags] <id>

Apply a partial JSON object to one recipe. The JSON is read from --file, or from stdin when --file is omitted.

Primary path: write <data-dir>/glance.db (default directory "data", or $GLANCE_DATA_DIR).
$DATABASE_PATH overrides the database file. Pass --url http://127.0.0.1:3012 to send the same JSON to a running server.
Recipe fields go to PUT /api/recipe/<id>. tagIds goes to PUT /api/recipe/<id>/tags.
With --url those are two requests. tagIds is still one transaction.

` + recipes.UpdateRulesHelp() + `
Example:
  glance recipe update 4 --file patch.json

  {"title":"Buttermilk Pancakes","tagIds":[1,2]}

Flags:
  --file PATH      JSON file. Omit to read stdin.
  --url URL        Server origin, for example http://127.0.0.1:3012
  --data-dir DIR   Data directory (default "data", or $GLANCE_DATA_DIR)
  -h, --help       Show this help
`
	case "recipe prompt":
		return `Usage:
  glance recipe prompt [flags]

Print the recipe ingestion prompt. Follow that text when turning a page into the JSON that "glance recipe create" stores.
Do not send the page URL to Glance.

Flags:
  --data-dir DIR   Accepted so every command takes the same global flag
  -h, --help       Show this help
`
	default:
		return fmt.Sprintf("no help for %q\n", name)
	}
}
