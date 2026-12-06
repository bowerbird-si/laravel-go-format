// Package conftest loads and validates PHP conformance fixtures synced from
// bowerbird-si/laravel-rust-format under testdata/conformance.
package conftest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Runtimes lists the three PHP/ICU matrices verified by conformance tests.
var Runtimes = []string{"php8.4-icu72", "php8.4-icu76", "php8.5-icu76"}

// Runtime identifies the PHP and ICU major/minor version of an expected fixture set.
type Runtime struct {
	Name     string
	PHPMajor int
	PHPMinor int
	ICUMajor int
}

func parseRuntime(name string) (Runtime, error) {
	rest, ok := strings.CutPrefix(name, "php")
	if !ok {
		return Runtime{}, fmt.Errorf("invalid runtime name %q", name)
	}
	phpPart, icuPart, ok := strings.Cut(rest, "-icu")
	if !ok {
		return Runtime{}, fmt.Errorf("invalid runtime name %q", name)
	}
	majStr, minStr, ok := strings.Cut(phpPart, ".")
	if !ok {
		return Runtime{}, fmt.Errorf("invalid runtime name %q", name)
	}
	maj, err1 := strconv.Atoi(majStr)
	min, err2 := strconv.Atoi(minStr)
	icu, err3 := strconv.Atoi(icuPart)
	if err1 != nil || err2 != nil || err3 != nil {
		return Runtime{}, fmt.Errorf("invalid runtime numbers in %q", name)
	}
	return Runtime{Name: name, PHPMajor: maj, PHPMinor: min, ICUMajor: icu}, nil
}

// Kind identifies a decoded conformance fixture value.
type Kind int

const (
	KindNull Kind = iota
	KindBool
	KindInt
	KindFloat
	KindString
	KindList
	KindMap
	KindDate
	KindError
)

// MapKey holds a PHP ordered-array key (either int64 or string).
type MapKey struct {
	IsInt  bool
	IntVal int64
	StrVal string
}

// IntKey constructs an integer MapKey.
func IntKey(v int64) MapKey { return MapKey{IsInt: true, IntVal: v} }

// StrKey constructs a string MapKey.
func StrKey(v string) MapKey { return MapKey{StrVal: v} }

// MapEntry is one ordered key/value entry in a PHP array fixture.
type MapEntry struct {
	Key MapKey
	Val V
}

// V is a decoded value from the tagged PHP conformance JSON format.
type V struct {
	Kind     Kind
	BoolVal  bool
	IntVal   int64
	FloatVal float64
	StrVal   string
	ListVal  []V
	MapVal   []MapEntry
	ErrClass string
	ErrMsg   string
}

// Null returns a null V.
func Null() V { return V{Kind: KindNull} }

// Bool returns a boolean V.
func Bool(b bool) V { return V{Kind: KindBool, BoolVal: b} }

// Int returns an integer V.
func Int(v int64) V { return V{Kind: KindInt, IntVal: v} }

// Float returns a float64 V.
func Float(v float64) V { return V{Kind: KindFloat, FloatVal: v} }

// Str returns a string V.
func Str(s string) V { return V{Kind: KindString, StrVal: s} }

// List returns a list V.
func List(items []V) V { return V{Kind: KindList, ListVal: items} }

// Map returns an ordered map V.
func Map(entries []MapEntry) V { return V{Kind: KindMap, MapVal: entries} }

// Date returns an RFC 9557 date text V.
func Date(s string) V { return V{Kind: KindDate, StrVal: s} }

// Err returns a PHP exception V matching class.
func Err(class, message string) V { return V{Kind: KindError, ErrClass: class, ErrMsg: message} }

// StrMust returns StrVal or panics.
func (v V) StrMust() string {
	if v.Kind != KindString {
		panic(fmt.Sprintf("expected string, got %s", v.Show()))
	}
	return v.StrVal
}

// IntMust returns IntVal or panics.
func (v V) IntMust() int64 {
	if v.Kind != KindInt {
		panic(fmt.Sprintf("expected int, got %s", v.Show()))
	}
	return v.IntVal
}

