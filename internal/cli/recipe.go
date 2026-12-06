package cli

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/appdb"
	"github.com/hglattergotz/glance-go/internal/recipes"
)

func recipeGroupHelp() string {
	return `Usage:
  glance recipe <command>

Commands:
  search     Search recipes by title and body
  create     Store a recipe from JSON
  update     Apply a partial recipe update
  prompt     Print the recipe ingestion prompt

An agent turns a recipe page into JSON, then stores that JSON.
This does not fetch a URL and does not call OpenAI.
Do not send the page URL to POST /api/recipe/create-from-url.

Primary path: the data directory (default "data", or $GLANCE_DATA_DIR).
  glance recipe search [query]
  glance recipe create --file recipe.json
  glance recipe update ID --file patch.json
Pass --url http://127.0.0.1:3012 to create or update through a running server.
The server route for create is POST /api/recipe/json.

The ingestion prompt is printed by "glance recipe prompt".
The same instructions are served at GET /llms.txt.

Search
` + recipes.SearchHelpBody() + `
Create
` + recipes.RecipeShapeHelp() + `
Update
` + recipes.UpdateRulesHelp() + `
Run 'glance recipe <command> --help' for flags.
`
}

func parseRecipeFlags(name, dataDir string, args []string) (*invocation, error) {
	inv := &invocation{name: name, dataDir: dataDir}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if a == "-h" || a == "--help" {
			inv.help = true
			return inv, nil
		}
		key, val, ok, err := takeRecipeFlag(name, a, args, &i)
		if err != nil {
			return nil, err
		}
		if !ok {
			if strings.HasPrefix(a, "-") {
				return nil, usagef("%s: unknown flag %q\nRun 'glance %s --help' for usage.", name, a, name)
			}
			pos = append(pos, a)
			continue
		}
		switch key {
		case "data-dir":
			if val == "" {
				return nil, usagef("%s: --data-dir must not be empty", name)
			}
			inv.dataDir = val
		case "file":
			if name != "recipe create" && name != "recipe update" {
				return nil, usagef("%s: unknown flag %q\nRun 'glance %s --help' for usage.", name, "--file", name)
			}
			if val == "" {
				return nil, usagef("%s: --file must not be empty", name)
			}
			inv.file = val
		case "url":
			if name != "recipe create" && name != "recipe update" {
				return nil, usagef("%s: unknown flag %q\nRun 'glance %s --help' for usage.", name, "--url", name)
			}
			if strings.TrimSpace(val) == "" {
				return nil, usagef("%s: --url must not be empty", name)
			}
			inv.url = strings.TrimSpace(val)
		default:
			return nil, usagef("%s: unknown flag %q\nRun 'glance %s --help' for usage.", name, "--"+key, name)
		}
	}
	switch name {
	case "recipe search":
		inv.args = pos
	case "recipe prompt":
		if len(pos) > 0 {
			return nil, usagef("%s: unexpected argument %q\nRun 'glance %s --help' for usage.", name, pos[0], name)
		}
	case "recipe create":
		if len(pos) > 0 {
			return nil, usagef("%s: unexpected argument %q\nRun 'glance %s --help' for usage.", name, pos[0], name)
		}
	case "recipe update":
		if len(pos) == 0 {
			return nil, usagef("recipe update: recipe id is required\nRun 'glance recipe update --help' for usage.")
		}
		if len(pos) > 1 {
			return nil, usagef("recipe update: unexpected argument %q\nRun 'glance recipe update --help' for usage.", pos[1])
		}
		if _, err := strconv.Atoi(pos[0]); err != nil {
			return nil, usagef("recipe update: id must be an integer\nRun 'glance recipe update --help' for usage.")
		}
		inv.args = []string{pos[0]}
	}
	if inv.dataDir == "" {
		return nil, usagef("%s: --data-dir must not be empty", name)
	}
	return inv, nil
}

