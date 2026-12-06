package number

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	php "github.com/bowerbird-si/laravel-go-format"
)

// The PHP intl API exposes normalized ICU rule text. The data generator keeps
// expanded optional rules and restores flags omitted by the text serializer.
// This interpreter uses that measured text, not ICU's implementation.
const (
	floatSubstitutionLimit = 1 << 54
	recursionLimit         = 64
)

type bookRecord struct{ formats func() *ruleFormats }

func newBookRecord(record string) *bookRecord {
	return &bookRecord{formats: sync.OnceValue(func() *ruleFormats {
		fields := strings.Split(record, "\x1f")
		if len(fields) != 7 {
			return nil
		}
		spell := readRuleBook(fields[5])
		ordinal := readRuleBook(fields[6])
		if spell == nil || ordinal == nil {
			return nil
		}
		return &ruleFormats{
			defaults: [3]string{fields[0], fields[1], fields[2]},
			plurals:  [2]string{fields[3], fields[4]}, spell: spell, ordinal: ordinal,
		}
	})}
}

type ruleFormats struct {
	defaults       [3]string
	plurals        [2]string
	spell, ordinal ruleBook
}

func (f *ruleFormats) render(n php.PhpNumber, s *style, kind spellKind) (string, bool) {
	book := f.spell
	if kind == ordinalDigits {
		book = f.ordinal
	}
	name := f.defaults[kind]
	r := ruleRenderer{book: book, style: s, plurals: f.plurals, defaultSet: name}
	if !r.number(n, name, 0) {
		return "", false
	}
	return r.output.String(), true
}

type ruleBook map[string]*ruleSet

type ruleSet struct {
	numeric []rule
	special []specialRule
}

type specialRule struct {
	name string
	rule rule
}

type rule struct {
	base, divisor uint64
	parts         []rulePart
	substitutions int
	hasRemainder  bool
}

type rulePart struct {
	literal         string
	sub             substitution
	plural, ordinal bool
	choices         string
}

type substitution struct {
	operator    byte
	target      string
	triple, pad bool
}

func readRuleBook(data string) ruleBook {
	book := make(ruleBook)
	name := ""
	for line := range rows(data) {
		if strings.HasPrefix(line, "%") && strings.HasSuffix(line, ":") {
			name = strings.TrimSuffix(line, ":")
			continue
		}
		selector, text, ok := strings.Cut(line, ": ")
		if !ok || !strings.HasSuffix(text, ";") {
			return nil
		}
		text = strings.TrimPrefix(strings.TrimSuffix(text, ";"), "'")
		set := book[name]
		if set == nil {
			set = &ruleSet{}
			book[name] = set
		}
		switch selector {
		case "-x", "x.x", "x,x", "0.x", "0,x", "x.0", "x,0", "Inf", "NaN":
			set.special = append(set.special, specialRule{selector, readRule(0, 1, text)})
		default:
			descriptor := strings.TrimRight(selector, ">")
			baseText, radixText, found := strings.Cut(descriptor, "/")
			radix := uint64(10)
			if found {
				var err error
				radix, err = strconv.ParseUint(radixText, 10, 64)
				if err != nil || radix < 2 {
					return nil
				}
			}
			base, err := strconv.ParseUint(baseText, 10, 64)
			if err != nil {
				return nil
			}
			divisor := uint64(1)
			for divisor <= base/radix {
				divisor *= radix
			}
			for range len(selector) - len(descriptor) {
				if divisor > 1 {
					divisor /= radix
				}
			}
			set.numeric = append(set.numeric, readRule(base, divisor, text))
		}
	}
	return book
}