// FloatMust returns FloatVal (or float64(IntVal)) or panics.
func (v V) FloatMust() float64 {
	switch v.Kind {
	case KindFloat:
		return v.FloatVal
	case KindInt:
		return float64(v.IntVal)
	default:
		panic(fmt.Sprintf("expected float, got %s", v.Show()))
	}
}

// BoolMust returns BoolVal or panics.
func (v V) BoolMust() bool {
	if v.Kind != KindBool {
		panic(fmt.Sprintf("expected bool, got %s", v.Show()))
	}
	return v.BoolVal
}

// IsNull reports whether v is KindNull.
func (v V) IsNull() bool { return v.Kind == KindNull }

// NumberMust converts an int, float, or numeric string V to format.PhpNumber.
func (v V) NumberMust() format.PhpNumber {
	switch v.Kind {
	case KindInt:
		return format.Int(v.IntVal)
	case KindFloat:
		return format.Float(v.FloatVal)
	case KindString:
		n, ok := format.FromNumericString(v.StrVal)
		if !ok {
			panic(fmt.Sprintf("not numeric: %q", v.StrVal))
		}
		return n
	default:
		panic(fmt.Sprintf("expected number, got %s", v.Show()))
	}
}

// Get looks up a string key in a KindMap value.
func (v V) Get(key string) (V, bool) {
	if v.Kind != KindMap {
		return V{}, false
	}
	for _, entry := range v.MapVal {
		if !entry.Key.IsInt && entry.Key.StrVal == key {
			return entry.Val, true
		}
	}
	return V{}, false
}

// SameAs compares two V values using PHP conformance equality (exact float bits, NaN==NaN, exact error class and message).
func (v V) SameAs(other V) bool {
	if v.Kind != other.Kind {
		return false
	}
	switch v.Kind {
	case KindNull:
		return true
	case KindBool:
		return v.BoolVal == other.BoolVal
	case KindInt:
		return v.IntVal == other.IntVal
	case KindFloat:
		if math.IsNaN(v.FloatVal) && math.IsNaN(other.FloatVal) {
			return true
		}
		return math.Float64bits(v.FloatVal) == math.Float64bits(other.FloatVal)
	case KindString, KindDate:
		return v.StrVal == other.StrVal
	case KindList:
		if len(v.ListVal) != len(other.ListVal) {
			return false
		}
		for i := range v.ListVal {
			if !v.ListVal[i].SameAs(other.ListVal[i]) {
				return false
			}
		}
		return true
	case KindMap:
		if len(v.MapVal) != len(other.MapVal) {
			return false
		}
		for i := range v.MapVal {
			if v.MapVal[i].Key != other.MapVal[i].Key || !v.MapVal[i].Val.SameAs(other.MapVal[i].Val) {
				return false
			}
		}
		return true
	case KindError:
		return v.ErrClass == other.ErrClass && v.ErrMsg == other.ErrMsg
	default:
		return false
	}
}

