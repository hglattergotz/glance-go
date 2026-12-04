// Package jsonx keeps object key order and does not escape HTML.
// encoding/json sorts maps and turns "&" into "\u0026", which would
// rewrite a calendar private key and reshuffle config.json.
package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	kindObject  = 'o'
	kindArray   = 'a'
	kindLiteral = 'l'
)

// Node is one JSON value.
type Node struct {
	kind byte
	keys []string
	obj  map[string]*Node
	arr  []*Node
	lit  string
}

// Parse reads one JSON value.
func Parse(data []byte) (*Node, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("jsonx: trailing data")
		}
		return nil, err
	}
	return n, nil
}

func parseValue(dec *json.Decoder) (*Node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			return parseObject(dec)
		case '[':
			return parseArray(dec)
		default:
			return nil, fmt.Errorf("jsonx: unexpected %v", v)
		}
	case string:
		return literal(quote(v)), nil
	case json.Number:
		return literal(v.String()), nil
	case float64:
		return literal(json.Number(fmt.Sprint(v)).String()), nil
	case bool:
		if v {
			return literal("true"), nil
		}
		return literal("false"), nil
	case nil:
		return literal("null"), nil
	default:
		return nil, fmt.Errorf("jsonx: unexpected token %T", tok)
	}
}

func parseObject(dec *json.Decoder) (*Node, error) {
	n := Object()
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("jsonx: object key is %T", keyTok)
		}
		val, err := parseValue(dec)
		if err != nil {
			return nil, err
		}
		n.Set(key, val)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return n, nil
}

