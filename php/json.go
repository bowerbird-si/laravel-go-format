package php

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

// JSONFlags holds PHP json_encode() and json_decode() bitmask options.
type JSONFlags uint32

const (
	// JSONNone requests the default PHP JSON behavior.
	JSONNone JSONFlags = 0
	// JSONHexTag implements PHP JSON_HEX_TAG, escaping < and >.
	JSONHexTag JSONFlags = 1
	// JSONHexAmp implements PHP JSON_HEX_AMP, escaping &.
	JSONHexAmp JSONFlags = 2
	// JSONHexApos implements PHP JSON_HEX_APOS, escaping apostrophes.
	JSONHexApos JSONFlags = 4
	// JSONHexQuot implements PHP JSON_HEX_QUOT, escaping quotes.
	JSONHexQuot JSONFlags = 8
	// JSONForceObject implements PHP JSON_FORCE_OBJECT on lists.
	JSONForceObject JSONFlags = 16
	// JSONNumericCheck implements PHP JSON_NUMERIC_CHECK on numeric strings.
	JSONNumericCheck JSONFlags = 32
	// JSONUnescapedSlashes implements PHP JSON_UNESCAPED_SLASHES, preserving /.
	JSONUnescapedSlashes JSONFlags = 64
	// JSONPrettyPrint implements PHP JSON_PRETTY_PRINT using four spaces.
	JSONPrettyPrint JSONFlags = 128
	// JSONUnescapedUnicode implements PHP JSON_UNESCAPED_UNICODE for non-ASCII text.
	JSONUnescapedUnicode JSONFlags = 256
	// JSONPartialOutputOnError implements PHP JSON_PARTIAL_OUTPUT_ON_ERROR, e.g. NaN becomes 0.
	JSONPartialOutputOnError JSONFlags = 512
	// JSONPreserveZeroFraction implements PHP JSON_PRESERVE_ZERO_FRACTION, e.g. 1.0.
	JSONPreserveZeroFraction JSONFlags = 1024
	// JSONUnescapedLineTerminators implements PHP JSON_UNESCAPED_LINE_TERMINATORS for U+2028 and U+2029.
	JSONUnescapedLineTerminators JSONFlags = 2048
	// JSONInvalidUTF8Ignore implements PHP JSON_INVALID_UTF8_IGNORE, omitting malformed units.
	JSONInvalidUTF8Ignore JSONFlags = 1 << 20
	// JSONInvalidUTF8Substitute implements PHP JSON_INVALID_UTF8_SUBSTITUTE with U+FFFD.
	JSONInvalidUTF8Substitute JSONFlags = 1 << 21
	// JSONThrowOnError is PHP JSON_THROW_ON_ERROR. Go reports errors regardless of this bit.
	JSONThrowOnError JSONFlags = 1 << 22
	// JSONObjectAsArray implements PHP JSON_OBJECT_AS_ARRAY during decoding.
	JSONObjectAsArray JSONFlags = 1
	// JSONBigIntAsString implements PHP JSON_BIGINT_AS_STRING during decoding.
	JSONBigIntAsString JSONFlags = 2
	// JSONBlade contains the Laravel Blade @json HTML-escaping flags.
	JSONBlade = JSONHexTag | JSONHexAmp | JSONHexApos | JSONHexQuot
)

// Without removes PHP JSON flags, e.g. JSONBlade.Without(JSONHexTag).
func (f JSONFlags) Without(flags JSONFlags) JSONFlags { return f &^ flags }

// JSONEncode implements PHP json_encode() at depth 512, e.g. JSONEncode([]int{1}, JSONNone).
func JSONEncode(value any, flags JSONFlags) (string, error) { return JSONEncodeWith(value, flags, 512) }

// JSONEncodeWith implements PHP json_encode() with a signed 32-bit depth argument.
func JSONEncodeWith(value any, flags JSONFlags, depth int64) (string, error) {
	return JSONEncodeWithLimits(value, flags, depth, format.DefaultLimits())
}