// Show formats v clearly for test failure messages, escaping invisible runes.
func (v V) Show() string {
	switch v.Kind {
	case KindNull:
		return "null"
	case KindBool:
		return strconv.FormatBool(v.BoolVal)
	case KindInt:
		return fmt.Sprintf("int(%d)", v.IntVal)
	case KindFloat:
		return fmt.Sprintf("float(%v bits=%016x)", v.FloatVal, math.Float64bits(v.FloatVal))
	case KindString:
		return fmt.Sprintf("str(%+q)", v.StrVal)
	case KindDate:
		return fmt.Sprintf("date(%q)", v.StrVal)
	case KindError:
		return fmt.Sprintf("error(%s: %s)", v.ErrClass, v.ErrMsg)
	case KindList:
		parts := make([]string, len(v.ListVal))
		for i, item := range v.ListVal {
			parts[i] = item.Show()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case KindMap:
		parts := make([]string, len(v.MapVal))
		for i, entry := range v.MapVal {
			if entry.Key.IsInt {
				parts[i] = fmt.Sprintf("%d=>%s", entry.Key.IntVal, entry.Val.Show())
			} else {
				parts[i] = fmt.Sprintf("%+q=>%s", entry.Key.StrVal, entry.Val.Show())
			}
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return "unknown"
	}
}

func decodeValue(raw any) (V, error) {
	switch x := raw.(type) {
	case nil:
		return Null(), nil
	case bool:
		return Bool(x), nil
	case json.Number:
		s := x.String()
		if !strings.ContainsAny(s, ".eE") {
			if i, err := strconv.ParseInt(s, 10, 64); err == nil {
				return Int(i), nil
			}
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return V{}, err
		}
		return Float(f), nil
	case string:
		return Str(x), nil
	case []any:
		items := make([]V, len(x))
		for i, elem := range x {
			v, err := decodeValue(elem)
			if err != nil {
				return V{}, err
			}
			items[i] = v
		}
		return List(items), nil
	case map[string]any:
		tag, _ := x["t"].(string)
		switch tag {
		case "float":
			if bitsStr, ok := x["bits"].(string); ok && bitsStr != "" {
				bits, err := strconv.ParseUint(bitsStr, 16, 64)
				if err != nil {
					return V{}, err
				}
				return Float(math.Float64frombits(bits)), nil
			}
			vs, _ := x["v"].(string)
			switch vs {
			case "NAN":
				return Float(math.NaN()), nil
			case "INF":
				return Float(math.Inf(1)), nil
			case "-INF":
				return Float(math.Inf(-1)), nil
			case "-0":
				return Float(math.Copysign(0, -1)), nil
			default:
				f, err := strconv.ParseFloat(vs, 64)
				if err != nil {
					return V{}, err
				}
				return Float(f), nil
			}
		case "int":
			vs, _ := x["v"].(string)
			i, err := strconv.ParseInt(vs, 10, 64)
			if err != nil {
				return V{}, err
			}
			return Int(i), nil
		case "map":
			pairs, ok := x["v"].([]any)
			if !ok {
				return V{}, fmt.Errorf("map tag missing pair slice")
			}
			entries := make([]MapEntry, len(pairs))
			for i, p := range pairs {
				pair, ok := p.([]any)
				if !ok || len(pair) != 2 {
					return V{}, fmt.Errorf("invalid map pair %#v", p)
				}
				var k MapKey
				switch rawKey := pair[0].(type) {
				case string:
					k = StrKey(rawKey)
				case json.Number:
					ki, err := strconv.ParseInt(rawKey.String(), 10, 64)
					if err != nil {
						return V{}, err
					}
					k = IntKey(ki)
				default:
					return V{}, fmt.Errorf("invalid map key %T", pair[0])
				}
				val, err := decodeValue(pair[1])
				if err != nil {
					return V{}, err
				}
				entries[i] = MapEntry{Key: k, Val: val}
			}
			return Map(entries), nil
		case "date":
			vs, _ := x["v"].(string)
			return Date(vs), nil
		case "error":
			cls, _ := x["class"].(string)
			msg, _ := x["message"].(string)
			return Err(cls, msg), nil
		default:
			return V{}, fmt.Errorf("unknown tagged object %q", tag)
		}
	default:
		return V{}, fmt.Errorf("unsupported JSON type %T", raw)
	}
}

// Case is a single PHP conformance test case with expected output.
type Case struct {
	ID   string
	Func string
	Args []V
	Now  string
	Out  V
}

// Arg returns argument index or panics with case context.
func (c *Case) Arg(index int) V {
	if index < 0 || index >= len(c.Args) {
		panic(fmt.Sprintf("%s: missing argument %d", c.ID, index))
	}
	return c.Args[index]
}

// Opt returns argument index if present and non-null.
func (c *Case) Opt(index int) (V, bool) {
	if index < 0 || index >= len(c.Args) || c.Args[index].IsNull() {
		return V{}, false
	}
	return c.Args[index], true
}

// GroupSet is one runtime's loaded cases for a group.
type GroupSet struct {
	Runtime Runtime
	Cases   []Case
}

// ConformanceRoot returns the absolute path to testdata/conformance in this module.
func ConformanceRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("conftest: unable to resolve caller path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "conformance"))
}

func readJSON(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc, nil
}

// LoadGroup loads and validates all three PHP runtimes for group.
func LoadGroup(t *testing.T, group string) []GroupSet {
	t.Helper()
	root := ConformanceRoot()
	caseFile := filepath.Join(root, "cases", group+".json")
	caseDoc, err := readJSON(caseFile)
	if err != nil {
		t.Fatalf("load cases %s: %v", group, err)
	}
	rawCases, _ := caseDoc["cases"].([]any)
	required := make([]string, 0, len(rawCases))
	seen := make(map[string]struct{}, len(rawCases))
	for _, rc := range rawCases {
		m, _ := rc.(map[string]any)
		id, _ := m["id"].(string)
		if _, dup := seen[id]; dup {
			t.Fatalf("%s: duplicate case id %q", caseFile, id)
		}
		seen[id] = struct{}{}
		required = append(required, id)
	}
	slices.Sort(required)
	if len(required) == 0 {
		t.Fatalf("%s defines no cases", caseFile)
	}

	sets := make([]GroupSet, 0, len(Runtimes))
	for _, rtName := range Runtimes {
		rt, err := parseRuntime(rtName)
		if err != nil {
			t.Fatal(err)
		}
		expFile := filepath.Join(root, "expected", rtName, group+".json")
		expDoc, err := readJSON(expFile)
		if err != nil {
			t.Fatalf("load expected %s/%s: %v", rtName, group, err)
		}
		expRaw, _ := expDoc["cases"].([]any)
		actualIDs := make([]string, 0, len(expRaw))
		cases := make([]Case, 0, len(expRaw))
		for _, rc := range expRaw {
			m, _ := rc.(map[string]any)
			id, _ := m["id"].(string)
			fn, _ := m["fn"].(string)
			now, _ := m["now"].(string)
			actualIDs = append(actualIDs, id)
			var args []V
			if rawArgs, ok := m["args"].([]any); ok {
				args = make([]V, len(rawArgs))
				for i, a := range rawArgs {
					v, err := decodeValue(a)
					if err != nil {
						t.Fatalf("%s/%s arg %d: %v", group, id, i, err)
					}
					args[i] = v
				}
			}
			out, err := decodeValue(m["out"])
			if err != nil {
				t.Fatalf("%s/%s out: %v", group, id, err)
			}
			cases = append(cases, Case{ID: id, Func: fn, Args: args, Now: now, Out: out})
		}
		slices.Sort(actualIDs)
		if !slices.Equal(actualIDs, required) {
			t.Fatalf("%s: case ID mismatch with %s", expFile, caseFile)
		}
		sets = append(sets, GroupSet{Runtime: rt, Cases: cases})
	}
	return sets
}

// RunGroup runs every case in group across all three PHP/ICU runtimes.
func RunGroup(t *testing.T, group string, run func(c *Case, rt Runtime) (V, error)) {
	t.Helper()
	RunGroupWhere(t, group, nil, run)
}

// RunGroupWhere runs selected cases in group across all three PHP/ICU runtimes.
func RunGroupWhere(t *testing.T, group string, include func(c *Case) bool, run func(c *Case, rt Runtime) (V, error)) {
	t.Helper()
	sets := LoadGroup(t, group)
	var b strings.Builder
	total, failed := 0, 0
	const maxShown = 40
	for _, set := range sets {
		for i := range set.Cases {
			c := &set.Cases[i]
			if include != nil && !include(c) {
				continue
			}
			total++
			got, err := run(c, set.Runtime)
			if err != nil {
				failed++
				if failed <= maxShown {
					fmt.Fprintf(&b, "  [%s] %s/%s %s\n      expected %s\n      error    %v\n",
						set.Runtime.Name, group, c.ID, c.Func, c.Out.Show(), err)
				}
				continue
			}
			if !got.SameAs(c.Out) {
				failed++
				if failed <= maxShown {
					fmt.Fprintf(&b, "  [%s] %s/%s %s\n      expected %s\n      got      %s\n",
						set.Runtime.Name, group, c.ID, c.Func, c.Out.Show(), got.Show())
				}
			}
		}
	}
	if failed > 0 {
		extra := ""
		if failed > maxShown {
			extra = fmt.Sprintf("\n  ... and %d more failures", failed-maxShown)
		}
		t.Fatalf("%d of %d %s cases differ from PHP:\n%s%s", failed, total, group, b.String(), extra)
	}
}
