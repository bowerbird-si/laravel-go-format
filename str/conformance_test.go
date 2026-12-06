package str

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	cf "github.com/bowerbird-si/laravel-go-format/internal/conftest"
)

func TestConformance(t *testing.T) {
	for _, group := range []string{"str_ascii", "str_case", "str_plural", "str_search", "str_transform", "str_pattern", "str_stringable"} {
		t.Run(group, func(t *testing.T) {
			n := 0
			cf.RunGroup(t, group, func(c *cf.Case, rt cf.Runtime) (cf.V, error) {
				n++
				return runFixture(c, rt)
			})
			t.Logf("%d case/runtime assertions", n)
		})
	}
}

type args []cf.V

func (a args) v(i int) cf.V {
	if i >= len(a) {
		return cf.Null()
	}
	return a[i]
}
func (a args) s(i int, def ...string) string {
	v := a.v(i)
	if v.IsNull() {
		return arg(def, "")
	}
	return v.StrMust()
}
func (a args) i(i int, def ...int) int {
	v := a.v(i)
	if v.IsNull() {
		return arg(def, 0)
	}
	return int(v.IntMust())
}
func (a args) b(i int, def ...bool) bool {
	v := a.v(i)
	if v.IsNull() {
		return arg(def, false)
	}
	return v.BoolMust()
}
func (a args) optionalInt(i int) []int {
	if a.v(i).IsNull() {
		return nil
	}
	return []int{a.i(i)}
}
func (a args) optionalString(i int) []string {
	if a.v(i).IsNull() {
		return nil
	}
	return []string{a.s(i)}
}
func (a args) ptr(i int) *string { return strPtr(a.v(i)) }
func strPtr(v cf.V) *string {
	if v.IsNull() {
		return nil
	}
	s := v.StrMust()
	return &s
}
func ss(v cf.V) []string {
	if v.IsNull() {
		return nil
	}
	if v.Kind == cf.KindString {
		return []string{v.StrVal}
	}
	out := make([]string, len(v.ListVal))
	for i, x := range v.ListVal {
		out[i] = x.StrMust()
	}
	return out
}
func pp(v cf.V) []*string {
	out := make([]*string, len(v.ListVal))
	for i, x := range v.ListVal {
		out[i] = strPtr(x)
	}
	return out
}
func list(v []string) cf.V {
	out := make([]cf.V, len(v))
	for i, s := range v {
		out[i] = cf.Str(s)
	}
	return cf.List(out)
}
func bools(v ...bool) cf.V {
	out := make([]cf.V, len(v))
	for i, b := range v {
		out[i] = cf.Bool(b)
	}
	return cf.List(out)
}
func plain(v cf.V) any {
	switch v.Kind {
	case cf.KindNull:
		return nil
	case cf.KindString:
		return v.StrVal
	case cf.KindBool:
		return v.BoolVal
	case cf.KindInt:
		return v.IntVal
	case cf.KindFloat:
		return v.FloatVal
	case cf.KindList:
		return v.ListVal
	case cf.KindMap:
		return v.MapVal
	}
	panic(v.Show())
}
func value(x any) cf.V {
	switch v := x.(type) {
	case nil:
		return cf.Null()
	case bool:
		return cf.Bool(v)
	case int:
		return cf.Int(int64(v))
	case int64:
		return cf.Int(v)
	case float64:
		return cf.Float(v)
	case string:
		return cf.Str(v)
	case Stringable:
		return cf.Str(v.String())
	case *string:
		if v == nil {
			return cf.Null()
		}
		return cf.Str(*v)
	case []string:
		return list(v)
	case []any:
		l := make([]cf.V, len(v))
		for i, x := range v {
			l[i] = value(x)
		}
		return cf.List(l)
	}
	panic(fmt.Sprintf("unhandled value %T", x))
}
func mapKey(k cf.MapKey) string {
	if k.IsInt {
		return strconv.FormatInt(k.IntVal, 10)
	}
	return k.StrVal
}
func dictionary(v cf.V) [][2]string {
	if v.IsNull() {
		return nil
	}
	out := make([][2]string, 0, len(v.ListVal)+len(v.MapVal))
	for _, p := range v.ListVal {
		out = append(out, [2]string{p.ListVal[0].StrMust(), p.ListVal[1].StrMust()})
	}
	for _, p := range v.MapVal {
		out = append(out, [2]string{mapKey(p.Key), p.Val.StrMust()})
	}
	return out
}
func swapMap(v cf.V) map[string]string {
	m := map[string]string{}
	for _, p := range dictionary(v) {
		m[p[0]] = p[1]
	}
	return m
}
func number(v cf.V) format.PhpNumber {
	switch v.Kind {
	case cf.KindList:
		return format.Int(int64(len(v.ListVal)))
	case cf.KindMap:
		return format.Int(int64(len(v.MapVal)))
	default:
		return v.NumberMust()
	}
}
func checked[T any](x T, err error) (cf.V, error) {
	if err != nil {
		return cf.Err("ValueError", err.Error()), nil
	}
	return value(x), nil
}
func strHex(s string) cf.V { return cf.Str(hex.EncodeToString([]byte(s))) }
func okText(s string, ok bool, falseVal cf.V) cf.V {
	if !ok {
		return falseVal
	}
	return cf.Str(s)
}
func slugOptions(a args) SlugOptions {
	lang := "en"
	if len(a) > 2 {
		lang = a.s(2)
	}
	return SlugOptions{a.s(1, "-"), lang, dictionary(a.v(3))}
}
func castParts(a args) []any {
	out := make([]any, len(a))
	for i, x := range a {
		out[i] = plain(x)
	}
	return out
}
func replaceArgs(runtime Runtime, search, rep cf.V, subject string, sensitive bool) string {
	terms := ss(search)
	reps := ss(rep)
	if rep.Kind == cf.KindString && search.Kind != cf.KindString {
		reps = make([]string, len(terms))
		for i := range reps {
			reps[i] = rep.StrVal
		}
	}
	for i, term := range terms {
		r := ""
		if i < len(reps) {
			r = reps[i]
		}
		subject = runtime.Replace(term, r, subject, sensitive)
	}
	return subject
}
func selectParam(v cf.V, i int) cf.V {
	switch v.Kind {
	case cf.KindList:
		if i < len(v.ListVal) {
			return v.ListVal[i]
		}
		return cf.Null()
	case cf.KindMap:
		if i < len(v.MapVal) {
			return v.MapVal[i].Val
		}
		return cf.Null()
	default:
		return v
	}
}
func arrayValue(v cf.V) bool { return v.Kind == cf.KindList || v.Kind == cf.KindMap }
func substrReplaceFixture(a args) cf.V {
	subject := a.v(0)
	at := func(s cf.V, i int) cf.V {
		x := args{s, selectParam(a.v(1), i), selectParam(a.v(2), i), selectParam(a.v(3), i)}
		return cf.Str(SubstrReplace(x.s(0), x.s(1), x.i(2), x.optionalInt(3)...))
	}
	switch subject.Kind {
	case cf.KindList:
		l := make([]cf.V, len(subject.ListVal))
		for i, s := range subject.ListVal {
			l[i] = at(s, i)
		}
		return cf.List(l)
	case cf.KindMap:
		l := make([]cf.MapEntry, len(subject.MapVal))
		for i, s := range subject.MapVal {
			l[i] = cf.MapEntry{Key: s.Key, Val: at(s.Val, i)}
		}
		return cf.Map(l)
	default:
		if arrayValue(a.v(2)) {
			return cf.Err("TypeError", "substr_replace(): Argument #3 ($offset) cannot be an array when working on a single string")
		}
		if arrayValue(a.v(3)) {
			return cf.Err("TypeError", "substr_replace(): Argument #4 ($length) cannot be an array when working on a single string")
		}
		return at(subject, 0)
	}
}
func runFixture(c *cf.Case, rt cf.Runtime) (cf.V, error) {
	a := args(c.Args)
	runtime := PHP84
	if rt.PHPMinor >= 5 {
		runtime = PHP85
	} else if rt.ICUMajor >= 76 {
		runtime = PHP84PCRE16
	}
	s := a.s // Most operations start with a string, but some take a list.
	i, b := a.i, a.b
	str := func(s string) (cf.V, error) { return cf.Str(s), nil }
	predicate := func(x bool) (cf.V, error) { return cf.Bool(x), nil }
	switch c.Func {
	case "ascii":
		return str(ASCII(s(0), a.optionalString(1)...))
	case "slug":
		return str(Slug(s(0), slugOptions(a)))
	case "limit", "limit_with", "limit_preserve_words":
		return str(runtime.Limit(s(0), i(1), LimitOptions{s(2, "..."), c.Func == "limit_preserve_words"}))
	case "words", "words_with":
		return str(Words(s(0), i(1), a.optionalString(2)...))
	case "title":
		return str(runtime.Title(s(0)))
	case "headline":
		return str(runtime.Headline(s(0)))
	case "ucfirst":
		return str(runtime.Ucfirst(s(0)))
	case "lcfirst":
		return str(runtime.Lcfirst(s(0)))
	case "upper":
		return str(runtime.Upper(s(0)))
	case "lower":
		return str(runtime.Lower(s(0)))
	case "ucsplit":
		return list(runtime.Ucsplit(s(0))), nil
	case "singular":
		return str(Singular(s(0)))
	case "pluralize":
		return str(runtime.Plural(s(0)))
	case "plural":
		return str(runtime.Plural(s(0), number(a.v(1))))
	case "plural_studly":
		return str(PluralStudly(s(0), number(a.v(1))))
	case "plural_pascal":
		return str(PluralPascal(s(0), number(a.v(1))))
	case "plural_prepend", "counted":
		return str(Counted(s(0), number(a.v(1))))
	case "after":
		return str(After(s(0), s(1)))
	case "after_last":
		return str(AfterLast(s(0), s(1)))
	case "before":
		return str(Before(s(0), s(1)))
	case "before_last":
		return str(BeforeLast(s(0), s(1)))
	case "between":
		return str(Between(s(0), s(1), s(2)))
	case "between_first":
		return str(BetweenFirst(s(0), s(1), s(2)))
	case "chop_start":
		return str(ChopStart(s(0), ss(a.v(1))...))
	case "chop_end":
		return str(ChopEnd(s(0), ss(a.v(1))...))
	case "finish":
		return str(Finish(s(0), s(1)))
	case "start":
		return str(Start(s(0), s(1)))
	case "contains", "doesnt_contain":
		return predicate(ContainsAny(s(0), ss(a.v(1)), b(2)) == (c.Func == "contains"))
	case "contains_all":
		return predicate(ContainsAll(s(0), ss(a.v(1)), b(2)))
	case "starts_with", "doesnt_start_with":
		return predicate(StartsWith(s(0), ss(a.v(1))...) == (c.Func == "starts_with"))
	case "ends_with", "doesnt_end_with":
		return predicate(EndsWith(s(0), ss(a.v(1))...) == (c.Func == "ends_with"))
	case "length":
		return checked(LengthEncoded(s(0), s(1, "UTF-8")))
	case "char_at":
		got, ok := CharAt(s(0), i(1))
		return okText(got, ok, cf.Bool(false)), nil
	case "take":
		return str(Take(s(0), i(1)))
	case "substr":
		return str(Substr(s(0), i(1), a.optionalInt(2)...))
	case "substr_replace":
		return substrReplaceFixture(a), nil
	case "substr_encoded":
		v, e := SubstrEncoded(s(0), s(3), i(1), a.optionalInt(2)...)
		if e != nil {
			return checked(v, e)
		}
		return strHex(v), nil
	case "position":
		v, ok, e := PositionEncoded(s(0), s(1), s(3, "UTF-8"), i(2))
		if e != nil {
			return checked(v, e)
		}
		if !ok {
			return predicate(false)
		}
		return value(v), nil
	case "substr_count":
		return checked(SubstrCount(s(0), s(1), append([]int{i(2)}, a.optionalInt(3)...)...))
	case "wrap":
		return str(Wrap(s(0), s(1), a.optionalString(2)...))
	case "unwrap":
		return str(Unwrap(s(0), s(1), a.optionalString(2)...))
	case "excerpt":
		o := ExcerptOptions{format.Int(100), "..."}
		if radius, ok := a.v(2).Get("radius"); ok {
			o.Radius = number(radius)
		}
		if omit, ok := a.v(2).Get("omission"); ok {
			o.Omission = omit.StrMust()
		}
		v, ok := runtime.Excerpt(s(0), s(1), o)
		return okText(v, ok, cf.Null()), nil
	case "is":
		for _, p := range ss(a.v(0)) {
			if runtime.Is(p, s(1), b(2)) {
				return predicate(true)
			}
		}
		return predicate(false)
	case "is_ascii":
		return predicate(IsASCII(s(0)))
	case "is_json":
		return predicate(IsJSON(s(0)))
	case "is_url":
		return predicate(runtime.IsURL(s(0), ss(a.v(1))...))
	case "is_uuid":
		v := plain(a.v(1))
		if n, ok := v.(int64); ok {
			v = int(n)
		}
		return predicate(IsUUID(s(0), v))
	case "is_ulid":
		return predicate(IsULID(s(0)))
	case "parse_callback":
		k, v := ParseCallback(s(0), a.ptr(1))
		return value([]any{k, v}), nil
	case "camel":
		return str(Camel(s(0)))
	case "kebab":
		return str(Kebab(s(0)))
	case "snake":
		return str(Snake(s(0), a.optionalString(1)...))
	case "studly":
		return str(Studly(s(0), b(1)))
	case "pascal":
		return str(Pascal(s(0), b(1)))
	case "numbers":
		return str(Numbers(s(0)))
	case "reverse":
		return str(Reverse(s(0)))
	case "squish":
		return str(Squish(s(0)))
	case "apa":
		return str(Apa(s(0)))
	case "initials":
		return str(Initials(s(0), b(1)))
	case "ucwords":
		v, ok := runtime.Ucwords(s(0), a.optionalString(1)...)
		return okText(v, ok, cf.Null()), nil
	case "convert_case":
		return checked(runtime.ConvertCase(s(0), a.optionalInt(1)...))
	case "trim":
		return strHex(Trim(s(0), a.optionalString(1)...)), nil
	case "ltrim":
		return strHex(Ltrim(s(0), a.optionalString(1)...)), nil
	case "rtrim":
		return strHex(Rtrim(s(0), a.optionalString(1)...)), nil
	case "deduplicate":
		v, ok := Deduplicate(s(0), ss(a.v(1))...)
		return okText(v, ok, cf.Null()), nil
	case "mask":
		return checked(Mask(s(0), s(1), i(2), a.optionalInt(3)...))
	case "pad_both":
		return checked(PadBoth(s(0), i(1), a.optionalString(2)...))
	case "pad_left":
		return checked(PadLeft(s(0), i(1), a.optionalString(2)...))
	case "pad_right":
		return checked(PadRight(s(0), i(1), a.optionalString(2)...))
	case "repeat":
		return checked(Repeat(s(0), i(1)))
	case "replace_first":
		return str(ReplaceFirst(s(0), s(1), s(2)))
	case "replace_last":
		return str(ReplaceLast(s(0), s(1), s(2)))
	case "replace_start":
		return str(ReplaceStart(s(0), s(1), s(2)))
	case "replace_end":
		return str(ReplaceEnd(s(0), s(1), s(2)))
	case "replace":
		return str(replaceArgs(runtime, a.v(0), a.v(1), s(2), b(3, true)))
	case "remove":
		return str(replaceArgs(runtime, a.v(0), cf.Str(""), s(1), b(2, true)))
	case "replace_array":
		return checked(ReplaceArray(s(0), pp(a.v(1)), s(2)))
	case "swap":
		return str(Swap(swapMap(a.v(0)), s(1)))
	case "word_count":
		return value(WordCount(s(0), a.optionalString(1)...)), nil
	case "word_wrap":
		return checked(WordWrap(s(0), WordWrapOptions{i(1, 75), s(2, "\n"), b(3)}))
	case "transliterate":
		if len(a) == 1 {
			return str(Transliterate(s(0)))
		}
		return str(Transliterate(s(0), a.ptr(1)))
	case "transliterate_strict":
		called := false
		out, e := TransliterateStrict(s(0), a.ptr(1), func(in string) (string, error) {
			called = true
			if a.v(2).IsNull() || in != s(2) {
				return "", fmt.Errorf("strict ICU received unexpected input %q", in)
			}
			return s(3), nil
		})
		if called == a.v(2).IsNull() {
			return cf.Null(), fmt.Errorf("strict ICU call did not match fixture")
		}
		if e != nil {
			return cf.Null(), e
		}
		return str(out)
	case "to_base64":
		return str(ToBase64(s(0)))
	case "from_base64":
		v, ok := FromBase64(s(0), b(1))
		if !ok {
			return predicate(false)
		}
		return strHex(v), nil
	case "flush_cache":
		FlushCache()
		return cf.Null(), nil // The Go port does not cache transformations.
	case "append":
		return str(Of(s(0)).Append(castParts(a[1:])...).String())
	case "prepend":
		return str(Of(s(0)).Prepend(castParts(a[1:])...).String())
	case "markdown", "inline_markdown":
		o := MarkdownOptions{s(1, "allow"), b(2, true), s(3, "\n")}
		if c.Func == "markdown" {
			return str(Markdown(s(0), o))
		}
		return str(InlineMarkdown(s(0), o))
	case "match_first":
		v, err := runtime.Match(s(0), s(1))
		return cf.Str(v), err
	case "match_all":
		v, err := runtime.MatchAll(s(0), s(1))
		return list(v), err
	case "is_match":
		for _, p := range ss(a.v(0)) {
			ok, err := runtime.IsMatch(p, s(1))
			if err != nil {
				return cf.Null(), err
			}
			if ok {
				return predicate(true)
			}
		}
		return predicate(false)
	case "match_first_limit":
		v, err := runtime.Match(s(0), s(1))
		result := cf.List([]cf.V{cf.Bool(err == nil), strHex(v)})
		if isRecordedRegexFailure(c.ID, err) {
			err = nil
		}
		return result, err
	case "replace_matches", "replace_matches_many", "replace_matches_callback":
		return regexReplaceFixture(runtime, c.Func, a)
	case "random_properties", "password_properties", "uuid_properties", "ordered_uuid_properties", "uuid7_properties", "ulid_properties":
		return randomFixture(c.Func, a)
	case "chain", "markdown_chain":
		return chainFixture(Of(s(0)), a.v(1).ListVal)
	case "callback_chain":
		v := Of(s(0)).Trim().When(true, Stringable.Upper).When(false, Stringable.Lower).Unless(false, func(x Stringable) Stringable { return x.Append("!") })
		return str(v.Pipe(func(x Stringable) string { return "[" + x.String() + "]" }))
	case "to_boolean":
		return predicate(Of(s(0)).ToBoolean())
	case "to_integer":
		return value(Of(s(0)).ToInteger(i(1))), nil
	case "to_float":
		return value(Of(s(0)).ToFloat()), nil
	case "scan":
		return checked(Of(s(0)).Scan(s(1)))
	case "explode":
		return checked(Of(s(0)).Explode(s(1), i(2)))
	case "split_chars":
		return checked(Of(s(0)).Split(i(1)))
	case "preg_split", "stringable_split":
		isRaw := c.Func == "preg_split"
		subject, pattern := s(0), s(1)
		if isRaw {
			subject, pattern = pattern, subject
		}
		parts, err := Of(subject).SplitRegex(pattern, i(2), i(3))
		if isRecordedRegexFailure(c.ID, err) {
			return predicate(false)
		}
		if err != nil {
			return cf.Null(), err
		}
		l := make([]cf.V, len(parts))
		for j, p := range parts {
			v := cf.Str(p.Text)
			if isRaw {
				v = strHex(p.Text)
			}
			if i(3)&4 != 0 {
				v = cf.List([]cf.V{v, value(p.Offset)})
			}
			l[j] = v
		}
		return cf.List(l), nil
	}
	return cf.Null(), fmt.Errorf("unhandled fixture operation %q (%s)", c.Func, rt.Name)
}

