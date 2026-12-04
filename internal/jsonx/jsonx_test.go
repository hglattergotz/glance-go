package jsonx

import (
	"strings"
	"testing"
)

func TestOrderAndNoHTMLEscape(t *testing.T) {
	raw := []byte("{\n  \"z\": 1,\n  \"a\": \"a&b<c>\",\n  \"m\": {\"k\": true}\n}\n")
	n, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := n.Keys(); len(got) != 3 || got[0] != "z" || got[1] != "a" || got[2] != "m" {
		t.Fatalf("keys %v", got)
	}
	out := string(n.MarshalIndent())
	if !strings.Contains(out, `"a": "a&b<c>"`) {
		t.Fatalf("escaped or reordered:\n%s", out)
	}
	if strings.Contains(out, `\u0026`) || strings.Contains(out, `\u003c`) {
		t.Fatalf("html escaped:\n%s", out)
	}
	if !strings.HasPrefix(out, "{\n  \"z\":") {
		t.Fatalf("order:\n%s", out)
	}
}

func TestMergeReplacesArraysAndScalars(t *testing.T) {
	dst, err := Parse([]byte(`{"google":{"apiKey":"secret","extra":1},"modules":{"clock":{"timeFormat":"12h"},"keep":true},"list":[1]}`))
	if err != nil {
		t.Fatal(err)
	}
	src, err := Parse([]byte(`{"google":{"apiKey":"next"},"modules":{"clock":{"show":false}},"list":[2,3]}`))
	if err != nil {
		t.Fatal(err)
	}
	merged := Merge(dst, src)
	key, _ := merged.Get("google").Get("apiKey").String()
	if key != "next" {
		t.Fatalf("apiKey %q", key)
	}
	if _, ok := merged.Get("google").Get("extra").Float(); !ok {
		t.Fatal("deep merge dropped extra")
	}
	if got := merged.Keys(); got[0] != "google" || got[1] != "modules" || got[2] != "list" {
		t.Fatalf("key order %v", got)
	}
	if items := merged.Get("list").Elems(); len(items) != 2 {
		t.Fatalf("array was merged instead of replaced: %d", len(items))
	}
	show, ok := merged.Get("modules").Get("clock").Get("show").Bool()
	if !ok || show {
		t.Fatal("nested object was not merged")
	}
	format, _ := merged.Get("modules").Get("clock").Get("timeFormat").String()
	if format != "12h" {
		t.Fatalf("timeFormat %q", format)
	}
}

func TestShallowMergeReplacesNestedObjects(t *testing.T) {
	dst, _ := Parse([]byte(`{"units":"imperial","location":{"city":"old","latitude":1}}`))
	src, _ := Parse([]byte(`{"location":{"city":"new"}}`))
	got := ShallowMerge(dst, src)
	if _, ok := got.Get("location").Get("latitude").Float(); ok {
		t.Fatal("shallow merge kept a nested key")
	}
	city, _ := got.Get("location").Get("city").String()
	if city != "new" {
		t.Fatalf("city %q", city)
	}
	units, _ := got.Get("units").String()
	if units != "imperial" {
		t.Fatalf("units %q", units)
	}
}