func parseArray(dec *json.Decoder) (*Node, error) {
	n := Array()
	for dec.More() {
		val, err := parseValue(dec)
		if err != nil {
			return nil, err
		}
		n.arr = append(n.arr, val)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return n, nil
}

func literal(s string) *Node { return &Node{kind: kindLiteral, lit: s} }

// Object returns {}.
func Object() *Node { return &Node{kind: kindObject, obj: map[string]*Node{}} }

// Array returns [].
func Array() *Node { return &Node{kind: kindArray} }

// IsObject reports whether n is a JSON object.
func (n *Node) IsObject() bool { return n != nil && n.kind == kindObject }

// IsArray reports whether n is a JSON array.
func (n *Node) IsArray() bool { return n != nil && n.kind == kindArray }

// Set stores a key, keeping the first-seen position.
func (n *Node) Set(key string, val *Node) {
	if n == nil || n.kind != kindObject {
		return
	}
	if _, ok := n.obj[key]; !ok {
		n.keys = append(n.keys, key)
	}
	n.obj[key] = val
}

// Get returns a child object key.
func (n *Node) Get(key string) *Node {
	if n == nil || n.kind != kindObject {
		return nil
	}
	return n.obj[key]
}

// Keys returns object keys in stored order.
func (n *Node) Keys() []string {
	if n == nil || n.kind != kindObject {
		return nil
	}
	out := make([]string, len(n.keys))
	copy(out, n.keys)
	return out
}

// Clone returns a deep copy.
func (n *Node) Clone() *Node {
	if n == nil {
		return nil
	}
	out := &Node{kind: n.kind, lit: n.lit}
	if n.kind == kindObject {
		out.obj = make(map[string]*Node, len(n.obj))
		out.keys = append([]string(nil), n.keys...)
		for _, k := range n.keys {
			out.obj[k] = n.obj[k].Clone()
		}
	}
	if n.kind == kindArray {
		out.arr = make([]*Node, len(n.arr))
		for i, v := range n.arr {
			out.arr[i] = v.Clone()
		}
	}
	return out
}

// StringNode is a JSON string.
func StringNode(s string) *Node { return literal(quote(s)) }

// Number is a JSON number.
func Number(f float64) *Node {
	return literal(strconv.FormatFloat(f, 'f', -1, 64))
}

// Int is a JSON integer.
func Int(n int) *Node { return literal(strconv.Itoa(n)) }

// BoolNode is a JSON boolean.
func BoolNode(b bool) *Node {
	if b {
		return literal("true")
	}
	return literal("false")
}

// Null is JSON null.
func Null() *Node { return literal("null") }

// Elems returns array elements.
func (n *Node) Elems() []*Node {
	if n == nil || n.kind != kindArray {
		return nil
	}
	out := make([]*Node, len(n.arr))
	copy(out, n.arr)
	return out
}

// Append adds an array element.
func (n *Node) Append(child *Node) {
	if n == nil || n.kind != kindArray {
		return
	}
	n.arr = append(n.arr, child)
}

// Float returns a JSON number.
func (n *Node) Float() (float64, bool) {
	if n == nil || n.kind != kindLiteral {
		return 0, false
	}
	f, err := strconv.ParseFloat(n.lit, 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

// Bool returns a JSON boolean.
func (n *Node) Bool() (bool, bool) {
	if n == nil || n.kind != kindLiteral {
		return false, false
	}
	switch n.lit {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

// Decode unmarshals the node into dest.
func (n *Node) Decode(dest any) error {
	return json.Unmarshal(n.Marshal(), dest)
}

// Child returns an object child, creating an object when missing.
func (n *Node) Child(key string) *Node {
	if n == nil || n.kind != kindObject {
		return nil
	}
	child := n.obj[key]
	if child == nil || child.kind != kindObject {
		child = Object()
		n.Set(key, child)
	}
	return child
}

// String returns a JSON string's value.
func (n *Node) String() (string, bool) {
	if n == nil || n.kind != kindLiteral || len(n.lit) < 2 || n.lit[0] != '"' {
		return "", false
	}
	var s string
	if err := json.Unmarshal([]byte(n.lit), &s); err != nil {
		return "", false
	}
	return s, true
}

// Marshal returns compact JSON.
func (n *Node) Marshal() []byte {
	if n == nil {
		return []byte("null")
	}
	var buf bytes.Buffer
	n.write(&buf, 0, false)
	return buf.Bytes()
}

// MarshalIndent returns pretty JSON with a trailing newline, like JSON.stringify(v, null, 2) plus a newline.
func (n *Node) MarshalIndent() []byte {
	if n == nil {
		return []byte("null\n")
	}
	var buf bytes.Buffer
	n.write(&buf, 0, true)
	buf.WriteByte('\n')
	return buf.Bytes()
}

func (n *Node) write(buf *bytes.Buffer, depth int, pretty bool) {
	switch n.kind {
	case kindObject:
		if len(n.keys) == 0 {
			buf.WriteString("{}")
			return
		}
		buf.WriteByte('{')
		for i, k := range n.keys {
			if pretty {
				buf.WriteByte('\n')
				buf.WriteString(strings.Repeat("  ", depth+1))
			}
			buf.WriteString(quote(k))
			buf.WriteByte(':')
			if pretty {
				buf.WriteByte(' ')
			}
			child := n.obj[k]
			if child == nil {
				buf.WriteString("null")
			} else {
				child.write(buf, depth+1, pretty)
			}
			if i < len(n.keys)-1 {
				buf.WriteByte(',')
			}
		}
		if pretty {
			buf.WriteByte('\n')
			buf.WriteString(strings.Repeat("  ", depth))
		}
		buf.WriteByte('}')
	case kindArray:
		if len(n.arr) == 0 {
			buf.WriteString("[]")
			return
		}
		buf.WriteByte('[')
		for i, child := range n.arr {
			if pretty {
				buf.WriteByte('\n')
				buf.WriteString(strings.Repeat("  ", depth+1))
			}
			if child == nil {
				buf.WriteString("null")
			} else {
				child.write(buf, depth+1, pretty)
			}
			if i < len(n.arr)-1 {
				buf.WriteByte(',')
			}
		}
		if pretty {
			buf.WriteByte('\n')
			buf.WriteString(strings.Repeat("  ", depth))
		}
		buf.WriteByte(']')
	default:
		if n.lit == "" {
			buf.WriteString("null")
			return
		}
		buf.WriteString(n.lit)
	}
}

func quote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	b := bytes.TrimRight(buf.Bytes(), "\n")
	return string(b)
}

// Merge deep-merges objects. Arrays and scalars from src replace dst.
func Merge(dst, src *Node) *Node {
	if src == nil {
		if dst == nil {
			return Object()
		}
		return dst.Clone()
	}
	if dst == nil || dst.kind != kindObject || src.kind != kindObject {
		return src.Clone()
	}
	out := dst.Clone()
	for _, k := range src.keys {
		sv := src.obj[k]
		dv := out.obj[k]
		if dv != nil && dv.kind == kindObject && sv != nil && sv.kind == kindObject {
			out.Set(k, Merge(dv, sv))
		} else if sv == nil {
			out.Set(k, nil)
		} else {
			out.Set(k, sv.Clone())
		}
	}
	return out
}

// ShallowMerge replaces keys one level down. Nested objects are replaced whole.
func ShallowMerge(dst, src *Node) *Node {
	if src == nil {
		if dst == nil {
			return Object()
		}
		return dst.Clone()
	}
	if dst == nil || dst.kind != kindObject || src.kind != kindObject {
		return src.Clone()
	}
	out := dst.Clone()
	for _, k := range src.keys {
		if src.obj[k] == nil {
			out.Set(k, nil)
			continue
		}
		out.Set(k, src.obj[k].Clone())
	}
	return out
}

// AsAny converts a node into Go values for handlers that want maps.
func (n *Node) AsAny() any {
	if n == nil {
		return nil
	}
	switch n.kind {
	case kindObject:
		out := map[string]any{}
		for _, k := range n.keys {
			out[k] = n.obj[k].AsAny()
		}
		return out
	case kindArray:
		out := make([]any, len(n.arr))
		for i, v := range n.arr {
			out[i] = v.AsAny()
		}
		return out
	default:
		var v any
		if err := json.Unmarshal([]byte(n.lit), &v); err != nil {
			return nil
		}
		if num, ok := v.(float64); ok {
			return num
		}
		return v
	}
}