// JSONEncodeWithLimits implements PHP json_encode() with ceilings on output bytes
// and total collection members, for example JSONEncodeWithLimits(nil, JSONNone, 512, format.DefaultLimits()).
// Native string-keyed maps are ordered lexically. Structs become objects with
// their exported fields, using Go field names in declaration order.
func JSONEncodeWithLimits(value any, flags JSONFlags, depth int64, limits Limits) (string, error) {
	e := jsonEncoder{flags: flags, depth: int(int32(depth)), out: jsonOutput{limits: limits}}
	if err := e.emit(value, 0); err != nil {
		return "", err
	}
	if e.out.err != nil {
		return "", e.out.err
	}
	return e.out.buf.String(), nil
}

// JSONEncodeBytes implements PHP json_encode() for arbitrary bytes, e.g. with JSONInvalidUTF8Ignore.
func JSONEncodeBytes(value []byte, flags JSONFlags) (string, error) {
	return JSONEncode(value, flags)
}

func jsonError(s string) error { return format.NewError(format.KindJSONException, s) }

type jsonOutput struct {
	buf    strings.Builder
	limits Limits
	err    error
}

func (w *jsonOutput) grow(n int) bool {
	if w.err != nil {
		return false
	}
	w.err = w.limits.CheckGrowth(w.buf.Len(), n)
	return w.err == nil
}
func (w *jsonOutput) Write(p []byte) (int, error) {
	if !w.grow(len(p)) {
		return 0, w.err
	}
	return w.buf.Write(p)
}
func (w *jsonOutput) writeString(s string) {
	if w.grow(len(s)) {
		w.buf.WriteString(s)
	}
}
func (w *jsonOutput) writeByte(b byte) {
	if w.grow(1) {
		w.buf.WriteByte(b)
	}
}
func (w *jsonOutput) writeRune(r rune) {
	if w.grow(utf8.RuneLen(r)) {
		w.buf.WriteRune(r)
	}
}

type jsonEncoder struct {
	out     jsonOutput
	flags   JSONFlags
	depth   int
	items   int
	parents map[*PhpArray]bool
	native  map[goArrayIdentity]bool
}

func (e *jsonEncoder) has(f JSONFlags) bool { return e.flags&f != 0 }
func (e *jsonEncoder) indent(level int) {
	if !e.has(JSONPrettyPrint) {
		return
	}
	n := 4 * level
	if !e.out.grow(1 + n) {
		return
	}
	e.out.buf.WriteByte('\n')
	const spaces = "                                "
	for n > 0 {
		width := min(n, len(spaces))
		e.out.buf.WriteString(spaces[:width])
		n -= width
	}
}

func (e *jsonEncoder) emit(value any, d int) error {
	if e.out.err != nil {
		return e.out.err
	}
	switch s := value.(type) {
	case PhpValue:
		return e.emit(s.data, d)
	case AsPhpValue:
		return e.emit(s.AsPhpValue(), d)
	case nil:
		e.out.writeString("null")
	case bool:
		e.out.writeString(strconv.FormatBool(s))
	case int64:
		e.out.writeString(strconv.FormatInt(s, 10))
	case float64:
		if math.IsInf(s, 0) || math.IsNaN(s) {
			if !e.has(JSONPartialOutputOnError) {
				return jsonError("Inf and NaN cannot be JSON encoded")
			}
			e.out.writeByte('0')
			break
		}
		t := general(s, 0, 'e')
		e.out.writeString(t)
		if e.has(JSONPreserveZeroFraction) && !strings.Contains(t, ".") {
			e.out.writeString(".0")
		}
	case string:
		if e.has(JSONNumericCheck) {
			if err := e.out.limits.CheckOutput(len(s)); err != nil {
				return err
			}
			if n, ok := format.FromNumericString(s); ok && !math.IsInf(n.Float64(), 0) {
				return e.emit(n, d)
			}
		}
		return quoteJSON(e, s, false)
	case []byte:
		if e.has(JSONNumericCheck) {
			// Limit the intermediate string used by the numeric parser.
			if err := e.out.limits.CheckOutput(len(s)); err != nil {
				return err
			}
			return e.emit(string(s), d)
		}
		return quoteJSON(e, s, false)
	case *PhpArray:
		if s == nil {
			e.out.writeString("null")
			break
		}
		return e.emitPHPArray(s, d)
	case PhpArray:
		return e.emitPHPArray(&s, d)
	case format.PhpNumber:
		if s.IsInt() {
			return e.emit(s.Int64(), d)
		}
		return e.emit(s.Float64(), d)
	default:
		return e.emitReflect(reflect.ValueOf(value), d)
	}
	return e.out.err
}

