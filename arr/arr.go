// Package arr implements Laravel's Arr and collection helpers for PHP arrays.
package arr

import (
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/php"
)

// Accessible reports whether Laravel Arr::accessible($value) recognizes a PHP array, e.g. []int{1}.
func Accessible(value any) bool { return php.Value(value).Kind() == php.KindArray }

// Get implements Laravel Arr::get($array, $key, $default), including dotted paths and literal keys.
func Get(array, key any, fallback ...any) php.PhpValue {
	v, k := php.Value(array), php.Value(key)
	var missing php.PhpValue
	if len(fallback) > 0 {
		missing = php.Value(fallback[0])
	}
	if v.Kind() != php.KindArray {
		return missing
	}
	if k.Kind() == php.KindNull {
		return v
	}
	if found, ok := php.OffsetGet(v, k); ok {
		return found
	}
	if k.Kind() != php.KindString {
		return missing
	}
	for p := range strings.SplitSeq(php.Strval(k), ".") {
		child, ok := php.OffsetGet(v, p)
		if !ok || v.Kind() != php.KindArray {
			return missing
		}
		v = child
	}
	return v
}

// Join implements Laravel Arr::join($array, $glue), e.g. Join([]int{1,2}, ",") gives "1,2".
func Join(array any, glue string) (string, error) { return php.Implode(glue, array) }

// JoinWith implements Laravel Arr::join($array, $glue, $finalGlue). A singleton with final glue is unchanged.
func JoinWith(array any, glue, finalGlue string) (php.PhpValue, error) {
	return JoinWithLimits(array, glue, finalGlue, format.DefaultLimits())
}

// JoinWithLimits implements Laravel Arr::join() with an output byte ceiling.
func JoinWithLimits(array any, glue, finalGlue string, limits format.Limits) (php.PhpValue, error) {
	return join(array, glue, finalGlue, limits, false)
}

// CollectionJoin implements Laravel Collection::join($glue). Nested arrays are plucked by the glue path.
func CollectionJoin(array any, glue string) (string, error) {
	v, e := CollectionJoinWith(array, glue, "")
	return php.Strval(v), e
}

// CollectionJoinWith implements Laravel Collection::join($glue, $finalGlue), preserving a singleton.
func CollectionJoinWith(array any, glue, finalGlue string) (php.PhpValue, error) {
	return join(array, glue, finalGlue, format.DefaultLimits(), true)
}

func join(x any, glue, final string, limits format.Limits, collection bool) (php.PhpValue, error) {
	v, err := php.TryValue(x)
	if err != nil {
		return php.PhpValue{}, err
	}
	if v.Kind() != php.KindArray {
		return php.Value(nil), format.NewError(format.KindTypeError, "Laravel join expects an array of values")
	}
	entries := v.Array().Entries()
	if len(entries) == 1 && final != "" {
		return php.TryOwnedValue(entries[0].Value)
	}
	pluck := collection && len(entries) > 0 && entries[0].Value.Kind() == php.KindArray
	segments := strings.Split(glue, ".")
	var s strings.Builder
	for i, e := range entries {
		last := i != 0 && i == len(entries)-1 && final != ""
		sep := ""
		if last {
			sep = final
		} else if i > 0 && !pluck {
			sep = glue
		}
		text := php.Strval(e.Value)
		if pluck && !last {
			var err error
			text, err = fieldText(e.Value, segments)
			if err != nil {
				return php.Value(nil), err
			}
		}
		if err := limits.CheckGrowth(s.Len(), len(sep)); err != nil {
			return php.Value(nil), err
		}
		s.WriteString(sep)
		if err := limits.CheckGrowth(s.Len(), len(text)); err != nil {
			return php.Value(nil), err
		}
		s.WriteString(text)
	}
	return php.Value(s.String()), nil
}

func fieldText(v php.PhpValue, segments []string) (string, error) {
	for i, part := range segments {
		a := v.Array()
		if v.Kind() != php.KindArray {
			if part == "{first}" || part == "{last}" {
				return "", format.InvalidArgument("Items cannot be represented by a scalar value.")
			}
			return "", nil
		}
		switch part {
		case "*":
			for _, p := range segments[i+1:] {
				if p == "{first}" || p == "{last}" {
					for _, e := range a.Entries() {
						if _, err := fieldText(e.Value, segments[i+1:]); err != nil {
							return "", err
						}
					}
					break
				}
			}
			return "Array", nil
		case "{first}", "{last}":
			items := a.Entries()
			if len(items) == 0 {
				return "", nil
			}
			j := 0
			if part == "{last}" {
				j = len(items) - 1
			}
			v = items[j].Value
		default:
			if part == `\*` || part == `\{first}` || part == `\{last}` {
				part = part[1:]
			}
			next, ok := a.Get(php.StringKey(part))
			if !ok {
				return "", nil
			}
			v = next
		}
	}
	return php.Strval(v), nil
}
