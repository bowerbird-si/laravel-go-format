// Package php implements PHP formatting, byte strings and values in Go.
package php

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Limits is the resource budget for PHP formatting, for example format.DefaultLimits().
type Limits = format.Limits

// PhpKind identifies a value's PHP gettype() category, such as KindString.
type PhpKind uint8

const (
	// KindNull identifies PHP null, as in Value(nil).
	KindNull PhpKind = iota
	// KindBool identifies PHP bool, as in Value(true).
	KindBool
	// KindInt identifies PHP int, as in Value(1).
	KindInt
	// KindFloat identifies PHP float, as in Value(1.0).
	KindFloat
	// KindString identifies PHP string, as in Value("x").
	KindString
	// KindArray identifies PHP array, as in Value(NewArray()).
	KindArray
	// KindObject identifies PHP stdClass, as in Value(NewObject()).
	KindObject
)

// PhpValue holds a PHP scalar, ordered array, or stdClass. Its zero value is PHP null.
type PhpValue struct{ data any }

// AsPhpValue adapts a host value to a PHP scalar or array, for example a template value returning Value("x").
type AsPhpValue interface {
	// AsPhpValue returns the PHP representation, e.g. Value("x").
	AsPhpValue() PhpValue
}

// Value converts Go scalars and ordered collections to PHP values, e.g. Value([]int{1, 2}).
// String-keyed Go maps are visited in lexical order. Use PhpArray or NewObject for explicit order.
// Value panics on excessive Go collection depth. Use TryValue for inputs that
// may exceed the depth limit.
func Value(x any) PhpValue {
	v, err := TryValue(x)
	if err != nil {
		panic(err)
	}
	return v
}

// TryValue converts Go values like Value but returns a depth error instead of
// panicking, for example TryValue([]int{1, 2}).
func TryValue(x any) (PhpValue, error) { return valueAt(x, 0, nil) }

type goArrayIdentity struct {
	typ reflect.Type
	ptr uintptr
	len int
}

func valueAt(x any, depth int, seen map[goArrayIdentity]*PhpArray) (PhpValue, error) {
	switch v := x.(type) {
	case PhpValue:
		return v, nil
	case AsPhpValue:
		return v.AsPhpValue(), nil
	case nil:
		return PhpValue{}, nil
	case bool, string, int64, float64:
		return PhpValue{v}, nil
	case []byte:
		return PhpValue{string(v)}, nil
	case *PhpArray:
		if v != nil {
			return PhpValue{v}, nil
		}
		return PhpValue{}, nil
	case PhpArray:
		return PhpValue{&v}, nil
	case format.PhpNumber:
		if v.IsInt() {
			return PhpValue{v.Int64()}, nil
		}
		return PhpValue{v.Float64()}, nil
	}
	rv := reflect.ValueOf(x)
	switch rv.Kind() {
	case reflect.Bool:
		return PhpValue{rv.Bool()}, nil
	case reflect.String:
		return PhpValue{rv.String()}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return PhpValue{rv.Int()}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return Value(format.Uint64(rv.Uint())), nil
	case reflect.Float32, reflect.Float64:
		return PhpValue{rv.Float()}, nil
	case reflect.Slice, reflect.Array, reflect.Map:
		isMap := rv.Kind() == reflect.Map
		if isMap && rv.Type().Key().Kind() != reflect.String {
			return PhpValue{}, nil
		}
		var id goArrayIdentity
		if rv.Kind() != reflect.Array {
			id = goArrayIdentity{rv.Type(), rv.Pointer(), rv.Len()}
			if a := seen[id]; a != nil {
				return PhpValue{a}, nil
			}
		}
		if err := format.CheckArrayDepth(depth); err != nil {
			return PhpValue{}, err
		}
		a := NewArray()
		if id.ptr != 0 {
			if seen == nil {
				seen = make(map[goArrayIdentity]*PhpArray)
			}
			seen[id] = a
		}
		if isMap {
			keys := rv.MapKeys()
			slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
			for _, k := range keys {
				item, err := valueAt(rv.MapIndex(k).Interface(), depth+1, seen)
				if err != nil {
					return PhpValue{}, err
				}
				a.Insert(StringKey(k.String()), item)
			}
		} else {
			for i := range rv.Len() {
				item, err := valueAt(rv.Index(i).Interface(), depth+1, seen)
				if err != nil {
					return PhpValue{}, err
				}
				a.Append(item)
			}
		}
		return PhpValue{a}, nil
	}

	return PhpValue{}, nil
}

// Kind reports the PHP type, e.g. Value("x").Kind() == KindString.
func (v PhpValue) Kind() PhpKind {
	switch a := v.data.(type) {
	case bool:
		return KindBool
	case int64:
		return KindInt
	case float64:
		return KindFloat
	case string:
		return KindString
	case *PhpArray:
		if a.object {
			return KindObject
		}
		return KindArray
	default:
		return KindNull
	}
}

// Interface returns the stored PHP data (nil, bool, int64, float64, string or *PhpArray).
func (v PhpValue) Interface() any { return v.data }