var (
	phpValueType    = reflect.TypeFor[PhpValue]()
	asPhpValueType  = reflect.TypeFor[AsPhpValue]()
	phpArrayType    = reflect.TypeFor[PhpArray]()
	phpArrayPtrType = reflect.TypeFor[*PhpArray]()
	phpNumberType   = reflect.TypeFor[format.PhpNumber]()
	bytesSliceType  = reflect.TypeFor[[]byte]()
)

func (e *jsonEncoder) emitReflect(v reflect.Value, d int) error {
	if e.out.err != nil {
		return e.out.err
	}
	if !v.IsValid() {
		e.out.writeString("null")
		return e.out.err
	}
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			e.out.writeString("null")
			return e.out.err
		}
		v = v.Elem()
	}
	t := v.Type()
	switch {
	case t == phpValueType:
		return e.emit(v.Interface().(PhpValue).data, d)
	case t == phpArrayPtrType:
		return e.emit(v.Interface().(*PhpArray), d)
	case t == phpArrayType:
		if v.CanAddr() {
			return e.emitPHPArray(v.Addr().Interface().(*PhpArray), d)
		}
		a := v.Interface().(PhpArray)
		return e.emitPHPArray(&a, d)
	case t == phpNumberType:
		return e.emit(v.Interface().(format.PhpNumber), d)
	case t == bytesSliceType:
		return e.emit(v.Bytes(), d)
	case t.Implements(asPhpValueType):
		if v.Kind() == reflect.Pointer && v.IsNil() {
			e.out.writeString("null")
			return e.out.err
		}
		if v.CanAddr() && reflect.PointerTo(t).Implements(asPhpValueType) {
			return e.emit(v.Addr().Interface().(AsPhpValue).AsPhpValue(), d)
		}
		return e.emit(v.Interface().(AsPhpValue).AsPhpValue(), d)
	}
	switch v.Kind() {
	case reflect.Bool:
		return e.emit(v.Bool(), d)
	case reflect.String:
		return e.emit(v.String(), d)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return e.emit(v.Int(), d)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return e.emit(format.Uint64(v.Uint()), d)
	case reflect.Float32, reflect.Float64:
		return e.emit(v.Float(), d)
	case reflect.Array, reflect.Slice:
		return e.emitNative(v, d)
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			return e.emitNative(v, d)
		}
		e.out.writeString("null")
	case reflect.Struct:
		return e.emitStruct(v, d)
	case reflect.Pointer:
		if !v.IsNil() && t.Elem().Kind() == reflect.Struct {
			id := goArrayIdentity{typ: t, ptr: v.Pointer()}
			if e.native[id] {
				return e.recursive()
			}
			if err := e.checkDepth(d); err != nil {
				return err
			}
			e.enterNative(id)
			defer delete(e.native, id)
			return e.emitStruct(v.Elem(), d)
		}
		e.out.writeString("null")
	default:
		e.out.writeString("null")
	}
	return e.out.err
}

func (e *jsonEncoder) checkDepth(d int) error {
	if !e.has(JSONPartialOutputOnError) && d >= e.depth {
		return jsonError("Maximum stack depth exceeded")
	}
	// PHP partial output ignores the supplied depth. Apply a hard safety ceiling
	// even in that mode or when the caller asks for a very high depth.
	if d >= 8192 {
		return format.NewError(format.KindLimitExceeded, "PHP array nesting limit exceeded")
	}
	return nil
}

