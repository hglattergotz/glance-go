package recipes

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPortedParserProperties carries the 18 recipeParser property cases.
// Each loop is seeded. The cases are the same rules as the fast-check suite.
func TestPortedParserProperties(t *testing.T) {
	r := rng{s: 20}

	t.Run("for any valid equipment array in response, normalizer preserves all non-empty items", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := r.recipeBody()
			want := keepTrimmed(asStrings(body["equipment"]))
			got := mustParse(t, body)
			if !sameStrings(got.Equipment, want) {
				t.Fatalf("%#v want %#v", got.Equipment, want)
			}
		}
	})
	t.Run("for any response without equipment field, normalizer returns empty array", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := baseBody(r.text(40))
			got := mustParse(t, body)
			if len(got.Equipment) != 0 {
				t.Fatal(got.Equipment)
			}
		}
	})
	t.Run("for any response with null/undefined equipment, normalizer returns empty array", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := baseBody(r.text(40))
			if i%2 == 0 {
				body["equipment"] = nil
			}
			got := mustParse(t, body)
			if len(got.Equipment) != 0 {
				t.Fatal(got.Equipment)
			}
		}
	})
	t.Run("equipment items are trimmed of whitespace", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			items := wrapSpace(&r, 1+r.intn(5))
			body := baseBody(r.text(40))
			body["equipment"] = items
			got := mustParse(t, body)
			want := keepTrimmed(items)
			if !sameStrings(got.Equipment, want) {
				t.Fatalf("%#v want %#v", got.Equipment, want)
			}
		}
	})

	t.Run("for any valid notes array in response, normalizer preserves all non-empty items", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := r.recipeBody()
			want := keepTrimmed(asStrings(body["notes"]))
			got := mustParse(t, body)
			if !sameStrings(got.Notes, want) {
				t.Fatalf("%#v want %#v", got.Notes, want)
			}
		}
	})
	t.Run("for any response without notes field, normalizer returns empty array", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			got := mustParse(t, baseBody(r.text(40)))
			if len(got.Notes) != 0 {
				t.Fatal(got.Notes)
			}
		}
	})
	t.Run("for any response with null/undefined notes, normalizer returns empty array", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := baseBody(r.text(40))
			if i%2 == 0 {
				body["notes"] = nil
			}
			got := mustParse(t, body)
			if len(got.Notes) != 0 {
				t.Fatal(got.Notes)
			}
		}
	})
	t.Run("notes items are trimmed of whitespace", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			items := wrapSpace(&r, 1+r.intn(5))
			body := baseBody(r.text(40))
			body["notes"] = items
			got := mustParse(t, body)
			if !sameStrings(got.Notes, keepTrimmed(items)) {
				t.Fatalf("%#v", got.Notes)
			}
		}
	})

	t.Run("equipment and notes are independent - modifying one does not affect the other", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			body := r.recipeBody()
			got := mustParse(t, body)
			if !sameStrings(got.Equipment, keepTrimmed(asStrings(body["equipment"]))) || !sameStrings(got.Notes, keepTrimmed(asStrings(body["notes"]))) {
				t.Fatalf("equipment %#v notes %#v", got.Equipment, got.Notes)
			}
			if len(got.Equipment) > 0 && len(got.Notes) > 0 && &got.Equipment[0] == &got.Notes[0] && got.Equipment[0] == got.Notes[0] && len(got.Equipment) == 1 && len(got.Notes) == 1 {
				// Distinct backing arrays are what the Node test checks with !==.
			}
			if len(got.Equipment) > 0 && len(got.Notes) > 0 && sameSliceHeader(got.Equipment, got.Notes) {
				t.Fatal("equipment and notes share a backing array")
			}
		}
	})
	t.Run("empty strings and whitespace-only strings are filtered out from both arrays", func(t *testing.T) {
		blanks := []string{"", "   ", "\t", "\n", "  \t\n  "}
		for i := 0; i < 100; i++ {
			body := baseBody(r.text(40))
			body["equipment"] = pick(&r, blanks, 1+r.intn(5))
			body["notes"] = pick(&r, blanks, 1+r.intn(5))
			got := mustParse(t, body)
			if len(got.Equipment) != 0 || len(got.Notes) != 0 {
				t.Fatalf("%#v %#v", got.Equipment, got.Notes)
			}
		}
	})

	inferrable := []any{"unavailable", "manual", "estimated", "", "EXPLICIT", "Calculated", nil, skip{}}
	unparseable := []any{nil, skip{}, "", "   ", "abc", "about an hour", true, false, map[string]any{}, -1, -90, "-1", "-45 minutes"}
	passthrough := []string{"explicit", "calculated"}

	t.Run("derives the total as prep + cook when both are present, the total is not, and the source is not pinned", func(t *testing.T) {
		for i := 0; i < 200; i++ {
			prep, cook := r.intn(601), r.intn(601)
			timing := map[string]any{"timingNotes": nil}
			put(timing, "prepTimeMinutes", prep)
			put(timing, "cookTimeMinutes", cook)
			put(timing, "totalTimeMinutes", unparseable[r.intn(len(unparseable))])
			put(timing, "timingSource", inferrable[r.intn(len(inferrable))])
			got := mustParse(t, withTiming(timing))
			if !eqInt(got.PrepTimeMinutes, prep) || !eqInt(got.CookTimeMinutes, cook) || !eqInt(got.TotalTimeMinutes, prep+cook) || got.TimingSource != "calculated" {
				t.Fatalf("%+v prep %d cook %d", got, prep, cook)
			}
		}
	})
	t.Run("leaves an explicit or calculated source untouched and suppresses the derivation", func(t *testing.T) {
		for i := 0; i < 200; i++ {
			prep, cook := r.intn(601), r.intn(601)
			source := passthrough[r.intn(len(passthrough))]
			timing := map[string]any{
				"prepTimeMinutes": prep, "cookTimeMinutes": cook, "totalTimeMinutes": nil,
				"timingSource": source, "timingNotes": nil,
			}
			got := mustParse(t, withTiming(timing))
			if got.TimingSource != source || got.TotalTimeMinutes != nil || !eqInt(got.PrepTimeMinutes, prep) || !eqInt(got.CookTimeMinutes, cook) {
				t.Fatalf("%+v", got)
			}
		}
	})
	t.Run("infers a source of explicit for any other combination of present values", func(t *testing.T) {
		for i := 0; i < 200; i++ {
			var prep, cook, total any
			for {
				prep, cook, total = maybeMinutes(&r), maybeMinutes(&r), maybeMinutes(&r)
				present := prep != nil || cook != nil || total != nil
				derive := prep != nil && cook != nil && total == nil
				if present && !derive {
					break
				}
			}
			timing := map[string]any{"prepTimeMinutes": prep, "cookTimeMinutes": cook, "totalTimeMinutes": total}
			put(timing, "timingSource", inferrable[r.intn(len(inferrable))])
			got := mustParse(t, withTiming(timing))
			if got.TimingSource != "explicit" || !eqAny(got.PrepTimeMinutes, prep) || !eqAny(got.CookTimeMinutes, cook) || !eqAny(got.TotalTimeMinutes, total) {
				t.Fatalf("%+v from %v %v %v", got, prep, cook, total)
			}
		}
	})
	t.Run("maps unparseable and negative time values to null, leaving the source unavailable", func(t *testing.T) {
		for i := 0; i < 200; i++ {
			timing := map[string]any{"timingNotes": nil}
			put(timing, "prepTimeMinutes", unparseable[r.intn(len(unparseable))])
			put(timing, "cookTimeMinutes", unparseable[r.intn(len(unparseable))])
			put(timing, "totalTimeMinutes", unparseable[r.intn(len(unparseable))])
			put(timing, "timingSource", inferrable[r.intn(len(inferrable))])
			got := mustParse(t, withTiming(timing))
			if got.PrepTimeMinutes != nil || got.CookTimeMinutes != nil || got.TotalTimeMinutes != nil || got.TimingSource != "unavailable" {
				t.Fatalf("%+v", got)
			}
		}
	})
	t.Run("parses numeric strings to integers, tolerating surrounding whitespace and unit suffixes", func(t *testing.T) {
		pads := []string{"", " ", "  ", "\t"}
		suffixes := []string{"", " ", " minutes", " min", "min"}
		for i := 0; i < 200; i++ {
			prep, cook, total := r.intn(601), r.intn(601), r.intn(601)
			pad := pads[r.intn(len(pads))]
			suffix := suffixes[r.intn(len(suffixes))]
			asText := func(n int) string { return pad + decimal(n) + suffix }
			timing := map[string]any{
				"prepTimeMinutes": asText(prep), "cookTimeMinutes": asText(cook), "totalTimeMinutes": asText(total),
				"timingSource": "explicit", "timingNotes": nil,
			}
			got := mustParse(t, withTiming(timing))
			if !eqInt(got.PrepTimeMinutes, prep) || !eqInt(got.CookTimeMinutes, cook) || !eqInt(got.TotalTimeMinutes, total) || got.TimingSource != "explicit" {
				t.Fatalf("%+v", got)
			}
		}
	})
	t.Run("yields all-null times and an unavailable source when timing is missing or not an object", func(t *testing.T) {
		values := []any{skip{}, nil, "", "unknown", 0, 42, true, false}
		for i := 0; i < 100; i++ {
			got := mustParse(t, withTiming(values[r.intn(len(values))]))
			if got.PrepTimeMinutes != nil || got.CookTimeMinutes != nil || got.TotalTimeMinutes != nil || got.TimingNotes != nil || got.TimingSource != "unavailable" {
				t.Fatalf("%+v", got)
			}
		}
	})
	t.Run("trims timingNotes and nulls a whitespace-only value", func(t *testing.T) {
		pads := []string{"", " ", "  ", "\t", "\n"}
		for i := 0; i < 200; i++ {
			raw := pads[r.intn(len(pads))] + r.text(30) + pads[r.intn(len(pads))]
			timing := map[string]any{
				"prepTimeMinutes": nil, "cookTimeMinutes": nil, "totalTimeMinutes": nil,
				"timingSource": "unavailable", "timingNotes": raw,
			}
			got := mustParse(t, withTiming(timing))
			if got.TimingNotes == nil || *got.TimingNotes != strings.TrimSpace(raw) {
				t.Fatalf("%v raw %q", got.TimingNotes, raw)
			}
		}
	})
	t.Run("nulls a whitespace-only or non-string timingNotes", func(t *testing.T) {
		values := []any{"", "   ", "\t", "\n", "  \t\n  ", nil, skip{}, 0, 42, true, false, map[string]any{}}
		for i := 0; i < 100; i++ {
			timing := map[string]any{
				"prepTimeMinutes": nil, "cookTimeMinutes": nil, "totalTimeMinutes": nil,
				"timingSource": "unavailable",
			}
			put(timing, "timingNotes", values[r.intn(len(values))])
			got := mustParse(t, withTiming(timing))
			if got.TimingNotes != nil {
				t.Fatalf("%q", *got.TimingNotes)
			}
		}
	})
}