func readRule(base, divisor uint64, text string) rule {
	r := rule{base: base, divisor: divisor}
	start := 0
	for start < len(text) {
		index := strings.IndexAny(text[start:], "<>=\x24")
		if index < 0 {
			break
		}
		index += start
		rest := text[index:]
		var part rulePart
		end := 0
		if strings.HasPrefix(rest, "$(") {
			if close := strings.Index(rest, ")$"); close >= 2 {
				if name, choices, ok := strings.Cut(rest[2:close], ","); ok {
					part = rulePart{plural: true, ordinal: name == "ordinal", choices: choices}
					end = close + 2
				}
			}
		} else if sub, consumed := readSubstitution(rest); consumed > 0 {
			part.sub = sub
			end = consumed
			r.substitutions++
			r.hasRemainder = r.hasRemainder || sub.operator == '>'
		}
		if end == 0 {
			start = index + 1
			continue
		}
		r.parts = append(r.parts, rulePart{literal: text[:index]}, part)
		text = rest[end:]
		start = 0
	}
	r.parts = append(r.parts, rulePart{literal: text})
	return r
}

func readSubstitution(text string) (substitution, int) {
	if len(text) < 2 {
		return substitution{}, 0
	}
	operator, rest := text[0], text[1:]
	if rest[0] == operator {
		triple := operator == '>' && strings.HasPrefix(rest, ">>")
		if triple {
			return substitution{operator: operator, triple: true}, 3
		}
		return substitution{operator: operator}, 2
	}
	if !strings.ContainsRune("%#0", rune(rest[0])) {
		return substitution{}, 0
	}
	close := strings.IndexByte(rest, operator)
	if close < 0 {
		return substitution{}, 0
	}
	end := close + 2
	pad := operator == '<' && end < len(text) && text[end] == '<'
	if pad {
		end++
	}
	return substitution{operator: operator, target: rest[:close], pad: pad}, end
}

func (rs *ruleSet) specialRule(name string) *rule {
	for i := range rs.special {
		if rs.special[i].name == name {
			return &rs.special[i].rule
		}
	}
	return nil
}

func (rs *ruleSet) decimalRule(point string, prefix, suffix byte) *rule {
	var fallback *rule
	for i := range rs.special {
		s := &rs.special[i]
		if len(s.name) != 3 || s.name[0] != prefix || s.name[2] != suffix {
			continue
		}
		if s.name[1:2] == point {
			return &s.rule
		}
		if fallback == nil {
			fallback = &s.rule
		}
	}
	return fallback
}

func (rs *ruleSet) numericIndex(n uint64) int {
	i := sort.Search(len(rs.numeric), func(i int) bool { return rs.numeric[i].base > n }) - 1
	if i >= 0 {
		r := &rs.numeric[i]
		// Exact multiples roll back from ICU's expanded optional-remainder
		// rule to the rule that omits that remainder.
		if r.substitutions == 2 && r.hasRemainder && r.base%r.divisor != 0 && n%r.divisor == 0 {
			i--
		}
	}
	return i
}

type ruleContextKind uint8

const (
	contextSpecial ruleContextKind = iota
	contextNumber
	contextNegative
	contextDecimal
	contextFraction
)

type ruleContext struct {
	kind                   ruleContextKind
	divisor                uint64
	previous               int
	hasRemainder           bool
	denominator, numerator uint64
}

type ruleRenderer struct {
	book       ruleBook
	style      *style
	plurals    [2]string
	defaultSet string
	output     strings.Builder
}

