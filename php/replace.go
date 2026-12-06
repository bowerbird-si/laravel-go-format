package php

import (
	"fmt"
	"slices"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Strtr implements PHP strtr() with an array of replacement pairs, longest matches first.
func Strtr(s string, pairs any) (string, error) {
	v := Value(pairs)
	if v.Kind() != KindArray {
		return "", format.NewError(format.KindTypeError, fmt.Sprintf("strtr(): Argument #2 ($from) must be of type array, %s given", phpType(v)))
	}
	entries := v.Array().entries
	rules := make([][2]string, 0, len(entries))
	for _, item := range entries {
		rules = append(rules, [2]string{item.Key.String(), Strval(item.Value)})
	}
	return ReplaceLongest(s, rules), nil
}

// ReplaceLongest applies PHP strtr() pair semantics, e.g. pairs {"ab","x"} and {"a","y"} yield "xy" for "aba".
func ReplaceLongest(s string, pairs [][2]string) string {
	rules := slices.Clone(pairs)
	slices.SortStableFunc(rules, func(a, b [2]string) int { return len(b[0]) - len(a[0]) })
	var out strings.Builder
next:
	for len(s) > 0 {
		for _, p := range rules {
			if p[0] != "" && strings.HasPrefix(s, p[0]) {
				out.WriteString(p[1])
				s = s[len(p[0]):]
				continue next
			}
		}
		out.WriteByte(s[0])
		s = s[1:]
	}
	return out.String()
}

// StrReplace implements PHP str_replace(), returning the result and count, e.g. StrReplace("a", "!", "cat").
func StrReplace(search, replacement, subject any) (PhpValue, int, error) {
	return replaceValues(search, replacement, subject, false)
}

// StrIreplace implements PHP str_ireplace(), matching case-insensitively in ASCII.
func StrIreplace(search, replacement, subject any) (PhpValue, int, error) {
	return replaceValues(search, replacement, subject, true)
}

func replaceValues(search, replacement, subject any, fold bool) (PhpValue, int, error) {
	s, r, t := Value(search), Value(replacement), Value(subject)
	var rules [][2]string
	switch {
	case s.Kind() == KindArray:
		var items []Entry
		if r.Kind() == KindArray {
			items = r.Array().entries
		}
		for i, e := range s.Array().entries {
			text := ""
			if r.Kind() != KindArray {
				text = Strval(r)
			} else if i < len(items) {
				text = Strval(items[i].Value)
			}
			rules = append(rules, [2]string{Strval(e.Value), text})
		}
	case r.Kind() == KindArray:
		fn := "str_replace"
		if fold {
			fn = "str_ireplace"
		}
		return PhpValue{}, 0, format.NewError(format.KindTypeError, fn+"(): Argument #2 ($replace) must be of type string when argument #1 ($search) is a string")
	default:
		rules = append(rules, [2]string{Strval(s), Strval(r)})
	}
	count := 0
	limits := format.DefaultLimits()
	apply := func(x PhpValue) (string, error) {
		text := Strval(x)
		for _, rule := range rules {
			needle, rep := rule[0], rule[1]
			if needle == "" {
				continue
			}
			haystack := text
			if fold {
				haystack = Strtolower(haystack)
				needle = Strtolower(needle)
			}
			n := strings.Count(haystack, needle)
			if n == 0 {
				continue
			}
			diff := len(rep) - len(needle)
			if diff > 0 && (len(text) > limits.MaxOutputBytes || n > (limits.MaxOutputBytes-len(text))/diff) {
				return "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
			}
			var next strings.Builder
			offset := 0
			for {
				i := strings.Index(haystack[offset:], needle)
				if i < 0 {
					break
				}
				i += offset
				next.WriteString(text[offset:i])
				next.WriteString(rep)
				offset = i + len(needle)
			}
			next.WriteString(text[offset:])
			text = next.String()
			count += n
		}
		return text, nil
	}
	if t.Kind() == KindArray {
		a := NewArray()
		for _, item := range t.Array().entries {
			s, e := apply(item.Value)
			if e != nil {
				return PhpValue{}, 0, e
			}
			a.Insert(item.Key, s)
		}
		return Value(a), count, nil
	}
	s2, e := apply(t)
	return Value(s2), count, e
}