// Only these fixtures deliberately feed invalid PHP patterns to preg_match or
// preg_split. A no-match result is not evidence that PHP rejected a pattern.
func isRecordedRegexFailure(id string, err error) bool {
	if !errors.Is(err, format.ErrInvalidArgument) {
		return false
	}
	switch id {
	case "non-ascii-delimiter", "broken-delimiter", "broken-expression",
		"retired-eval", "byte-unicode-backslash-c", "preg-split-invalid-0",
		"preg-split-invalid-1", "preg-split-invalid-2", "preg-split-invalid-3":
		return true
	}
	return false
}

func regexReplaceFixture(runtime Runtime, method string, a args) (cf.V, error) {
	var subject string
	var err error
	switch method {
	case "replace_matches_many":
		subject, err = ReplaceMatchesMany(ss(a.v(0)), ss(a.v(1)), a.s(2), a.i(3))
	case "replace_matches":
		if a.v(0).Kind == cf.KindList {
			patterns := ss(a.v(0))
			replacements := make([]string, len(patterns))
			for i := range replacements {
				replacements[i] = a.s(1)
			}
			subject, err = runtime.ReplaceMatchesMany(patterns, replacements, a.s(2), a.i(3))
		} else {
			subject, err = runtime.ReplaceMatches(a.s(0), a.s(1), a.s(2), a.i(3))
		}
	case "replace_matches_callback":
		callback := func(m RegexMatch) string {
			cap := func(n int) string {
				if n >= len(m.Groups) {
					return "~"
				}
				if m.Groups[n].Offset >= 0 {
					return m.Groups[n].Text
				}
				for _, g := range m.Groups[n+1:] {
					if g.Offset >= 0 {
						return ""
					}
				}
				return "~"
			}
			word := "~"
			if g, ok := m.Named["word"]; ok {
				word = g.Text
			}
			return word + "[" + cap(0) + "|" + cap(1) + "|" + cap(2) + "]"
		}
		subject = a.s(1)
		for _, pattern := range ss(a.v(0)) {
			subject, err = runtime.ReplaceMatchesFunc(pattern, subject, callback, a.i(2))
			if err != nil {
				break
			}
		}
	}
	if err != nil {
		return cf.Null(), err
	}
	return cf.Str(subject), nil
}
func randomFixture(method string, a args) (cf.V, error) {
	if method == "random_properties" {
		n := a.i(0, 16)
		size, ascii := true, true
		for range 24 {
			s, e := Random(n)
			if e != nil {
				return cf.Null(), e
			}
			size = size && len(s) == max(n, 0)
			ascii = ascii && onlyBytes(s, alnumByte)
		}
		return bools(size, ascii), nil
	}
	if method == "password_properties" {
		o := PasswordOptions{a.i(0, 32), a.b(1, true), a.b(2, true), a.b(3, true), a.b(4)}
		pools := []string{}
		for i, enabled := range []bool{o.Letters, o.Numbers, o.Symbols, o.Spaces} {
			if enabled {
				pools = append(pools, []string{letters, digits, symbols, " "}[i])
			}
		}
		all := strings.Join(pools, "")
		size, ascii, covered := true, true, true
		for range 24 {
			s, e := Password(o)
			if e != nil {
				return cf.Err("InvalidArgumentException", e.Error()), nil
			}
			size = size && len(s) == max(o.Length, 0)
			ascii = ascii && onlyBytes(s, func(b byte) bool { return strings.IndexByte(all, b) >= 0 })
			n := 0
			for _, p := range pools {
				if strings.ContainsAny(s, p) {
					n++
				}
			}
			covered = covered && n == min(max(o.Length, 0), len(pools))
		}
		return bools(size, ascii, covered), nil
	}
	var at time.Time
	var err error
	if len(a) > 0 {
		at, err = time.Parse(time.RFC3339Nano, a.s(0))
		if err != nil {
			return cf.Null(), err
		}
	}
	before := time.Now().UnixMicro() / 10
	seen := map[string]bool{}
	last := ""
	shape, unique, ordered := true, true, true
	ticks := []int64{}
	for range 24 {
		var id string
		switch method {
		case "uuid_properties":
			id, err = UUID()
		case "ordered_uuid_properties":
			id, err = OrderedUUID()
		case "uuid7_properties":
			id, err = UUID7(at)
		case "ulid_properties":
			id, err = ULID(at)
		}
		if err != nil {
			if method == "ulid_properties" {
				return cf.Err("Symfony\\Component\\Uid\\Exception\\InvalidArgumentException", err.Error()), nil
			}
			return cf.Null(), err
		}
		unique = unique && !seen[id]
		seen[id] = true
		ordered = ordered && last < id
		last = id
		if method == "ulid_properties" {
			shape = shape && IsULID(id) && id == upperBytes(id)
			var ts int64
			for i := 0; i < 10; i++ {
				ts = ts*32 + int64(strings.IndexByte(crockford, id[i]))
			}
			ticks = append(ticks, ts)
		} else {
			version := 4
			if method == "uuid7_properties" {
				version = 7
			}
			shape = shape && IsUUID(id) && IsUUID(id, version) && id == lowerBytes(id)
			ts, _ := strconv.ParseInt(strings.ReplaceAll(id, "-", "")[:12], 16, 64)
			ticks = append(ticks, ts)
		}
	}
	after := time.Now().UnixMicro() / 10
	if method == "uuid_properties" {
		return bools(unique, shape), nil
	}
	timestamp := true
	for _, n := range ticks {
		if method == "ordered_uuid_properties" {
			timestamp = timestamp && n >= before && n <= after
		} else {
			timestamp = timestamp && n == at.UnixMilli()
		}
	}
	if method == "ordered_uuid_properties" {
		return bools(unique, shape, timestamp), nil
	}
	return bools(unique, shape, timestamp, ordered), nil
}

