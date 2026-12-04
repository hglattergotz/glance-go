// Package recipes stores recipes and tags.
// Tag names that contain commas stay intact: they are loaded by a second
// query, not by splitting a GROUP_CONCAT string.
// Replacing a recipe's tags is one transaction, so a failed insert
// cannot leave the recipe with no tags.
package recipes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// Tag is one row in tags. Recipe payloads omit the recipe count.
type Tag struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

// TagCount is a tag plus how many recipes use it.
type TagCount struct {
	Tag
	RecipeCount int `json:"recipeCount"`
}

// Ingredient is one line of a recipe.
type Ingredient struct {
	amount string
	unit   string
	item   string
}

// MarshalJSON keeps amount, unit, and item even when empty.
func (i Ingredient) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Amount string `json:"amount"`
		Unit   string `json:"unit"`
		Item   string `json:"item"`
	}{i.amount, i.unit, i.item})
}

// NewIngredient builds an ingredient line.
func NewIngredient(amount, unit, item string) Ingredient {
	return Ingredient{amount: amount, unit: unit, item: item}
}

// Recipe is the API shape of one recipe.
type Recipe struct {
	ID               int          `json:"id"`
	Title            string       `json:"title"`
	Ingredients      []Ingredient `json:"ingredients"`
	Instructions     []string     `json:"instructions"`
	SourceType       string       `json:"sourceType"`
	OriginalLanguage *string      `json:"originalLanguage"`
	PrepTimeMinutes  *int         `json:"prepTimeMinutes"`
	CookTimeMinutes  *int         `json:"cookTimeMinutes"`
	TotalTimeMinutes *int         `json:"totalTimeMinutes"`
	TimingSource     *string      `json:"timingSource"`
	TimingNotes      *string      `json:"timingNotes"`
	Servings         *string      `json:"servings"`
	Equipment        []string     `json:"equipment"`
	Notes            []string     `json:"notes"`
	Tags             []Tag        `json:"tags"`
	CreatedAt        string       `json:"createdAt"`
	UpdatedAt        string       `json:"updatedAt"`
}

// ListFilter is the query string of GET /api/recipe.
// Tags are ids, and a recipe must have every one of them.
type ListFilter struct {
	Letter  string
	TagIDs  []int
	MaxTime *int
	MinTime *int
}