// Array returns the ordered PHP array or stdClass, or nil for scalars.
func (v PhpValue) Array() *PhpArray { a, _ := v.data.(*PhpArray); return a }

// PhpKey is a comparable PHP array key, e.g. IntKey(3) or StringKey("name").
type PhpKey struct {
	num   int64
	str   string
	isInt bool
}

// PhpKeyRef is the same comparable key used for PHP array lookups.
type PhpKeyRef = PhpKey

// IntKey constructs a PHP int array key, e.g. IntKey(3).
func IntKey(k int64) PhpKey { return PhpKey{num: k, isInt: true} }

// StringKey constructs a PHP string key. PHP array assignment normalizes it on insertion.
func StringKey(k string) PhpKey { return PhpKey{str: k} }

// KeyFromString applies PHP array key normalization, e.g. "1" becomes IntKey(1).
func KeyFromString(k string) PhpKey {
	if len(k) <= len("-9223372036854775808") {
		if n, e := strconv.ParseInt(k, 10, 64); e == nil && strconv.FormatInt(n, 10) == k {
			return IntKey(n)
		}
	}
	return StringKey(k)
}

// IsInt reports whether this key is a PHP int key, as for IntKey(3).
func (k PhpKey) IsInt() bool { return k.isInt }

// Int64 returns the key's PHP int value, or zero for a string key.
func (k PhpKey) Int64() int64 { return k.num }

// String returns the PHP string cast of the key, e.g. IntKey(3).String() == "3".
func (k PhpKey) String() string {
	if k.isInt {
		return strconv.FormatInt(k.num, 10)
	}
	return k.str
}

// Entry is a PHP array key and value in iteration order, e.g. Entry{IntKey(0), Value(1)}.
type Entry struct {
	// Key is the PHP array key, e.g. IntKey(0).
	Key PhpKey
	// Value is the stored PHP array member, e.g. Value("x").
	Value PhpValue
}

// PhpArray stores PHP members in insertion order. The zero value is an empty PHP array.
// Use a pointer after insertion and Clone to copy the member table.
type PhpArray struct {
	entries   []Entry
	positions map[PhpKey]int
	maxInt    int64
	hasInt    bool
	object    bool
}

// NewArray constructs a PHP list, e.g. NewArray("x", 2).
func NewArray(items ...any) *PhpArray {
	a := new(PhpArray)
	for _, v := range items {
		a.Append(v)
	}
	return a
}

// NewObject constructs a PHP stdClass with ordered string properties, e.g. NewObject(Entry{StringKey("0"), Value(true)}).
func NewObject(entries ...Entry) *PhpArray {
	a := &PhpArray{object: true}
	for _, e := range entries {
		a.Insert(e.Key, e.Value)
	}
	return a
}

func (a *PhpArray) normalize(k PhpKey) PhpKey {
	if a.object {
		return StringKey(k.String())
	}
	if !k.isInt {
		return KeyFromString(k.str)
	}
	return k
}

// Insert implements PHP $array[$key] = $value and returns the previous member and whether it existed.
func (a *PhpArray) Insert(k PhpKey, x any) (PhpValue, bool) {
	k = a.normalize(k)
	v := Value(x)
	if i, ok := a.positions[k]; ok {
		old := a.entries[i].Value
		a.entries[i].Value = v
		return old, true
	}
	if a.positions == nil {
		a.positions = make(map[PhpKey]int)
	}
	a.positions[k] = len(a.entries)
	a.entries = append(a.entries, Entry{k, v})
	if k.isInt && (!a.hasInt || k.num > a.maxInt) {
		a.hasInt = true
		a.maxInt = k.num
	}
	return PhpValue{}, false
}

// Append implements PHP $array[] = $value and returns its integer key, starting at zero.
func (a *PhpArray) Append(x any) (int64, error) {
	var k int64
	if a.object {
		return 0, format.NewError(format.KindTypeError, "Cannot use object of type stdClass as array")
	}
	if a.hasInt {
		if a.maxInt == math.MaxInt64 {
			return 0, format.NewError(format.KindArrayIndexOverflow, "Cannot add element to the array as the next element is already occupied")
		}
		k = a.maxInt + 1
	}
	a.Insert(IntKey(k), x)
	return k, nil
}

// Get looks up a PHP array key without changing the array, distinguishing absent keys from null.
func (a *PhpArray) Get(k PhpKey) (PhpValue, bool) {
	if a != nil {
		if i, ok := a.positions[a.normalize(k)]; ok {
			return a.entries[i].Value, true
		}
	}
	return PhpValue{}, false
}

// Len returns the PHP count() of this array or property table.
func (a *PhpArray) Len() int {
	if a == nil {
		return 0
	}
	return len(a.entries)
}

// Entries snapshots the PHP foreach iteration order.
func (a *PhpArray) Entries() []Entry {
	if a == nil {
		return nil
	}
	return slices.Clone(a.entries)
}

// Clone copies the PHP array member table. Nested arrays and objects still share their pointers.
func (a *PhpArray) Clone() *PhpArray {
	if a == nil {
		return nil
	}
	b := &PhpArray{object: a.object}
	for _, e := range a.entries {
		b.Insert(e.Key, e.Value)
	}
	return b
}

