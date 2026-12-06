package recipes

import (
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
)

// MaxRecipeJSON is the largest recipe body the JSON store and the CLI accept.
const MaxRecipeJSON = 1 << 20

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func insertParsed(ex execer, p Parsed, sourceType string) (int64, error) {
	ingredients := p.Ingredients
	if ingredients == nil {
		ingredients = []Ingredient{}
	}
	instructions := p.Instructions
	if instructions == nil {
		instructions = []string{}
	}
	equipment := p.Equipment
	if equipment == nil {
		equipment = []string{}
	}
	notes := p.Notes
	if notes == nil {
		notes = []string{}
	}
	ib, err := json.Marshal(ingredients)
	if err != nil {
		return 0, err
	}
	sb, err := json.Marshal(instructions)
	if err != nil {
		return 0, err
	}
	eb, err := json.Marshal(equipment)
	if err != nil {
		return 0, err
	}
	nb, err := json.Marshal(notes)
	if err != nil {
		return 0, err
	}
	timing := p.TimingSource
	if timing == "" {
		timing = "unavailable"
	}
	res, err := ex.Exec(`INSERT INTO recipes (
		title, ingredients, instructions, source_type, original_language,
		prep_time_minutes, cook_time_minutes, total_time_minutes,
		timing_source, timing_notes, servings, equipment, notes
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Title, string(ib), string(sb), sourceType, nullableString(p.DetectedLanguage),
		nullableInt(p.PrepTimeMinutes), nullableInt(p.CookTimeMinutes), nullableInt(p.TotalTimeMinutes),
		timing, nullableString(p.TimingNotes), nullableString(p.Servings), string(eb), string(nb))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// StoreFormed inserts a parsed recipe as source_type text and links suggested tags.
// The row, the tag rows, and the links commit together. This is the stored
// result of a confirmed import: the recipe, its ingredients and steps, and its tags.
// It does not fetch a URL and it does not call OpenAI.
func StoreFormed(db *sql.DB, p Parsed) (Recipe, error) {
	tx, err := db.Begin()
	if err != nil {
		return Recipe{}, err
	}
	defer func() { _ = tx.Rollback() }()
	id, err := insertParsed(tx, p, "text")
	if err != nil {
		return Recipe{}, err
	}
	tagIDs, err := ensureTags(tx, p.SuggestedTags)
	if err != nil {
		return Recipe{}, err
	}
	for _, tagID := range tagIDs {
		if _, err := tx.Exec(`INSERT INTO recipe_tags (recipe_id, tag_id) VALUES (?, ?)`, id, tagID); err != nil {
			return Recipe{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Recipe{}, err
	}
	return Get(db, int(id))
}

func ensureTags(tx *sql.Tx, names []string) ([]int, error) {
	ids := []int{}
	seen := map[int]struct{}{}
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		var id int
		err := tx.QueryRow(`SELECT id FROM tags WHERE name = ? COLLATE NOCASE`, name).Scan(&id)
		if err == sql.ErrNoRows {
			res, err := tx.Exec(`INSERT INTO tags (name) VALUES (?)`, name)
			if err != nil {
				return nil, err
			}
			last, err := res.LastInsertId()
			if err != nil {
				return nil, err
			}
			id = int(last)
		} else if err != nil {
			return nil, err
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

// Search returns recipes whose title or body contains query, case-insensitive.
// An empty query lists every recipe. Order is title, then id.
// The body is ingredients, instructions, notes, equipment, servings, and timing notes.
// Tag names are not part of the body.
func Search(db *sql.DB, query string) ([]Recipe, error) {
	list, err := List(db, ListFilter{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Title != list[j].Title {
			return list[i].Title < list[j].Title
		}
		return list[i].ID < list[j].ID
	})
	query = strings.TrimSpace(query)
	if query == "" {
		return list, nil
	}
	needle := strings.ToLower(query)
	out := []Recipe{}
	for _, rec := range list {
		if strings.Contains(strings.ToLower(searchHaystack(rec)), needle) {
			out = append(out, rec)
		}
	}
	return out, nil
}

func searchHaystack(rec Recipe) string {
	var b strings.Builder
	b.WriteString(rec.Title)
	b.WriteByte('\n')
	for _, ing := range rec.Ingredients {
		b.WriteString(ing.amount)
		b.WriteByte('\n')
		b.WriteString(ing.unit)
		b.WriteByte('\n')
		b.WriteString(ing.item)
		b.WriteByte('\n')
	}
	for _, s := range rec.Instructions {
		b.WriteString(s)
		b.WriteByte('\n')
	}
	for _, s := range rec.Notes {
		b.WriteString(s)
		b.WriteByte('\n')
	}
	for _, s := range rec.Equipment {
		b.WriteString(s)
		b.WriteByte('\n')
	}
	if rec.Servings != nil {
		b.WriteString(*rec.Servings)
		b.WriteByte('\n')
	}
	if rec.TimingNotes != nil {
		b.WriteString(*rec.TimingNotes)
		b.WriteByte('\n')
	}
	return b.String()
}