// List returns recipes sorted by title, with tags attached per recipe.
func List(db *sql.DB, f ListFilter) ([]Recipe, error) {
	args := []any{}
	where := []string{"1=1"}
	if f.Letter != "" {
		where = append(where, `UPPER(SUBSTR(r.title, 1, 1)) = ?`)
		args = append(args, strings.ToUpper(f.Letter))
	}
	if f.MaxTime != nil {
		where = append(where, `r.total_time_minutes IS NOT NULL AND r.total_time_minutes <= ?`)
		args = append(args, *f.MaxTime)
	}
	if f.MinTime != nil {
		where = append(where, `r.total_time_minutes IS NOT NULL AND r.total_time_minutes >= ?`)
		args = append(args, *f.MinTime)
	}
	q := `SELECT r.id, r.title, r.ingredients, r.instructions, r.source_type, r.original_language,
		r.prep_time_minutes, r.cook_time_minutes, r.total_time_minutes, r.timing_source, r.timing_notes,
		r.servings, r.equipment, r.notes, r.created_at, r.updated_at
		FROM recipes r WHERE ` + strings.Join(where, " AND ")
	if len(f.TagIDs) > 0 {
		holders := make([]string, len(f.TagIDs))
		for i, id := range f.TagIDs {
			holders[i] = "?"
			args = append(args, id)
		}
		q += fmt.Sprintf(` AND r.id IN (
			SELECT recipe_id FROM recipe_tags
			WHERE tag_id IN (%s)
			GROUP BY recipe_id
			HAVING COUNT(DISTINCT tag_id) = %d
		)`, strings.Join(holders, ","), len(f.TagIDs))
	}
	q += ` ORDER BY r.title ASC`
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Recipe
	for rows.Next() {
		rec, err := scanRecipe(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := attachTags(db, out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []Recipe{}
	}
	return out, nil
}

// Get returns one recipe, or sql.ErrNoRows.
func Get(db *sql.DB, id int) (Recipe, error) {
	row := db.QueryRow(`SELECT r.id, r.title, r.ingredients, r.instructions, r.source_type, r.original_language,
		r.prep_time_minutes, r.cook_time_minutes, r.total_time_minutes, r.timing_source, r.timing_notes,
		r.servings, r.equipment, r.notes, r.created_at, r.updated_at
		FROM recipes r WHERE r.id = ?`, id)
	rec, err := scanRecipe(row)
	if err != nil {
		return Recipe{}, err
	}
	list := []Recipe{rec}
	if err := attachTags(db, list); err != nil {
		return Recipe{}, err
	}
	return list[0], nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRecipe(s scanner) (Recipe, error) {
	var rec Recipe
	var ingredients, instructions string
	var equipment, notes sql.NullString
	var lang, timingSource, timingNotes, servings sql.NullString
	var prep, cook, total sql.NullInt64
	err := s.Scan(
		&rec.ID, &rec.Title, &ingredients, &instructions, &rec.SourceType, &lang,
		&prep, &cook, &total, &timingSource, &timingNotes, &servings,
		&equipment, &notes, &rec.CreatedAt, &rec.UpdatedAt,
	)
	if err != nil {
		return Recipe{}, err
	}
	rec.Ingredients = decodeIngredients(ingredients)
	rec.Instructions = decodeStrings(instructions)
	rec.Equipment = decodeStrings(equipment.String)
	rec.Notes = decodeStrings(notes.String)
	rec.OriginalLanguage = nullString(lang)
	rec.TimingSource = nullString(timingSource)
	rec.TimingNotes = nullString(timingNotes)
	rec.Servings = nullString(servings)
	rec.PrepTimeMinutes = nullInt(prep)
	rec.CookTimeMinutes = nullInt(cook)
	rec.TotalTimeMinutes = nullInt(total)
	rec.Tags = []Tag{}
	return rec, nil
}

func nullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func nullInt(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

func decodeStrings(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func decodeIngredients(raw string) []Ingredient {
	if strings.TrimSpace(raw) == "" {
		return []Ingredient{}
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return []Ingredient{}
	}
	out := make([]Ingredient, 0, len(rows))
	for _, row := range rows {
		out = append(out, NewIngredient(asString(row["amount"]), asString(row["unit"]), asString(row["item"])))
	}
	return out
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}

func attachTags(db *sql.DB, list []Recipe) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]any, len(list))
	holders := make([]string, len(list))
	index := map[int]int{}
	for i, rec := range list {
		ids[i] = rec.ID
		holders[i] = "?"
		index[rec.ID] = i
		list[i].Tags = []Tag{}
	}
	q := `SELECT rt.recipe_id, t.id, t.name, t.created_at
		FROM recipe_tags rt JOIN tags t ON t.id = rt.tag_id
		WHERE rt.recipe_id IN (` + strings.Join(holders, ",") + `)
		ORDER BY t.name ASC`
	rows, err := db.Query(q, ids...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var recipeID int
		var tag Tag
		if err := rows.Scan(&recipeID, &tag.ID, &tag.Name, &tag.CreatedAt); err != nil {
			return err
		}
		if i, ok := index[recipeID]; ok {
			list[i].Tags = append(list[i].Tags, tag)
		}
	}
	return rows.Err()
}

// SetTags replaces a recipe's tags in one transaction and bumps updated_at.
func SetTags(db *sql.DB, recipeID int, tagIDs []int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM recipe_tags WHERE recipe_id = ?`, recipeID); err != nil {
		return err
	}
	for _, id := range tagIDs {
		if _, err := tx.Exec(`INSERT INTO recipe_tags (recipe_id, tag_id) VALUES (?, ?)`, recipeID, id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE recipes SET updated_at = datetime('now') WHERE id = ?`, recipeID); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateFields is a partial recipe update from PUT /api/recipe/:id.
type UpdateFields struct {
	Title        *string
	Ingredients  *[]Ingredient
	Instructions *[]string
	Language     *string
	LanguageSet  bool
	Prep         *int
	PrepSet      bool
	Cook         *int
	CookSet      bool
	Total        *int
	TotalSet     bool
	TimingNotes  *string
	TimingSet    bool
	Servings     *string
	ServingsSet  bool
	Equipment    *[]string
	Notes        *[]string
	AnyTiming    bool
}

// Update applies a partial update. Any timing key forces timing_source to manual.
func Update(db *sql.DB, id int, f UpdateFields) error {
	sets := []string{}
	args := []any{}
	if f.Title != nil {
		sets = append(sets, `title = ?`)
		args = append(args, *f.Title)
	}
	if f.Ingredients != nil {
		b, err := json.Marshal(*f.Ingredients)
		if err != nil {
			return err
		}
		sets = append(sets, `ingredients = ?`)
		args = append(args, string(b))
	}
	if f.Instructions != nil {
		b, err := json.Marshal(*f.Instructions)
		if err != nil {
			return err
		}
		sets = append(sets, `instructions = ?`)
		args = append(args, string(b))
	}
	if f.LanguageSet {
		sets = append(sets, `original_language = ?`)
		args = append(args, nullableString(f.Language))
	}
	if f.PrepSet {
		sets = append(sets, `prep_time_minutes = ?`)
		args = append(args, nullableInt(f.Prep))
	}
	if f.CookSet {
		sets = append(sets, `cook_time_minutes = ?`)
		args = append(args, nullableInt(f.Cook))
	}
	if f.TotalSet {
		sets = append(sets, `total_time_minutes = ?`)
		args = append(args, nullableInt(f.Total))
	}
	if f.TimingSet {
		sets = append(sets, `timing_notes = ?`)
		args = append(args, nullableString(f.TimingNotes))
	}
	if f.ServingsSet {
		sets = append(sets, `servings = ?`)
		args = append(args, nullableString(f.Servings))
	}
	if f.Equipment != nil {
		b, err := json.Marshal(*f.Equipment)
		if err != nil {
			return err
		}
		sets = append(sets, `equipment = ?`)
		args = append(args, string(b))
	}
	if f.Notes != nil {
		b, err := json.Marshal(*f.Notes)
		if err != nil {
			return err
		}
		sets = append(sets, `notes = ?`)
		args = append(args, string(b))
	}
	if f.AnyTiming {
		sets = append(sets, `timing_source = 'manual'`)
	}
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, `updated_at = datetime('now')`)
	args = append(args, id)
	res, err := db.Exec(`UPDATE recipes SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func nullableString(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func nullableInt(n *int) any {
	if n == nil {
		return nil
	}
	return *n
}

// Delete removes a recipe. Tags links go with it.
func Delete(db *sql.DB, id int) error {
	res, err := db.Exec(`DELETE FROM recipes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ListTags returns every tag with a recipe count, sorted by name.
func ListTags(db *sql.DB) ([]TagCount, error) {
	rows, err := db.Query(`SELECT t.id, t.name, t.created_at, COUNT(rt.recipe_id)
		FROM tags t LEFT JOIN recipe_tags rt ON t.id = rt.tag_id
		GROUP BY t.id ORDER BY t.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TagCount
	for rows.Next() {
		var t TagCount
		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.RecipeCount); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if out == nil {
		out = []TagCount{}
	}
	return out, rows.Err()
}

// FindTag returns one tag, or sql.ErrNoRows.
func FindTag(db *sql.DB, id int) (TagCount, error) {
	var t TagCount
	err := db.QueryRow(`SELECT t.id, t.name, t.created_at, COUNT(rt.recipe_id)
		FROM tags t LEFT JOIN recipe_tags rt ON t.id = rt.tag_id
		WHERE t.id = ? GROUP BY t.id`, id).Scan(&t.ID, &t.Name, &t.CreatedAt, &t.RecipeCount)
	return t, err
}

// AvailableLetters returns distinct upper-cased first characters, including digits.
func AvailableLetters(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT DISTINCT UPPER(SUBSTR(title, 1, 1)) AS letter FROM recipes ORDER BY letter ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var letter string
		if err := rows.Scan(&letter); err != nil {
			return nil, err
		}
		out = append(out, letter)
	}
	if out == nil {
		out = []string{}
	}
	return out, rows.Err()
}

// FindTagByName looks up a tag without regard to case.
func FindTagByName(db *sql.DB, name string) (Tag, error) {
	var t Tag
	err := db.QueryRow(`SELECT id, name, created_at FROM tags WHERE name = ? COLLATE NOCASE`, name).Scan(&t.ID, &t.Name, &t.CreatedAt)
	return t, err
}

// CreateTag inserts a lower-case name. An existing case-insensitive match is returned as created=false.
func CreateTag(db *sql.DB, name string) (Tag, bool, error) {
	var existing Tag
	err := db.QueryRow(`SELECT id, name, created_at FROM tags WHERE name = ? COLLATE NOCASE`, name).Scan(&existing.ID, &existing.Name, &existing.CreatedAt)
	if err == nil {
		return existing, false, nil
	}
	if err != sql.ErrNoRows {
		return Tag{}, false, err
	}
	stored := strings.ToLower(name)
	res, err := db.Exec(`INSERT INTO tags (name) VALUES (?)`, stored)
	if err != nil {
		return Tag{}, false, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Tag{}, false, err
	}
	tag, err := tagByID(db, int(id))
	return tag, true, err
}

func tagByID(db *sql.DB, id int) (Tag, error) {
	var t Tag
	err := db.QueryRow(`SELECT id, name, created_at FROM tags WHERE id = ?`, id).Scan(&t.ID, &t.Name, &t.CreatedAt)
	return t, err
}

// RenameTag changes a tag name. The caller has already validated it.
func RenameTag(db *sql.DB, id int, name string) (Tag, error) {
	res, err := db.Exec(`UPDATE tags SET name = ? WHERE id = ?`, name, id)
	if err != nil {
		return Tag{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Tag{}, err
	}
	if n == 0 {
		return Tag{}, sql.ErrNoRows
	}
	return tagByID(db, id)
}

// TagInUse counts recipes that use a tag.
func TagInUse(db *sql.DB, id int) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM recipe_tags WHERE tag_id = ?`, id).Scan(&n)
	return n, err
}

// DeleteTag removes a tag and its links.
func DeleteTag(db *sql.DB, id int) error {
	res, err := db.Exec(`DELETE FROM tags WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Exists reports whether a recipe id is present.
func Exists(db *sql.DB, id int) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM recipes WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

// Insert is used by tests and by a later import path.
func Insert(db *sql.DB, title, sourceType string, ingredients []Ingredient, instructions, equipment, notes []string, tags []int) (int, error) {
	if ingredients == nil {
		ingredients = []Ingredient{}
	}
	if instructions == nil {
		instructions = []string{}
	}
	if equipment == nil {
		equipment = []string{}
	}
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
	res, err := db.Exec(`INSERT INTO recipes (title, ingredients, instructions, source_type, equipment, notes)
		VALUES (?, ?, ?, ?, ?, ?)`,
		title, string(ib), string(sb), sourceType, string(eb), string(nb))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if len(tags) > 0 {
		if err := SetTags(db, int(id), tags); err != nil {
			return 0, err
		}
	}
	return int(id), nil
}

// CreateImported stores a parsed recipe, including equipment and notes.
// sourceType is image, text, or url. Suggested tags are not linked.
func CreateImported(db *sql.DB, p Parsed, sourceType string) (Recipe, error) {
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
		return Recipe{}, err
	}
	sb, err := json.Marshal(instructions)
	if err != nil {
		return Recipe{}, err
	}
	eb, err := json.Marshal(equipment)
	if err != nil {
		return Recipe{}, err
	}
	nb, err := json.Marshal(notes)
	if err != nil {
		return Recipe{}, err
	}
	timing := p.TimingSource
	if timing == "" {
		timing = "unavailable"
	}
	res, err := db.Exec(`INSERT INTO recipes (
		title, ingredients, instructions, source_type, original_language,
		prep_time_minutes, cook_time_minutes, total_time_minutes,
		timing_source, timing_notes, servings, equipment, notes
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Title, string(ib), string(sb), sourceType, nullableString(p.DetectedLanguage),
		nullableInt(p.PrepTimeMinutes), nullableInt(p.CookTimeMinutes), nullableInt(p.TotalTimeMinutes),
		timing, nullableString(p.TimingNotes), nullableString(p.Servings), string(eb), string(nb))
	if err != nil {
		return Recipe{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Recipe{}, err
	}
	return Get(db, int(id))
}
