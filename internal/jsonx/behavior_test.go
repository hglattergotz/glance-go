package jsonx

import (
	"strings"
	"testing"
)

func TestParseRejectsIncompleteValues(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: "EOF"},
		{in: "{", want: "EOF"},
		{in: "1 2", want: "trailing"},
		{in: "true false", want: "trailing"},
		{in: `"unterminated`, want: "unexpected"},
	}
	for _, tc := range tests {
		_, err := Parse([]byte(tc.in))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Parse(%q) err %v, want %q", tc.in, err, tc.want)
		}
	}
}

func TestBuildersRoundTrip(t *testing.T) {
	obj := Object()
	if !obj.IsObject() || obj.IsArray() {
		t.Fatalf("object kind")
	}
	arr := Array()
	if !arr.IsArray() || arr.IsObject() {
		t.Fatalf("array kind")
	}
	arr.Append(StringNode("a&b"))
	arr.Append(Int(2))
	arr.Append(Number(1.5))
	arr.Append(BoolNode(false))
	arr.Append(Null())
	obj.Set("list", arr)
	obj.Set("name", StringNode("x"))
	obj.Set("leaf", StringNode("nope"))
	leaf := obj.Child("leaf")
	if leaf == nil || !leaf.IsObject() {
		t.Fatal("child did not replace a scalar with an object")
	}
	leaf.Set("ok", BoolNode(true))
	if ok, yes := obj.Child("leaf").Get("ok").Bool(); !yes || !ok {
		t.Fatal("child object was not stored")
	}
	obj.Append(Null())
	if len(obj.Get("list").Elems()) != 5 {
		t.Fatal("append on an object changed the array")
	}

	raw := obj.Marshal()
	if strings.Contains(string(raw), `\u0026`) || !strings.Contains(string(raw), `a&b`) {
		t.Fatalf("marshal %s", raw)
	}
	parsed, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	name, ok := parsed.Get("name").String()
	if !ok || name != "x" {
		t.Fatalf("name %q %v", name, ok)
	}
	n, ok := parsed.Get("list").Elems()[1].Float()
	if !ok || n != 2 {
		t.Fatalf("int %v %v", n, ok)
	}
	if _, ok := parsed.Get("list").Elems()[0].Float(); ok {
		t.Fatal("string parsed as a number")
	}
	if _, ok := parsed.Get("name").Bool(); ok {
		t.Fatal("string parsed as a bool")
	}
	var decoded struct {
		Name string `json:"name"`
	}
	if err := parsed.Decode(&decoded); err != nil || decoded.Name != "x" {
		t.Fatalf("decode %+v %v", decoded, err)
	}
	clone := parsed.Clone()
	clone.Set("name", StringNode("y"))
	if got, _ := parsed.Get("name").String(); got != "x" {
		t.Fatalf("clone wrote through: %q", got)
	}

	anyVal, ok := obj.AsAny().(map[string]any)
	if !ok || anyVal["name"] != "x" {
		t.Fatalf("as any %#v", obj.AsAny())
	}
	list, ok := anyVal["list"].([]any)
	if !ok || len(list) != 5 || list[0] != "a&b" || list[3] != false || list[4] != nil {
		t.Fatalf("list %#v", anyVal["list"])
	}

	var none *Node
	if string(none.Marshal()) != "null" || string(none.MarshalIndent()) != "null\n" {
		t.Fatalf("nil marshal %s %s", none.Marshal(), none.MarshalIndent())
	}
	if none.IsObject() || none.IsArray() || none.Child("a") != nil || none.AsAny() != nil {
		t.Fatal("nil node reported a value")
	}
	if _, ok := none.Float(); ok {
		t.Fatal("nil float")
	}
	if _, ok := none.Bool(); ok {
		t.Fatal("nil bool")
	}
	if _, ok := none.String(); ok {
		t.Fatal("nil string")
	}
	if got := Merge(nil, nil); string(got.Marshal()) != "{}" {
		t.Fatalf("merge nil %s", got.Marshal())
	}
	if got := ShallowMerge(nil, StringNode("z")); string(got.Marshal()) != `"z"` {
		t.Fatalf("shallow nil %s", got.Marshal())
	}
	if got := Merge(StringNode("a"), nil); string(got.Marshal()) != `"a"` {
		t.Fatalf("merge src nil %s", got.Marshal())
	}

	items, err := Parse([]byte(`[1,"a&b",true,null]`))
	if err != nil || !items.IsArray() || len(items.Elems()) != 4 {
		t.Fatalf("array %v %v", items, err)
	}
	pretty := string(items.MarshalIndent())
	if !strings.Contains(pretty, "a&b") || !strings.HasSuffix(pretty, "\n") {
		t.Fatalf("pretty %s", pretty)
	}
}