func takeRecipeFlag(name, a string, args []string, i *int) (key, val string, ok bool, err error) {
	if !strings.HasPrefix(a, "--") || a == "--" {
		return "", "", false, nil
	}
	body := strings.TrimPrefix(a, "--")
	key, val, hasVal := strings.Cut(body, "=")
	switch key {
	case "data-dir", "file", "url":
	default:
		return "", "", false, nil
	}
	if !hasVal {
		if *i+1 >= len(args) || args[*i+1] == "" || strings.HasPrefix(args[*i+1], "-") {
			return "", "", false, usagef("%s: --%s requires a value", name, key)
		}
		*i++
		val = args[*i]
	}
	return key, val, true, nil
}

func runRecipeSearch(inv *invocation, stdout io.Writer, getenv func(string) string) error {
	db, err := appdb.Open(databasePath(inv, getenv))
	if err != nil {
		return fmt.Errorf("recipe search: %w", err)
	}
	defer db.Close()
	list, err := recipes.Search(db, strings.Join(inv.args, " "))
	if err != nil {
		return fmt.Errorf("recipe search: %w", err)
	}
	for _, rec := range list {
		if err := writeJSONLine(stdout, searchHit(rec)); err != nil {
			return err
		}
	}
	return nil
}

type searchHitLine struct {
	ID    int            `json:"id"`
	Title string         `json:"title"`
	Tags  []searchHitTag `json:"tags"`
}

type searchHitTag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func searchHit(rec recipes.Recipe) searchHitLine {
	tags := make([]searchHitTag, 0, len(rec.Tags))
	for _, tag := range rec.Tags {
		tags = append(tags, searchHitTag{ID: tag.ID, Name: tag.Name})
	}
	return searchHitLine{ID: rec.ID, Title: rec.Title, Tags: tags}
}

func runRecipeCreate(inv *invocation, stdin io.Reader, stdout io.Writer, getenv func(string) string) error {
	data, err := readRecipeBody(inv, stdin)
	if err != nil {
		return fmt.Errorf("recipe create: %w", err)
	}
	if _, err := recipes.ParseFormed(string(data)); err != nil {
		return fmt.Errorf("recipe create: %s", err.Error())
	}
	var rec recipes.Recipe
	if inv.url != "" {
		endpoint, err := recipeEndpoint(inv.url, "/api/recipe/json")
		if err != nil {
			return fmt.Errorf("recipe create: %w", err)
		}
		rec, err = callRecipeAPI(http.MethodPost, endpoint, data)
		if err != nil {
			return fmt.Errorf("recipe create: %s", err.Error())
		}
	} else {
		parsed, err := recipes.ParseFormed(string(data))
		if err != nil {
			return fmt.Errorf("recipe create: %s", err.Error())
		}
		db, err := appdb.Open(databasePath(inv, getenv))
		if err != nil {
			return fmt.Errorf("recipe create: %w", err)
		}
		defer db.Close()
		rec, err = recipes.StoreFormed(db, parsed)
		if err != nil {
			return fmt.Errorf("recipe create: %w", err)
		}
	}
	return writeJSONLine(stdout, rec)
}

func runRecipeUpdate(inv *invocation, stdin io.Reader, stdout io.Writer, getenv func(string) string) error {
	id, err := strconv.Atoi(inv.args[0])
	if err != nil {
		return usagef("recipe update: id must be an integer\nRun 'glance recipe update --help' for usage.")
	}
	data, err := readRecipeBody(inv, stdin)
	if err != nil {
		return fmt.Errorf("recipe update: %w", err)
	}
	obj, err := decodeRecipeObject(data)
	if err != nil {
		return fmt.Errorf("recipe update: %s", err.Error())
	}
	if raw, ok := obj["tagIds"]; ok {
		if _, err := recipes.TagIDsFrom(raw); err != nil {
			return fmt.Errorf("recipe update: %s", err.Error())
		}
	}
	var rec recipes.Recipe
	if inv.url != "" {
		rec, err = updateRecipeRemote(inv.url, id, obj)
		if err != nil {
			return fmt.Errorf("recipe update: %s", err.Error())
		}
	} else {
		db, openErr := appdb.Open(databasePath(inv, getenv))
		if openErr != nil {
			return fmt.Errorf("recipe update: %w", openErr)
		}
		defer db.Close()
		rec, err = recipes.ApplyPartial(db, id, obj)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return errors.New("recipe update: Recipe not found")
			}
			return fmt.Errorf("recipe update: %w", err)
		}
	}
	return writeJSONLine(stdout, rec)
}

