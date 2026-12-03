// Package jsonkeep keeps what a JSON object holds that a type does not
// know, so that writing the type again writes it back as it was.
//
// A map is synced between computers, and a computer whose app is older
// read a field a newer one wrote, knew nothing of it, and saved the map
// without it: what the newer app kept there was gone on both. With the
// fields it does not know kept, an older app passes them on untouched.
package jsonkeep

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"sync"
)

// Extra is what an object held that its type has no field for, by key.
type Extra map[string]json.RawMessage

var knownKeys sync.Map // reflect.Type → map[string]bool, lower case

// known is the keys a struct's fields are read from, in lower case: the
// standard library matches a key to a field whatever its case.
func known(t reflect.Type) map[string]bool {
	if k, ok := knownKeys.Load(t); ok {
		return k.(map[string]bool)
	}
	k := map[string]bool{}
	for f := range t.Fields() {
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case name == "-" && f.Tag.Get("json") == "-":
			continue
		case name == "":
			name = f.Name
		}
		k[name] = true // as written, found without a copy (Known)
		k[strings.ToLower(name)] = true
	}
	knownKeys.Store(t, k)
	return k
}

// Unmarshal reads data into v, a pointer to a struct (a type of its own
// with no methods, so as not to call back the caller's UnmarshalJSON),
// and gives back what data held that v has no field for; nil for none.
func Unmarshal[T any](data []byte, v *T) (Extra, error) {
	if err := json.Unmarshal(data, v); err != nil {
		return nil, err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return nil, nil // null
	}
	return unknown(data, known(reflect.TypeFor[T]())), nil
}

// unknown is what the object in data, valid JSON, holds under a key not
// in k. It walks the bytes, not tokens: a topic's object holds its
// children's, and each level of them was read token by token again.
func unknown(data []byte, k map[string]bool) Extra {
	var extra Extra
	Fields(data, 0, func(key []byte, start int) int {
		if Known(k, key) {
			return 0
		}
		end := Skip(data, start)
		extra = extra.With(string(key), data[start:end])
		return end
	})
	return extra
}

// With is extra with a key's value, a copy of raw, made when nil.
func (e Extra) With(key string, raw []byte) Extra {
	if e == nil {
		e = Extra{}
	}
	e[key] = bytes.Clone(raw)
	return e
}

// Fields calls fn with each key of the object at data[i] and where its
// value starts, and gives back where the object ends. fn gives back where
// the value ends if it walked it, or 0 to have it skipped.
func Fields(data []byte, i int, fn func(key []byte, start int) int) int {
	i = ws(data, i)
	if i >= len(data) || data[i] != '{' {
		return Skip(data, i)
	}
	i = ws(data, i+1)
	for i < len(data) && data[i] == '"' {
		end := Skip(data, i)
		key := data[i+1 : end-1]
		if bytes.IndexByte(key, '\\') >= 0 {
			var name string
			_ = json.Unmarshal(data[i:end], &name)
			key = []byte(name)
		}
		i = ws(data, end)
		i = ws(data, i+1) // :
		if end = fn(key, i); end <= i {
			end = Skip(data, i)
		}
		i = ws(data, end)
		if i < len(data) && data[i] == ',' {
			i = ws(data, i+1)
		}
	}
	if i < len(data) && data[i] == '}' {
		i++
	}
	return i
}

// Items calls fn with where each value of the array at data[i] starts,
// and gives back where the array ends. fn gives back where the value ends
// if it walked it, or 0 to have it skipped.
func Items(data []byte, i int, fn func(n, start int) int) int {
	i = ws(data, i)
	if i >= len(data) || data[i] != '[' {
		return Skip(data, i)
	}
	i = ws(data, i+1)
	for n := 0; i < len(data) && data[i] != ']'; n++ {
		end := fn(n, i)
		if end <= i {
			end = Skip(data, i)
		}
		i = ws(data, end)
		if i < len(data) && data[i] == ',' {
			i = ws(data, i+1)
		}
	}
	if i < len(data) {
		i++
	}
	return i
}

// Keys is the keys a struct's fields are read from, in lower case, for
// Known.
func Keys[T any]() map[string]bool { return known(reflect.TypeFor[T]()) }

// Known tells whether a key is one of keys, as the standard library
// matches them, whatever the case.
func Known(keys map[string]bool, key []byte) bool {
	return keys[string(key)] || keys[strings.ToLower(string(key))]
}

// Append writes extra's keys not among keys after what an object's
// bytes hold, its closing brace left out, which hold no key yet when
// empty is true.
func Append(out []byte, extra Extra, keys map[string]bool, empty bool) []byte {
	names := make([]string, 0, len(extra))
	for key := range extra {
		if !Known(keys, []byte(key)) && json.Valid(extra[key]) {
			names = append(names, key)
		}
	}
	slices.Sort(names)
	for _, key := range names {
		if !empty {
			out = append(out, ',')
		}
		empty = false
		name, _ := json.Marshal(key)
		out = append(out, name...)
		out = append(out, ':')
		out = append(out, extra[key]...)
	}
	return out
}

// ws is where the first byte at or after i that is no space is.
func ws(data []byte, i int) int {
	for i < len(data) {
		switch data[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

// Skip is where the value at data[i] ends.
func Skip(data []byte, i int) int {
	depth := 0
	for ; i < len(data); i++ {
		switch data[i] {
		case '"':
			i = stringEnd(data, i+1)
			if depth == 0 {
				return i + 1
			}
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				return i + 1
			}
			if depth < 0 {
				return i
			}
		case ',', ' ', '\t', '\n', '\r':
			if depth == 0 {
				return i
			}
		}
	}
	return i
}

// stringEnd is where the quote is that ends the string whose characters
// begin at data[i].
func stringEnd(data []byte, i int) int {
	for {
		q := bytes.IndexByte(data[i:], '"')
		if q < 0 {
			return len(data)
		}
		i += q
		slashes := 0
		for j := i - 1; j >= 0 && data[j] == '\\'; j-- {
			slashes++
		}
		if slashes%2 == 0 {
			return i
		}
		i++
	}
}

// Marshal writes v, then what extra holds after its fields, by key; the
// keys v writes itself are left out of extra.
func Marshal(v any, extra Extra) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil || len(extra) == 0 || len(b) < 2 || b[len(b)-1] != '}' {
		return b, err
	}
	k := known(reflect.Indirect(reflect.ValueOf(v)).Type())
	out := Append(b[:len(b)-1:len(b)-1], extra, k, len(b) == 2)
	return append(out, '}'), nil
}
