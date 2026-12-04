package recipes

import (
	"reflect"
	"testing"
)

// TestPortedRepositoryRoundTrip carries the three RecipeRepository property
// cases. Update reports an error; the reloaded row is the round trip.
func TestPortedRepositoryRoundTrip(t *testing.T) {
	r := rng{s: 17}
	t.Run("for any recipe with equipment and notes, create then findById returns same data", func(t *testing.T) {
		db := openDB(t)
		for i := 0; i < 100; i++ {
			equipment := r.texts(10)
			notes := r.texts(10)
			id, err := Insert(db, r.text(40), "text",
				[]Ingredient{NewIngredient("1", "cup", "test ingredient")},
				[]string{"Step 1"}, equipment, notes, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Get(db, id)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Equipment, equipment) || !reflect.DeepEqual(got.Notes, notes) {
				t.Fatalf("got %#v %#v want %#v %#v", got.Equipment, got.Notes, equipment, notes)
			}
		}
	})

	t.Run("for any recipe, updating equipment and notes then reloading returns same data", func(t *testing.T) {
		db := openDB(t)
		for i := 0; i < 100; i++ {
			id, err := Insert(db, r.text(40), "text",
				[]Ingredient{NewIngredient("1", "cup", "test ingredient")},
				[]string{"Step 1"}, r.texts(10), r.texts(10), nil)
			if err != nil {
				t.Fatal(err)
			}
			equipment := r.texts(10)
			notes := r.texts(10)
			if err := Update(db, id, UpdateFields{Equipment: &equipment, Notes: &notes}); err != nil {
				t.Fatal(err)
			}
			got, err := Get(db, id)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Equipment, equipment) || !reflect.DeepEqual(got.Notes, notes) {
				t.Fatalf("got %#v %#v want %#v %#v", got.Equipment, got.Notes, equipment, notes)
			}
		}
	})

	t.Run("recipes without equipment/notes return empty arrays", func(t *testing.T) {
		db := openDB(t)
		id, err := Insert(db, "Test Recipe", "text",
			[]Ingredient{NewIngredient("1", "cup", "test ingredient")},
			[]string{"Step 1"}, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Get(db, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Equipment) != 0 || len(got.Notes) != 0 {
			t.Fatalf("%#v %#v", got.Equipment, got.Notes)
		}
	})
}

type rng struct{ s uint64 }

func (r *rng) next() uint64 {
	r.s = r.s*6364136223846793005 + 1442695040888963407
	return r.s
}

func (r *rng) intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.next() % uint64(n))
}

func (r *rng) text(max int) string {
	const alphabet = "abc XYZ0\t-_"
	for {
		n := 1 + r.intn(max)
		b := make([]byte, n)
		for i := range b {
			b[i] = alphabet[r.intn(len(alphabet))]
		}
		s := string(b)
		if len(trimSpace(s)) > 0 {
			return s
		}
	}
}

func (r *rng) texts(max int) []string {
	out := make([]string, r.intn(max+1))
	for i := range out {
		out[i] = r.text(30)
	}
	return out
}

func trimSpace(s string) string {
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n') {
		j--
	}
	return s[i:j]
}