func chainFixture(v Stringable, steps []cf.V) (cf.V, error) {
	for _, step := range steps {
		name := step.ListVal[0].StrMust()
		a := args(step.ListVal[1:])
		s, i, b := a.s, a.i, a.b
		var err error
		switch name {
		case "after":
			v = v.After(s(0))
		case "afterLast":
			v = v.AfterLast(s(0))
		case "append":
			v = v.Append(castParts(a)...)
		case "apa":
			v = v.Apa()
		case "ascii":
			v = v.ASCII(a.optionalString(0)...)
		case "before":
			v = v.Before(s(0))
		case "beforeLast":
			v = v.BeforeLast(s(0))
		case "between":
			v = v.Between(s(0), s(1))
		case "betweenFirst":
			v = v.BetweenFirst(s(0), s(1))
		case "camel":
			v = v.Camel()
		case "chopEnd":
			v = v.ChopEnd(ss(a.v(0))...)
		case "chopStart":
			v = v.ChopStart(ss(a.v(0))...)
		case "convertCase":
			v, err = v.ConvertCase(a.optionalInt(0)...)
		case "counted":
			v = v.Counted(number(a.v(0)))
		case "deduplicate":
			v = v.Deduplicate(ss(a.v(0))...)
		case "finish":
			v = v.Finish(s(0))
		case "fromBase64":
			v = v.FromBase64(b(0))
		case "headline":
			v = v.Headline()
		case "initials":
			v = v.Initials(b(0))
		case "inlineMarkdown":
			v = v.InlineMarkdown()
		case "kebab":
			v = v.Kebab()
		case "lcfirst":
			v = v.Lcfirst()
		case "limit":
			v = v.Limit(i(0), LimitOptions{s(1, "..."), b(2)})
		case "lower":
			v = v.Lower()
		case "ltrim":
			v = v.Ltrim(a.optionalString(0)...)
		case "markdown":
			v = v.Markdown()
		case "mask":
			v, err = v.Mask(s(0), i(1), a.optionalInt(2)...)
		case "newLine":
			v, err = v.NewLine(a.optionalInt(0)...)
		case "numbers":
			v = v.Numbers()
		case "padBoth":
			v, err = v.PadBoth(i(0), a.optionalString(1)...)
		case "padLeft":
			v, err = v.PadLeft(i(0), a.optionalString(1)...)
		case "padRight":
			v, err = v.PadRight(i(0), a.optionalString(1)...)
		case "pascal":
			v = v.Pascal(b(0))
		case "plural":
			v = v.Plural(number(a.v(0)), b(1))
		case "pluralPascal":
			v = v.PluralPascal(number(a.v(0)))
		case "pluralStudly":
			v = v.PluralStudly(number(a.v(0)))
		case "prepend":
			v = v.Prepend(castParts(a)...)
		case "remove":
			for _, p := range ss(a.v(0)) {
				v = v.Remove(p, b(1, true))
			}
		case "repeat":
			v, err = v.Repeat(i(0))
		case "replace":
			if a.v(0).Kind == cf.KindString {
				v = v.Replace(s(0), s(1), b(2, true))
			} else {
				v = v.ReplaceMany(ss(a.v(0)), ss(a.v(1)), b(2, true))
			}
		case "replaceArray":
			v, err = v.ReplaceArray(s(0), pp(a.v(1)))
		case "replaceEnd":
			v = v.ReplaceEnd(s(0), s(1))
		case "replaceFirst":
			v = v.ReplaceFirst(s(0), s(1))
		case "replaceLast":
			v = v.ReplaceLast(s(0), s(1))
		case "replaceMatches":
			v, err = v.ReplaceMatches(s(0), s(1), a.optionalInt(2)...)
		case "replaceStart":
			v = v.ReplaceStart(s(0), s(1))
		case "reverse":
			v = v.Reverse()
		case "rtrim":
			v = v.Rtrim(a.optionalString(0)...)
		case "singular":
			v = v.Singular()
		case "slug":
			opts := SlugOptions{s(0, "-"), s(1), dictionary(a.v(2))}
			if len(a) < 2 {
				opts.Language = "en"
			}
			v = v.Slug(opts)
		case "snake":
			v = v.Snake(a.optionalString(0)...)
		case "squish":
			v = v.Squish()
		case "start":
			v = v.Start(s(0))
		case "stripTags":
			v = v.StripTags(a.optionalString(0)...)
		case "studly":
			v = v.Studly(b(0))
		case "substr":
			v = v.Substr(i(0), a.optionalInt(1)...)
		case "substrReplace":
			v = v.SubstrReplace(s(0), i(1), a.optionalInt(2)...)
		case "swap":
			v = v.Swap(swapMap(a.v(0)))
		case "take":
			v = v.Take(i(0))
		case "title":
			v = v.Title()
		case "toBase64":
			v = v.ToBase64()
		case "transliterate":
			if len(a) == 0 {
				v = v.Transliterate()
			} else {
				v = v.Transliterate(a.ptr(0))
			}
		case "trim":
			v = v.Trim(a.optionalString(0)...)
		case "ucfirst":
			v = v.Ucfirst()
		case "ucwords":
			v = v.Ucwords(a.optionalString(0)...)
		case "unwrap":
			v = v.Unwrap(s(0), a.optionalString(1)...)
		case "upper":
			v = v.Upper()
		case "wordWrap":
			v, err = v.WordWrap(WordWrapOptions{i(0, 75), s(1, "\n"), b(2)})
		case "words":
			v = v.Words(i(0), a.optionalString(1)...)
		case "wrap":
			v = v.Wrap(s(0), a.optionalString(1)...)
		case "contains":
			return value(v.ContainsAny(ss(a.v(0)), b(1))), nil
		case "containsAll":
			return value(v.ContainsAll(ss(a.v(0)), b(1))), nil
		case "is":
			return value(v.Is(s(0), b(1))), nil
		case "length":
			return value(v.Length()), nil
		case "position":
			n, ok, e := v.Position(s(0), a.optionalInt(1)...)
			if e != nil {
				return checked(n, e)
			}
			if !ok {
				return cf.Bool(false), nil
			}
			return value(n), nil
		case "substrCount":
			return checked(v.SubstrCount(s(0)))
		case "test":
			return checked(v.Test(s(0)))
		case "match":
			v, err = v.Match(s(0))
		case "matchAll":
			return checked(v.MatchAll(s(0)))
		case "ucsplit":
			return list(v.Ucsplit()), nil
		case "wordCount":
			return value(v.WordCount()), nil
		case "charAt":
			s, ok := v.CharAt(i(0))
			return okText(s, ok, cf.Bool(false)), nil
		case "parseCallback":
			k, h := v.ParseCallback(a.ptr(0))
			return value([]any{k, h}), nil
		case "excerpt":
			s, ok := v.Excerpt(s(0))
			return okText(s, ok, cf.Null()), nil
		case "startsWith":
			return value(v.StartsWith(ss(a.v(0))...)), nil
		case "endsWith":
			return value(v.EndsWith(ss(a.v(0))...)), nil
		case "doesntContain":
			return value(v.DoesntContain(s(0))), nil
		case "doesntEndWith":
			return value(v.DoesntEndWith(ss(a.v(0))...)), nil
		case "doesntStartWith":
			return value(v.DoesntStartWith(ss(a.v(0))...)), nil
		case "isAscii":
			return value(v.IsASCII()), nil
		case "isJson":
			return value(v.IsJSON()), nil
		case "isUrl":
			return value(v.IsURL()), nil
		case "isUuid":
			return value(v.IsUUID()), nil
		case "isUlid":
			return value(v.IsULID()), nil
		case "isEmpty":
			return value(v.IsEmpty()), nil
		case "isNotEmpty":
			return value(v.IsNotEmpty()), nil
		case "exactly":
			return value(v.Exactly(s(0))), nil
		default:
			return cf.Null(), fmt.Errorf("unhandled Stringable operation %q", name)
		}
		if err != nil {
			return checked(v, err)
		}
	}
	return value(v), nil
}