func (r *ruleRenderer) number(n php.PhpNumber, name string, depth int) bool {
	rs := r.book[name]
	if depth >= recursionLimit || rs == nil {
		return false
	}
	f := n.Float64()
	if math.IsNaN(f) {
		if rule := rs.specialRule("NaN"); rule != nil {
			return r.expand(n, name, rule, ruleContext{kind: contextSpecial}, depth)
		}
		r.output.WriteString(r.style.nan)
		return true
	}
	if f < 0 {
		if rule := rs.specialRule("-x"); rule != nil {
			return r.expand(n, name, rule, ruleContext{kind: contextNegative}, depth)
		}
	}
	if math.IsInf(f, 0) {
		if rule := rs.specialRule("Inf"); rule != nil {
			return r.expand(n, name, rule, ruleContext{kind: contextSpecial}, depth)
		}
		r.output.WriteString(r.style.infinity)
		return true
	}
	p := r.style.point
	if math.Trunc(f) != f {
		if math.Abs(f) < 1 {
			if rule := rs.decimalRule(p, '0', 'x'); rule != nil {
				return r.expand(n, name, rule, ruleContext{kind: contextDecimal}, depth)
			}
		}
		if rule := rs.decimalRule(p, 'x', 'x'); rule != nil {
			return r.expand(n, name, rule, ruleContext{kind: contextDecimal}, depth)
		}
	}
	if rule := rs.decimalRule(p, 'x', '0'); rule != nil {
		return r.expand(n, name, rule, ruleContext{kind: contextDecimal}, depth)
	}
	var magnitude uint64
	if n.IsInt() {
		magnitude = unsignedAbs(n.Int64())
	} else {
		magnitude = uint64(math.Round(min(math.Abs(f), floatSubstitutionLimit)))
	}
	if index := rs.numericIndex(magnitude); index >= 0 {
		return r.numericRule(n, name, index, depth)
	}
	// Some auxiliary remainder sets start at one and emit no text for zero.
	return true
}

func (r *ruleRenderer) numericRule(n php.PhpNumber, name string, index, depth int) bool {
	rs := r.book[name]
	if rs == nil || index < 0 || index >= len(rs.numeric) {
		return false
	}
	rule := &rs.numeric[index]
	c := ruleContext{kind: contextNumber, divisor: rule.divisor, previous: index - 1, hasRemainder: rule.hasRemainder}
	return r.expand(n, name, rule, c, depth)
}

func (r *ruleRenderer) expand(n php.PhpNumber, name string, rule *rule, c ruleContext, depth int) bool {
	if depth >= recursionLimit {
		return false
	}
	for _, part := range rule.parts {
		switch {
		case part.plural:
			i := 0
			if part.ordinal {
				i = 1
			}
			text, ok := pluralChoice(part.choices, pluralCategory(r.plurals[i], pluralOperand(n, c)))
			if !ok {
				text, ok = pluralChoice(part.choices, "other")
			}
			if !ok {
				return false
			}
			r.output.WriteString(text)
		case part.sub.operator != 0:
			if !r.substitute(n, name, part.sub, c, depth+1) {
				return false
			}
		default:
			r.output.WriteString(part.literal)
		}
	}
	return true
}

