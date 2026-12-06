package number

import (
	"fmt"
	"math"
	"strings"

	php "github.com/bowerbird-si/laravel-go-format"
)

// Spell spells a number as Number::spell. For example,
// Spell(format.Float(-21.05)) returns "minus twenty-one point zero five".
func Spell(n php.PhpNumber, opts ...Option) (string, error) {
	return (Locale{}).Spell(n, opts...)
}

// SpellOrdinal spells an ordinal as Number::spellOrdinal.
// For example, SpellOrdinal(format.Int(123)) returns "one hundred twenty-third".
func SpellOrdinal(n php.PhpNumber) (string, error) { return (Locale{}).SpellOrdinal(n) }

// Ordinal formats an ordinal as Number::ordinal.
// For example, Ordinal(format.Int(-1)) returns "−1st".
func Ordinal(n php.PhpNumber) (string, error) { return (Locale{}).Ordinal(n) }

// Spell spells a number as Number::spell in this locale. The after and until
// cutoffs render ordinary decimals instead. For example, in German,
// Spell(format.Int(12)) returns "zwölf".
func (l Locale) Spell(n php.PhpNumber, opts ...Option) (string, error) {
	o := collect(opts)
	if o.after != nil {
		if c := compare(n, php.Int(*o.after)); c == less || c == equal {
			return l.Format(n), nil
		}
	}
	if o.until != nil {
		if c := compare(n, php.Int(*o.until)); c == greater || c == equal {
			return l.Format(n), nil
		}
	}
	return l.spellout(n, cardinalWords)
}

// SpellOrdinal spells an ordinal as Number::spellOrdinal in this locale.
// If ICU has no ordinal spellout rule, it uses ordinary spellout. For example,
// in German, SpellOrdinal(format.Int(12)) returns "zwölfte".
func (l Locale) SpellOrdinal(n php.PhpNumber) (string, error) { return l.spellout(n, ordinalWords) }

// Ordinal formats an ordinal as Number::ordinal in this locale.
// For example, in Spanish, Ordinal(format.Int(22)) returns "22.º".
func (l Locale) Ordinal(n php.PhpNumber) (string, error) { return l.spellout(n, ordinalDigits) }

func (l Locale) spellout(n php.PhpNumber, kind spellKind) (string, error) {
	if n.IsInt() && n.Int64() == math.MinInt64 {
		return l.Format(n), nil
	}
	id := l.DefaultLocale()
	record := catalogs[l.icu]().spellbooks[id]
	if record == nil {
		return "", php.Unsupported(fmt.Sprintf("unsupported ICU spellout locale %q", id))
	}
	f := record.formats()
	if f != nil {
		if result, ok := f.render(n, l.patterns().decimal, kind); ok {
			return result, nil
		}
	}
	return "", php.Unsupported(fmt.Sprintf("unsupported ICU spellout rule in locale %q", id))
}

type spellKind uint8

const (
	cardinalWords spellKind = iota
	ordinalWords
	ordinalDigits
)

func readBooks(main, additional string) map[string]*bookRecord {
	result := make(map[string]*bookRecord)
	read := func(data string, defaults []*bookRecord) []*bookRecord {
		index, records, _ := strings.Cut(data, "\x1e")
		var books []*bookRecord
		for record := range strings.SplitSeq(records, "\x1e") {
			books = append(books, newBookRecord(record))
		}
		for row := range rows(index) {
			f := strings.Split(row, "\t")
			if id, refersDefault := strings.CutPrefix(f[2], "d"); refersDefault {
				result[f[0]] = defaults[tableInt(id)]
			} else {
				result[f[0]] = books[tableInt(f[2])]
			}
		}
		return books
	}
	defaults := read(main, nil)
	read(additional, defaults)
	return result
}