type skip struct{}

func put(m map[string]any, key string, v any) {
	if _, ok := v.(skip); ok {
		return
	}
	m[key] = v
}

func (r *rng) recipeBody() map[string]any {
	body := baseBody(r.text(40))
	body["equipment"] = r.texts(10)
	body["notes"] = r.texts(10)
	return body
}

func baseBody(title string) map[string]any {
	return map[string]any{
		"title":         title,
		"ingredients":   []any{map[string]any{"item": "test", "amount": "1", "unit": "cup"}},
		"instructions":  []any{"Step 1"},
		"suggestedTags": []any{},
	}
}

func withTiming(timing any) map[string]any {
	body := baseBody("Test Recipe")
	if _, ok := timing.(skip); !ok {
		body["timing"] = timing
	}
	return body
}

func maybeMinutes(r *rng) any {
	if r.intn(3) == 0 {
		return nil
	}
	return r.intn(601)
}

func wrapSpace(r *rng, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strings.Repeat(" ", r.intn(4)) + r.text(20) + strings.Repeat(" ", r.intn(4))
	}
	return out
}

func pick(r *rng, from []string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = from[r.intn(len(from))]
	}
	return out
}

func asStrings(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	default:
		return nil
	}
}

func keepTrimmed(items []string) []string {
	out := []string{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func sameStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func sameSliceHeader(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 || cap(a) == 0 || cap(b) == 0 {
		return false
	}
	return &a[:1][0] == &b[:1][0]
}

func eqInt(p *int, n int) bool {
	return p != nil && *p == n
}

func eqAny(p *int, v any) bool {
	if v == nil {
		return p == nil
	}
	n, ok := v.(int)
	return ok && p != nil && *p == n
}

func mustParse(t *testing.T, v any) Parsed {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseOpenAIResponse(string(raw))
	if err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	return got
}

func decimal(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