func (r *ruleRenderer) substitute(n php.PhpNumber, name string, sub substitution, c ruleContext, depth int) bool {
	target := sub.target
	if target == "" {
		target = name
	}
	decimalPattern := strings.HasPrefix(target, "#") || strings.HasPrefix(target, "0")
	value := n.Float64()
	var replacement php.PhpNumber
	switch {
	case sub.operator == '=':
		replacement = n
		if !decimalPattern && n.IsFloat() && finite(value) && math.Trunc(value) == value {
			replacement = php.Int(int64(min(max(value, -floatSubstitutionLimit), floatSubstitutionLimit)))
		}
	case sub.operator == '>' && c.kind == contextNegative:
		switch {
		case n.IsInt():
			if n.Int64() == math.MinInt64 {
				return false
			}
			replacement = php.Int(-n.Int64())
		case !decimalPattern && finite(value) && math.Trunc(value) == value:
			replacement = php.Int(int64(min(-value, floatSubstitutionLimit)))
		default:
			replacement = php.Float(-value)
		}
	case sub.operator == '<' && c.kind == contextDecimal:
		replacement = php.Int(saturatedInt(math.Floor(value)))
	case sub.operator == '>' && c.kind == contextDecimal:
		_, fractional := math.Modf(value)
		switch {
		case decimalPattern:
			replacement = php.Float(fractional)
		case target == name:
			d := decimalOf(n)
			d.round(20)
			_, frac := d.parts(0)
			if frac == "" {
				frac = "0"
			}
			for i := range len(frac) {
				if i != 0 && !sub.triple {
					r.output.WriteByte(' ')
				}
				if !r.number(php.Int(int64(frac[i]-'0')), target, depth) {
					return false
				}
			}
			return true
		default:
			return r.fraction(fractional, target, depth)
		}
	case sub.operator == '<' && c.kind == contextFraction:
		if sub.target == "" {
			target = r.defaultSet
		}
		if sub.pad && c.numerator != 0 {
			scaled := c.numerator
			for scaled <= math.MaxUint64/10 && scaled*10 < c.denominator {
				if !r.number(php.Int(0), target, depth) {
					return false
				}
				r.output.WriteByte(' ')
				scaled *= 10
			}
		}
		replacement = php.Int(int64(c.numerator))
	case sub.operator == '<' && c.kind == contextNumber:
		switch {
		case decimalPattern && !c.hasRemainder:
			replacement = php.Float(math.Abs(value) / float64(c.divisor))
		case n.IsInt():
			replacement = php.Int(int64(unsignedAbs(n.Int64()) / c.divisor))
		default:
			replacement = php.Int(int64(min(math.Floor(math.Abs(value)/float64(c.divisor)), floatSubstitutionLimit)))
		}
	case sub.operator == '>' && c.kind == contextNumber:
		switch {
		case n.IsInt():
			replacement = php.Int(int64(unsignedAbs(n.Int64()) % c.divisor))
		case decimalPattern:
			replacement = php.Float(math.Mod(math.Abs(value), float64(c.divisor)))
		default:
			replacement = php.Int(saturatedInt(math.Mod(math.Abs(value), float64(c.divisor))))
		}
		if sub.triple {
			return r.numericRule(replacement, name, c.previous, depth)
		}
	default:
		return false
	}
	if decimalPattern {
		r.output.WriteString(r.style.formatRule(replacement, target))
		return true
	}
	return r.number(replacement, target, depth)
}

func saturatedInt(n float64) int64 {
	switch {
	case math.IsNaN(n):
		return 0
	case n >= 1<<63:
		return math.MaxInt64
	case n <= -1<<63:
		return math.MinInt64
	default:
		return int64(n)
	}
}

func (r *ruleRenderer) fraction(value float64, target string, depth int) bool {
	rs := r.book[target]
	if rs == nil {
		return false
	}
	best := -1
	var numerator uint64
	distance := math.Inf(1)
	for index, rule := range rs.numeric {
		exact := value * float64(rule.base)
		rounded := math.Round(exact)
		candidate := math.Abs(exact-rounded) / float64(rule.base)
		if candidate+1e-16 < distance {
			best, numerator, distance = index, uint64(max(0, rounded)), candidate
		}
	}
	if best < 0 {
		return false
	}
	denominator := rs.numeric[best].base
	if numerator != 1 && best+1 < len(rs.numeric) && rs.numeric[best+1].base == denominator {
		best++
	}
	return r.expand(php.Float(value), target, &rs.numeric[best], ruleContext{
		kind: contextFraction, denominator: denominator, numerator: numerator,
	}, depth)
}

func pluralOperand(n php.PhpNumber, c ruleContext) uint64 {
	divisor := uint64(1)
	switch c.kind {
	case contextNumber:
		divisor = c.divisor
	case contextFraction:
		return c.numerator
	}
	if n.IsInt() {
		return unsignedAbs(int64(int32(unsignedAbs(n.Int64()) / divisor)))
	}
	f := math.Abs(n.Float64())
	if f < 1 {
		// ICU adds half before truncating the plural operand. The sum can
		// round to one even when the displayed decimal rounds to zero.
		return uint64(f*float64(divisor) + 0.5)
	}
	if f /= float64(divisor); f <= math.MaxInt32 {
		return uint64(f)
	}
	return 0
}