func (e *jsonEncoder) checkContainer(d, n int, object bool) error {
	if err := e.checkDepth(d); err != nil {
		return err
	}
	if e.out.limits.MaxCollectionItems < 0 || n > e.out.limits.MaxCollectionItems-e.items {
		return format.NewError(format.KindLimitExceeded, "JSON collection item limit exceeded")
	}
	// Every container needs two delimiters, and each entry needs a value
	// and (except the first) a separator. Objects also need a quoted key and colon.
	if !e.out.grow(2) {
		return e.out.err
	}
	if n > 0 {
		perItem := 2
		if object {
			perItem = 5
		}
		remaining := e.out.limits.MaxOutputBytes - e.out.buf.Len()
		// 1 + perItem*n, written this way to avoid overflow.
		if n > (remaining-1)/perItem {
			return format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
		}
	}
	e.items += n
	return nil
}

func (e *jsonEncoder) recursive() error {
	if !e.has(JSONPartialOutputOnError) {
		return jsonError("Recursion detected")
	}
	e.out.writeString("null")
	return e.out.err
}

func (e *jsonEncoder) member(d, i int, list bool, key string) error {
	if i > 0 {
		e.out.writeByte(',')
	}
	e.indent(d + 1)
	if !list {
		if err := quoteJSON(e, key, true); err != nil {
			return err
		}
		e.out.writeByte(':')
		if e.has(JSONPrettyPrint) {
			e.out.writeByte(' ')
		}
	}
	return e.out.err
}

func (e *jsonEncoder) open(list bool) {
	if list {
		e.out.writeByte('[')
	} else {
		e.out.writeByte('{')
	}
}

func (e *jsonEncoder) close(d, n int, list bool) error {
	if n > 0 {
		e.indent(d)
	}
	if list {
		e.out.writeByte(']')
	} else {
		e.out.writeByte('}')
	}
	return e.out.err
}

func (e *jsonEncoder) emitPHPArray(a *PhpArray, d int) error {
	if e.parents[a] {
		return e.recursive()
	}
	object := a.object || e.has(JSONForceObject)
	if err := e.checkContainer(d, len(a.entries), object); err != nil {
		return err
	}
	list := !object
	if list {
		for i, item := range a.entries {
			if item.Key != IntKey(int64(i)) {
				list = false
				break
			}
		}
	}
	if e.parents == nil {
		e.parents = make(map[*PhpArray]bool)
	}
	e.parents[a] = true
	defer delete(e.parents, a)
	e.open(list)
	for i, item := range a.entries {
		key := ""
		if !list {
			key = item.Key.String()
		}
		if err := e.member(d, i, list, key); err != nil {
			return err
		}
		if err := e.emit(item.Value, d+1); err != nil {
			return err
		}
	}
	return e.close(d, len(a.entries), list)
}

func (e *jsonEncoder) emitNative(v reflect.Value, d int) error {
	n := v.Len()
	isMap := v.Kind() == reflect.Map
	id := goArrayIdentity{}
	if v.Kind() != reflect.Array && n > 0 {
		id = goArrayIdentity{v.Type(), v.Pointer(), n}
		if e.native[id] {
			return e.recursive()
		}
	}
	object := e.has(JSONForceObject)
	if err := e.checkContainer(d, n, object); err != nil {
		return err
	}
	if id.ptr != 0 {
		e.enterNative(id)
		defer delete(e.native, id)
	}
	list := !object
	var keys []reflect.Value
	if isMap {
		keys = v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		for i, key := range keys {
			if KeyFromString(key.String()) != IntKey(int64(i)) {
				list = false
				break
			}
		}
	}
	e.open(list)
	for i := range n {
		key := ""
		if isMap {
			key = keys[i].String()
		} else if !list {
			key = strconv.Itoa(i)
		}
		if err := e.member(d, i, list, key); err != nil {
			return err
		}
		item := reflect.Value{}
		if isMap {
			item = v.MapIndex(keys[i])
		} else {
			item = v.Index(i)
		}
		if err := e.emitReflect(item, d+1); err != nil {
			return err
		}
	}
	return e.close(d, n, list)
}

func (e *jsonEncoder) enterNative(id goArrayIdentity) {
	if e.native == nil {
		e.native = make(map[goArrayIdentity]bool)
	}
	e.native[id] = true
}

