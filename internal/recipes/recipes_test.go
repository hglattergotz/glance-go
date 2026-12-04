package recipes

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/hglattergotz/glance-go/internal/appdb"
)

func TestTagNameWithCommaStaysWhole(t *testing.T) {
	db := openDB(t)
	tag, created, err := CreateTag(db, "salt, pepper")
	if err != nil || !created || tag.Name != "salt, pepper" {
		t.Fatalf("tag %+v created %v err %v", tag, created, err)
	}
	id, err := Insert(db, "Soup", "text", []Ingredient{NewIngredient("1", "cup", "stock")}, []string{"Simmer"}, nil, nil, []int{tag.ID})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tags) != 1 || got.Tags[0].Name != "salt, pepper" || got.Tags[0].CreatedAt == "" {
		t.Fatalf("tags %+v", got.Tags)
	}
	again, created, err := CreateTag(db, "SALT, PEPPER")
	if err != nil || created || again.ID != tag.ID {
		t.Fatalf("again %+v created %v err %v", again, created, err)
	}
}

func TestSetTagsRollsBack(t *testing.T) {
	db := openDB(t)
	keep, _, err := CreateTag(db, "keep")
	if err != nil {
		t.Fatal(err)
	}
	id, err := Insert(db, "Bread", "text", nil, []string{"Bake"}, nil, nil, []int{keep.ID})
	if err != nil {
		t.Fatal(err)
	}
	before, err := Get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	err = SetTags(db, id, []int{keep.ID, 99999})
	if err == nil {
		t.Fatal("expected foreign key failure")
	}
	after, err := Get(db, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Tags) != 1 || after.Tags[0].ID != keep.ID {
		t.Fatalf("tags lost: %+v", after.Tags)
	}
	if after.UpdatedAt != before.UpdatedAt {
		t.Fatalf("updated_at changed on failed replace: %s -> %s", before.UpdatedAt, after.UpdatedAt)
	}
}

func TestTimeFilterRequiresTotal(t *testing.T) {
	db := openDB(t)
	id, err := Insert(db, "Untimed", "text", nil, []string{"Step"}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	max := 30
	list, err := List(db, ListFilter{MaxTime: &max})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("untimed recipe included: %+v", list)
	}
	if err := Update(db, id, UpdateFields{Total: &max, TotalSet: true, AnyTiming: true}); err != nil {
		t.Fatal(err)
	}
	list, err = List(db, ListFilter{MaxTime: &max})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].TimingSource == nil || *list[0].TimingSource != "manual" {
		t.Fatalf("list %+v", list)
	}
}

func TestTagFilterIsAND(t *testing.T) {
	db := openDB(t)
	a, _, _ := CreateTag(db, "a")
	b, _, _ := CreateTag(db, "b")
	if _, err := Insert(db, "Only A", "text", nil, []string{"x"}, nil, nil, []int{a.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := Insert(db, "Both", "text", nil, []string{"x"}, nil, nil, []int{a.ID, b.ID}); err != nil {
		t.Fatal(err)
	}
	list, err := List(db, ListFilter{TagIDs: []int{a.ID, b.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "Both" {
		t.Fatalf("%+v", list)
	}
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := appdb.Open(filepath.Join(t.TempDir(), "glance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
