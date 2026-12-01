// Package jsonint decodes JSON into generated OCPP payload types while
// accepting every integer form the schema validator accepts.
//
// The OCPP 2.x schemas are JSON Schema draft-06, where "integer" matches any
// number with a zero fractional part, so 20000.0 and 2e4 are valid integers
// and internal/validation accepts them. The generated types use Go int for
// those fields, and encoding/json only decodes a plain integer literal into
// an int. Without this package a payload could pass ValidateJSON and still
// fail to decode.
//
// Unmarshal decodes with encoding/json as usual. Only when that fails with a
// type error does it rewrite the integral numbers found at integer-typed
// fields of the target into plain integer literals and decode once more, so
// conforming payloads pay nothing extra. Fields typed float64, any, or
// json.RawMessage and types with their own UnmarshalJSON (customData) are
// left as they are.
package jsonint

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// maxExactInteger is the largest magnitude a float64 holds without rounding.
// Integral numbers in exponent form beyond it are left for encoding/json to
// reject instead of being rewritten to a possibly rounded value.
const maxExactInteger = 1 << 53

var unmarshalerType = reflect.TypeFor[json.Unmarshaler]()

// Unmarshal works like json.Unmarshal but also decodes integral numbers such
// as 20000.0 or 2e4 into Go integer fields.
func Unmarshal(data []byte, v any) error {
	err := json.Unmarshal(data, v)
	var typeErr *json.UnmarshalTypeError
	if err == nil || !errors.As(err, &typeErr) {
		return err
	}
	target := reflect.ValueOf(v)
	if target.Kind() != reflect.Pointer || target.IsNil() {
		return err
	}
	normalized, changed := normalize(data, target.Type().Elem())
	if !changed {
		return err
	}
	// The failed attempt may have filled part of the target already.
	target.Elem().SetZero()
	return json.Unmarshal(normalized, v)
}

func normalize(data []byte, t reflect.Type) ([]byte, bool) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return nil, false
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, false
	}
	tree, changed := walk(tree, t)
	if !changed {
		return nil, false
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(tree); err != nil {
		return nil, false
	}
	return buffer.Bytes(), true
}

func walk(value any, t reflect.Type) (any, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Implements(unmarshalerType) || reflect.PointerTo(t).Implements(unmarshalerType) {
		return value, false
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, ok := value.(json.Number)
		if !ok {
			return value, false
		}
		literal, ok := integerLiteral(number.String())
		if !ok {
			return value, false
		}
		return json.Number(literal), true
	case reflect.Struct:
		object, ok := value.(map[string]any)
		if !ok {
			return value, false
		}
		changed := false
		for key, child := range object {
			field, ok := fieldByJSONName(t, key)
			if !ok {
				continue
			}
			if updated, ok := walk(child, field.Type); ok {
				object[key] = updated
				changed = true
			}
		}
		return object, changed
	case reflect.Slice, reflect.Array:
		items, ok := value.([]any)
		if !ok {
			return value, false
		}
		changed := false
		for index, item := range items {
			if updated, ok := walk(item, t.Elem()); ok {
				items[index] = updated
				changed = true
			}
		}
		return items, changed
	case reflect.Map:
		object, ok := value.(map[string]any)
		if !ok {
			return value, false
		}
		changed := false
		for key, child := range object {
			if updated, ok := walk(child, t.Elem()); ok {
				object[key] = updated
				changed = true
			}
		}
		return object, changed
	}
	return value, false
}

// integerLiteral returns the plain integer literal for an integral JSON
// number that is not already written as one. A zero fraction without an
// exponent is stripped textually so arbitrarily large values stay exact;
// other forms go through float64 and are only rewritten while exact.
func integerLiteral(number string) (string, bool) {
	if !strings.ContainsAny(number, ".eE") {
		return "", false
	}
	if dot := strings.IndexByte(number, '.'); dot > 0 && !strings.ContainsAny(number, "eE") {
		if strings.Trim(number[dot+1:], "0") == "" {
			return number[:dot], true
		}
	}
	value, err := strconv.ParseFloat(number, 64)
	if err != nil || value != math.Trunc(value) || math.Abs(value) > maxExactInteger {
		return "", false
	}
	return strconv.FormatInt(int64(value), 10), true
}

// fieldByJSONName finds the struct field encoding/json would decode key into:
// an exact name match first, then a case-insensitive one. The generated
// payload types have no embedded structs, so promotion is not handled; an
// unmatched key is simply left alone.
func fieldByJSONName(t reflect.Type, key string) (reflect.StructField, bool) {
	var folded reflect.StructField
	foundFolded := false
	for index := range t.NumField() {
		field := t.Field(index)
		if !field.IsExported() || field.Anonymous {
			continue
		}
		name := field.Name
		if tag, ok := field.Tag.Lookup("json"); ok {
			tagName, _, _ := strings.Cut(tag, ",")
			if tag == "-" {
				continue
			}
			if tagName != "" {
				name = tagName
			}
		}
		if name == key {
			return field, true
		}
		if !foundFolded && strings.EqualFold(name, key) {
			folded, foundFolded = field, true
		}
	}
	return folded, foundFolded
}