func (e *jsonEncoder) emitStruct(v reflect.Value, d int) error {
	if err := e.checkDepth(d); err != nil {
		return err
	}
	n := 0
	typ := v.Type()
	for i := range v.NumField() {
		if v.Field(i).CanInterface() {
			n++
		}
	}
	if err := e.checkContainer(d, n, true); err != nil {
		return err
	}
	e.open(false)
	j := 0
	for i := range v.NumField() {
		item := v.Field(i)
		if !item.CanInterface() {
			continue
		}
		if err := e.member(d, j, false, typ.Field(i).Name); err != nil {
			return err
		}
		if err := e.emitReflect(item, d+1); err != nil {
			return err
		}
		j++
	}
	return e.close(d, n, false)
}

type jsonText interface{ string | []byte }

func validJSONText[T jsonText](s T) bool {
	switch value := any(s).(type) {
	case string:
		return utf8.ValidString(value)
	case []byte:
		return utf8.Valid(value)
	}
	return false
}

func decodeJSONRune[T jsonText](s T) (rune, int) {
	switch value := any(s).(type) {
	case string:
		return utf8.DecodeRuneInString(value)
	case []byte:
		return utf8.DecodeRune(value)
	}
	return utf8.RuneError, 0
}

func quoteJSON[T jsonText](e *jsonEncoder, s T, key bool) error {
	ignore, sub := e.has(JSONInvalidUTF8Ignore), e.has(JSONInvalidUTF8Substitute)
	if !ignore && !sub && !validJSONText(s) {
		if !e.has(JSONPartialOutputOnError) {
			return jsonError("Malformed UTF-8 characters, possibly incorrectly encoded")
		}
		if key {
			e.out.writeString(`""`)
		} else {
			e.out.writeString("null")
		}
		return nil
	}
	e.out.writeByte('"')
	for len(s) > 0 {
		if e.out.err != nil {
			return e.out.err
		}
		r, n := decodeJSONRune(s)
		if r == utf8.RuneError && n == 1 {
			n = malformedWidth(s)
			s = s[n:]
			if ignore {
				continue
			}
		} else {
			s = s[n:]
		}
		var t string
		switch {
		case r == '<' && e.has(JSONHexTag):
			t = `\u003C`
		case r == '>' && e.has(JSONHexTag):
			t = `\u003E`
		case r == '&' && e.has(JSONHexAmp):
			t = `\u0026`
		case r == '\'' && e.has(JSONHexApos):
			t = `\u0027`
		case r == '"' && e.has(JSONHexQuot):
			t = `\u0022`
		case r == '/' && !e.has(JSONUnescapedSlashes):
			t = `\/`
		case r == '"':
			t = `\"`
		case r == '\\':
			t = `\\`
		case r == '\n':
			t = `\n`
		case r == '\r':
			t = `\r`
		case r == '\t':
			t = `\t`
		case r == '\b':
			t = `\b`
		case r == '\f':
			t = `\f`
		default:
			if r < 32 || r > 127 && !e.has(JSONUnescapedUnicode) || (r == 0x2028 || r == 0x2029) && !e.has(JSONUnescapedLineTerminators) {
				if r > 0xffff {
					a, b := utf16.EncodeRune(r)
					fmt.Fprintf(&e.out, "\\u%04x\\u%04x", a, b)
				} else {
					fmt.Fprintf(&e.out, "\\u%04x", r)
				}
			} else {
				e.out.writeRune(r)
			}
		}
		e.out.writeString(t)
	}
	e.out.writeByte('"')
	return nil
}
func malformedWidth[T jsonText](s T) int {
	n := 1
	switch b := s[0]; {
	case b >= 0xc2 && b <= 0xdf:
		n = 2
	case b >= 0xe0 && b <= 0xef:
		n = 3
	case b >= 0xf0 && b <= 0xf4:
		n = 4
	}
	i := 1
	for i < min(n, len(s)) && s[i]&0xc0 == 0x80 {
		i++
	}
	return i
}

// JSONDecode implements PHP json_decode(), returning ordered objects by default.
// Use JSONDecodeWith to select associative arrays, depth and flags.
func JSONDecode(text string) (PhpValue, error) { return JSONDecodeWith(text, false, 512, JSONNone) }