// TryOwnedValue recursively copies PHP array tables and rejects recursion or excessive depth.
func TryOwnedValue(x any) (PhpValue, error) {
	seen := make(map[*PhpArray]*PhpArray)
	active := make(map[*PhpArray]bool)
	var copyAt func(PhpValue, int) (PhpValue, error)
	copyAt = func(v PhpValue, d int) (PhpValue, error) {
		a := v.Array()
		if a == nil {
			return v, nil
		}
		if err := format.CheckArrayDepth(d); err != nil {
			return PhpValue{}, err
		}
		if active[a] {
			return PhpValue{}, format.NewError(format.KindLimitExceeded, "recursive PHP array cannot be copied")
		}
		if b := seen[a]; b != nil {
			return Value(b), nil
		}
		b := &PhpArray{object: a.object}
		active[a] = true
		for _, e := range a.entries {
			n, err := copyAt(e.Value, d+1)
			if err != nil {
				return PhpValue{}, err
			}
			b.Insert(e.Key, n)
		}
		delete(active, a)
		seen[a] = b
		return Value(b), nil
	}
	v, err := TryValue(x)
	if err != nil {
		return PhpValue{}, err
	}
	return copyAt(v, 0)
}

func requireArray(x any, name string) (*PhpArray, error) {
	v, err := TryValue(x)
	if err != nil {
		return nil, err
	}
	if v.Kind() != KindArray {
		argument := "#1 ($array)"
		if name == "vprintf" {
			argument = "#2 ($values)"
		}
		return nil, format.NewError(format.KindTypeError, name+"(): Argument "+argument+" must be of type array, "+phpType(v)+" given")
	}
	return v.Array(), nil
}

// ArrayFilter implements PHP array_filter($array) with no callback, retaining truthy values and their keys.
func ArrayFilter(x any) (*PhpArray, error) {
	a, e := requireArray(x, "array_filter")
	if e != nil {
		return nil, e
	}
	b := NewArray()
	for _, item := range a.entries {
		if Boolval(item.Value) {
			b.Insert(item.Key, item.Value)
		}
	}
	return b, nil
}

// ArrayValues implements PHP array_values($array), renumbering entries from zero.
func ArrayValues(x any) (*PhpArray, error) {
	a, e := requireArray(x, "array_values")
	if e != nil {
		return nil, e
	}
	b := NewArray()
	for _, item := range a.entries {
		b.Append(item.Value)
	}
	return b, nil
}

// OffsetGet reads a PHP array or string offset. The second result is false for a missing or invalid offset.
func OffsetGet(x, key any) (PhpValue, bool) { return offset(x, key, false) }

func offset(x, key any, suppress bool) (PhpValue, bool) {
	v := Value(x)
	if explicit, ok := key.(PhpKey); ok {
		if v.Kind() == KindArray {
			return v.Array().Get(explicit)
		}
		if explicit.IsInt() {
			key = explicit.Int64()
		} else {
			key = explicit.String()
		}
	}
	k := Value(key)
	if v.Kind() == KindArray {
		switch data := k.data.(type) {
		case nil:
			return v.Array().Get(StringKey(""))
		case string:
			return v.Array().Get(StringKey(data))
		case int64, float64, bool:
			return v.Array().Get(IntKey(Intval(k)))
		}
	}
	if s, ok := v.data.(string); ok {
		if k.Array() != nil {
			return PhpValue{}, false
		}
		n := Intval(k)
		if text, ok := k.data.(string); ok {
			if suppress {
				if _, ok := format.FromNumericString(text); !ok {
					return PhpValue{}, false
				}
			}
			prefix, ok := format.NumericPrefix(text)
			if !ok || strings.ContainsAny(prefix, ".eE") {
				return PhpValue{}, false
			}
			offset, err := strconv.ParseInt(prefix, 10, 64)
			if err != nil {
				return PhpValue{}, false
			}
			n = offset
		}
		if n < 0 {
			n += int64(len(s))
		}
		if n >= 0 && n < int64(len(s)) {
			return Value(s[n : n+1]), true
		}
	}
	return PhpValue{}, false
}

// OffsetCoalesce implements PHP $value[$key] ?? $fallback, using the fallback for absent and null values.
func OffsetCoalesce(x, key, fallback any) PhpValue {
	if v, ok := offset(x, key, true); ok && v.Kind() != KindNull {
		return v
	}
	return Value(fallback)
}

// NumericBound coerces a PHP numeric argument, e.g. NumericBound("12") yields format.Int(12).
func NumericBound(x any) (format.PhpNumber, error) {
	v := Value(x)
	switch a := v.data.(type) {
	case int64:
		return format.Int(a), nil
	case float64:
		return format.Float(a), nil
	case string:
		if n, ok := format.FromNumericString(a); ok {
			return n, nil
		}
	}
	return format.Int(0), format.NewError(format.KindTypeError, fmt.Sprintf("expected a PHP numeric value, got kind %d", v.Kind()))
}