func updateRecipeRemote(base string, id int, obj map[string]any) (recipes.Recipe, error) {
	fields := map[string]any{}
	for k, v := range obj {
		if k == "tagIds" {
			continue
		}
		fields[k] = v
	}
	var rec recipes.Recipe
	if len(fields) > 0 {
		body, err := json.Marshal(fields)
		if err != nil {
			return recipes.Recipe{}, err
		}
		endpoint, err := recipeEndpoint(base, fmt.Sprintf("/api/recipe/%d", id))
		if err != nil {
			return recipes.Recipe{}, err
		}
		got, err := callRecipeAPI(http.MethodPut, endpoint, body)
		if err != nil {
			return recipes.Recipe{}, err
		}
		rec = got
	}
	if raw, ok := obj["tagIds"]; ok {
		body, err := json.Marshal(map[string]any{"tagIds": raw})
		if err != nil {
			return recipes.Recipe{}, err
		}
		endpoint, err := recipeEndpoint(base, fmt.Sprintf("/api/recipe/%d/tags", id))
		if err != nil {
			return recipes.Recipe{}, err
		}
		got, err := callRecipeAPI(http.MethodPut, endpoint, body)
		if err != nil {
			return recipes.Recipe{}, err
		}
		rec = got
	}
	if len(fields) == 0 {
		if _, ok := obj["tagIds"]; !ok {
			endpoint, err := recipeEndpoint(base, fmt.Sprintf("/api/recipe/%d", id))
			if err != nil {
				return recipes.Recipe{}, err
			}
			return callRecipeAPI(http.MethodGet, endpoint, nil)
		}
	}
	return rec, nil
}

func readRecipeBody(inv *invocation, stdin io.Reader) ([]byte, error) {
	var data []byte
	var err error
	if inv.file != "" {
		data, err = os.ReadFile(inv.file)
		if err != nil {
			return nil, err
		}
	} else {
		if stdin == nil {
			return nil, errors.New("recipe JSON is required")
		}
		data, err = io.ReadAll(io.LimitReader(stdin, recipes.MaxRecipeJSON+1))
		if err != nil {
			return nil, err
		}
	}
	if len(data) > recipes.MaxRecipeJSON {
		return nil, errors.New("recipe JSON must be at most 1MB")
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("recipe JSON is required")
	}
	return data, nil
}

func decodeRecipeObject(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("Invalid JSON: %s", err.Error())
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("Recipe must be a JSON object")
	}
	return obj, nil
}

func recipeEndpoint(base, endpoint string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("invalid server URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("server URL must be http or https")
	}
	ref, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	resolved := u.ResolveReference(ref)
	resolved.RawQuery = ""
	resolved.Fragment = ""
	return resolved.String(), nil
}

func callRecipeAPI(method, endpoint string, body []byte) (recipes.Recipe, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, endpoint, rdr)
	if err != nil {
		return recipes.Recipe{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return recipes.Recipe{}, err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return recipes.Recipe{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return recipes.Recipe{}, errors.New(apiErrorMessage(payload, resp.StatusCode))
	}
	var wrap struct {
		Recipe recipes.Recipe `json:"recipe"`
	}
	if err := json.Unmarshal(payload, &wrap); err != nil {
		return recipes.Recipe{}, errors.New("invalid server response")
	}
	return wrap.Recipe, nil
}

func apiErrorMessage(payload []byte, code int) string {
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(payload, &body) == nil && strings.TrimSpace(body.Message) != "" {
		return body.Message
	}
	return fmt.Sprintf("HTTP %d", code)
}

func writeJSONLine(w io.Writer, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}