// JSONDecodeWith implements PHP json_decode($json, $associative, $depth, $flags).
func JSONDecodeWith(text string, associative bool, depth int64, flags JSONFlags) (PhpValue, error) {
	if depth < 1 {
		return PhpValue{}, format.InvalidArgument("json_decode(): Argument #3 ($depth) must be greater than 0")
	}
	if depth > math.MaxInt32 {
		return PhpValue{}, format.InvalidArgument("json_decode(): Argument #3 ($depth) must be less than 2147483647")
	}
	if !utf8.ValidString(text) {
		if flags&(JSONInvalidUTF8Ignore|JSONInvalidUTF8Substitute) == 0 {
			return PhpValue{}, jsonError("Malformed UTF-8 characters, possibly incorrectly encoded")
		}
		var b strings.Builder
		for len(text) > 0 {
			r, n := utf8.DecodeRuneInString(text)
			if r == utf8.RuneError && n == 1 {
				n = malformedWidth(text)
				if flags&JSONInvalidUTF8Ignore == 0 {
					b.WriteRune(r)
				}
			} else {
				b.WriteString(text[:n])
			}
			text = text[n:]
		}
		text = b.String()
	}
	if invalidSurrogate(text) {
		return PhpValue{}, jsonError("Single unpaired UTF-16 surrogate in unicode escape")
	}
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	out, err := decodeJSON(d, 1, depth, associative || flags&JSONObjectAsArray != 0, flags)
	if err != nil {
		return PhpValue{}, err
	}
	if _, err = d.Token(); err != io.EOF {
		return PhpValue{}, jsonError("Syntax error")
	}
	return out, nil
}
func invalidSurrogate(s string) bool {
	in := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			in = !in
		case '\\':
			if !in || i+1 >= len(s) {
				continue
			}
			i++
			if s[i] != 'u' || i+4 >= len(s) {
				continue
			}
			u, e := strconv.ParseUint(s[i+1:i+5], 16, 16)
			if e != nil {
				continue
			}
			i += 4
			if u >= 0xdc00 && u <= 0xdfff {
				return true
			}
			if u >= 0xd800 && u <= 0xdbff {
				if i+6 >= len(s) || s[i+1:i+3] != `\u` {
					return true
				}
				l, e := strconv.ParseUint(s[i+3:i+7], 16, 16)
				if e != nil || l < 0xdc00 || l > 0xdfff {
					return true
				}
				i += 6
			}
		}
	}
	return false
}
func decodeJSON(d *json.Decoder, level, depth int64, assoc bool, flags JSONFlags) (PhpValue, error) {
	tok, e := d.Token()
	if e != nil {
		return PhpValue{}, jsonError("Syntax error")
	}
	switch v := tok.(type) {
	case json.Delim:
		if v != '{' && v != '[' {
			return PhpValue{}, jsonError("Syntax error")
		}
		if level >= depth {
			return PhpValue{}, jsonError("Maximum stack depth exceeded")
		}
		a := NewArray()
		if v == '{' && !assoc {
			a = NewObject()
		}
		for d.More() {
			var k string
			if v == '{' {
				t, e := d.Token()
				key, ok := t.(string)
				if e != nil || !ok {
					return PhpValue{}, jsonError("Syntax error")
				}
				if !assoc && strings.HasPrefix(key, "\x00") {
					return PhpValue{}, jsonError("The decoded property name is invalid")
				}
				k = key
			}
			item, e := decodeJSON(d, level+1, depth, assoc, flags)
			if e != nil {
				return PhpValue{}, e
			}
			if v == '{' {
				a.Insert(StringKey(k), item)
			} else {
				a.Append(item)
			}
		}
		if _, e := d.Token(); e != nil {
			return PhpValue{}, jsonError("Syntax error")
		}
		return Value(a), nil
	case json.Number:
		s := string(v)
		if n, e := v.Int64(); e == nil {
			return Value(n), nil
		}
		if flags&JSONBigIntAsString != 0 && !strings.ContainsAny(s, ".eE") {
			return Value(s), nil
		}
		f, _ := v.Float64()
		return Value(f), nil
	default:
		return Value(tok), nil
	}
}
