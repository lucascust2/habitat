// Package jsonfmt writes JSON with stable key order and number format, which the
// committed datasets and the pinned source checksums depend on.
package jsonfmt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

type Dict struct {
	keys   []string
	values map[string]any
}

func NewDict(pairs ...any) *Dict {
	d := &Dict{values: map[string]any{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		d.Set(pairs[i].(string), pairs[i+1])
	}
	return d
}

func (d *Dict) Set(key string, value any) *Dict {
	if _, ok := d.values[key]; !ok {
		d.keys = append(d.keys, key)
	}
	d.values[key] = value
	return d
}

func (d *Dict) Get(key string) any { return d.values[key] }

func (d *Dict) Has(key string) bool {
	_, ok := d.values[key]
	return ok
}

func (d *Dict) Delete(key string) {
	if _, ok := d.values[key]; ok {
		delete(d.values, key)
		d.keys = slices.DeleteFunc(d.keys, func(k string) bool { return k == key })
	}
}

func (d *Dict) Keys() []string { return d.keys }

func (d *Dict) Len() int { return len(d.keys) }

type Format struct {
	Item, Key string
	Indent    int
	ASCII     bool
	SortKeys  bool
}

var (
	Default      = Format{Item: ", ", Key: ": ", ASCII: true}
	Compact      = Format{Item: ",", Key: ":"}
	CompactASCII = Format{Item: ",", Key: ":", ASCII: true}
)

// Marshal encodes value. Maps are written with sorted keys, so use Dict when order matters.
func Marshal(value any, f Format) ([]byte, error) {
	var b bytes.Buffer
	if err := f.write(&b, value, 0); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (f Format) newline(b *bytes.Buffer, depth int) {
	if f.Indent > 0 {
		b.WriteByte('\n')
		b.WriteString(strings.Repeat(" ", f.Indent*depth))
	}
}

func (f Format) write(b *bytes.Buffer, value any, depth int) error {
	switch v := value.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case int:
		b.WriteString(strconv.Itoa(v))
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("number out of JSON range")
		}
		b.WriteString(Repr(v))
	case json.Number:
		if strings.ContainsAny(string(v), ".eE") {
			x, err := v.Float64()
			if err != nil {
				return err
			}
			b.WriteString(Repr(x))
		} else {
			b.WriteString(string(v))
		}
	case string:
		f.quote(b, v)
	case *Dict:
		keys := v.keys
		if f.SortKeys {
			keys = slices.Sorted(slices.Values(keys))
		}
		return f.object(b, keys, v.Get, depth)
	default:
		r := reflect.ValueOf(value)
		switch r.Kind() {
		case reflect.Slice, reflect.Array:
			return f.array(b, r, depth)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			b.WriteString(strconv.FormatInt(r.Int(), 10))
		case reflect.Map:
			values := map[string]any{}
			numeric := true
			for it := r.MapRange(); it.Next(); {
				key := fmt.Sprint(it.Key().Interface())
				values[key] = it.Value().Interface()
				numeric = numeric && it.Key().CanInt()
			}
			keys := make([]string, 0, len(values))
			for k := range values {
				keys = append(keys, k)
			}
			slices.SortFunc(keys, func(x, y string) int {
				if numeric {
					i, _ := strconv.Atoi(x)
					j, _ := strconv.Atoi(y)
					return i - j
				}
				return strings.Compare(x, y)
			})
			return f.object(b, keys, func(k string) any { return values[k] }, depth)
		default:
			return fmt.Errorf("cannot encode %T", value)
		}
	}
	return nil
}

func (f Format) array(b *bytes.Buffer, r reflect.Value, depth int) error {
	b.WriteByte('[')
	for i := range r.Len() {
		if i > 0 {
			b.WriteString(f.Item)
		}
		f.newline(b, depth+1)
		if err := f.write(b, r.Index(i).Interface(), depth+1); err != nil {
			return err
		}
	}
	if r.Len() > 0 {
		f.newline(b, depth)
	}
	b.WriteByte(']')
	return nil
}

func (f Format) object(b *bytes.Buffer, keys []string, get func(string) any, depth int) error {
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteString(f.Item)
		}
		f.newline(b, depth+1)
		f.quote(b, k)
		b.WriteString(f.Key)
		if err := f.write(b, get(k), depth+1); err != nil {
			return err
		}
	}
	if len(keys) > 0 {
		f.newline(b, depth)
	}
	b.WriteByte('}')
	return nil
}

func (f Format) quote(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r >= 0x20 && (!f.ASCII || r < 0x7f):
				b.WriteRune(r)
			case r > 0xffff:
				hi, lo := utf16.EncodeRune(r)
				fmt.Fprintf(b, `\u%04x\u%04x`, hi, lo)
			default:
				fmt.Fprintf(b, `\u%04x`, r)
			}
		}
	}
	b.WriteByte('"')
}

func ReadFile(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Unmarshal(data)
}

// Float is zero for anything that is not a number.
func Float(v any) float64 {
	n, _ := v.(json.Number)
	x, _ := n.Float64()
	return x
}

// Text is the string form of a string or number, empty otherwise.
func Text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return string(x)
	}
	return ""
}

func Unmarshal(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff"))))
	dec.UseNumber()
	value, err := decode(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after JSON value")
	}
	return value, nil
}

func decode(dec *json.Decoder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		d := NewDict()
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			value, err := decode(dec)
			if err != nil {
				return nil, err
			}
			d.Set(key.(string), value)
		}
		_, err = dec.Token()
		return d, err
	case json.Delim('['):
		list := []any{}
		for dec.More() {
			value, err := decode(dec)
			if err != nil {
				return nil, err
			}
			list = append(list, value)
		}
		_, err = dec.Token()
		return list, err
	}
	return token, nil
}

// Repr is the shortest decimal form of x, always marked as a float.
func Repr(x float64) string {
	if a := math.Abs(x); a != 0 && (a < 1e-4 || a >= 1e16) {
		return strconv.FormatFloat(x, 'e', -1, 64)
	}
	s := strconv.FormatFloat(x, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
