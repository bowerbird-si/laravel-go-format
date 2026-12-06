package php

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Sprintf implements PHP sprintf() (PHP 8.4 bare-dot precision), e.g. Sprintf("%02d", 3).
func Sprintf(pattern string, args ...any) (string, error) {
	return SprintfWithLimits(pattern, format.DefaultLimits(), args...)
}

// SprintfWithLimits implements PHP sprintf() with a ceiling on output bytes.
func SprintfWithLimits(pattern string, limits Limits, args ...any) (string, error) {
	return sprintf(pattern, limits, false, args)
}

// SprintfPHP85 implements PHP 8.5 sprintf(), which treats a bare dot as zero float precision.
func SprintfPHP85(pattern string, args ...any) (string, error) {
	return sprintf(pattern, format.DefaultLimits(), true, args)
}

// SprintfBytes implements PHP sprintf() with byte output, e.g. SprintfBytes("%c", 255).
func SprintfBytes(pattern string, args ...any) ([]byte, error) {
	return SprintfBytesWithLimits(pattern, format.DefaultLimits(), args...)
}

// SprintfBytesWithLimits implements PHP sprintf() with byte output and a byte ceiling.
func SprintfBytesWithLimits(pattern string, limits Limits, args ...any) ([]byte, error) {
	s, e := SprintfWithLimits(pattern, limits, args...)
	if e != nil {
		return nil, e
	}
	return []byte(s), nil
}

// Printf writes PHP printf() output and returns its byte count, e.g. Printf(w, "%d", 42).
func Printf(w io.Writer, pattern string, args ...any) (int, error) {
	return printTo(w, pattern, printScalar, args)
}

// Fprintf implements PHP fprintf(), including raw byte output from %c.
func Fprintf(w io.Writer, pattern string, args ...any) (int, error) {
	return printTo(w, pattern, printFile, args)
}

func printTo(w io.Writer, pattern string, kind printKind, args []any) (int, error) {
	s, e := sprintfWithKind(pattern, format.DefaultLimits(), false, args, kind)
	if e != nil {
		return 0, e
	}
	n, e := io.WriteString(w, s)
	if e == nil && n != len(s) {
		e = io.ErrShortWrite
	}
	if e != nil {
		return n, format.NewError(format.KindWriteFailed, e.Error())
	}
	return n, nil
}

// Vprintf implements PHP vprintf(), taking arguments in PHP array insertion order.
func Vprintf(w io.Writer, pattern string, values any) (int, error) {
	a, e := requireArray(values, "vprintf")
	if e != nil {
		return 0, e
	}
	args := make([]any, a.Len())
	for i, item := range a.entries {
		args[i] = item.Value
	}
	return printTo(w, pattern, printArray, args)
}

type printKind uint8

const (
	printScalar printKind = iota
	printFile
	printArray
)

type formatParser struct {
	rest    string
	next    int
	missing int
	args    []any
	limits  Limits
	php85   bool
	out     strings.Builder
}

func sprintf(pattern string, limits Limits, php85 bool, args []any) (string, error) {
	return sprintfWithKind(pattern, limits, php85, args, printScalar)
}

func sprintfWithKind(pattern string, limits Limits, php85 bool, args []any, kind printKind) (string, error) {
	p := formatParser{rest: pattern, args: args, limits: limits, php85: php85}
	for {
		i := strings.IndexByte(p.rest, '%')
		if i < 0 {
			break
		}
		if e := p.write(p.rest[:i]); e != nil {
			return "", e
		}
		p.rest = p.rest[i+1:]
		if p.take('%') {
			if e := p.write("%"); e != nil {
				return "", e
			}
		} else if e := p.directive(); e != nil {
			return "", e
		}
	}
	if p.missing > 0 {
		if kind == printArray {
			return "", format.InvalidArgument(fmt.Sprintf("The arguments array must contain %d items, %d given", p.missing, len(args)))
		}
		overhead := 1
		if kind == printFile {
			overhead = 2
		}
		return "", format.NewError(format.KindArgumentCount, fmt.Sprintf("%d arguments are required, %d given", p.missing+overhead, len(args)+overhead))
	}
	if e := p.write(p.rest); e != nil {
		return "", e
	}
	return p.out.String(), nil
}

func (p *formatParser) write(s string) error {
	if e := p.limits.CheckGrowth(p.out.Len(), len(s)); e != nil {
		return e
	}
	p.out.WriteString(s)
	return nil
}
func (p *formatParser) take(b byte) bool {
	if len(p.rest) > 0 && p.rest[0] == b {
		p.rest = p.rest[1:]
		return true
	}
	return false
}
func (p *formatParser) digits() int {
	i := 0
	for ; i < len(p.rest) && p.rest[i] >= '0' && p.rest[i] <= '9'; i++ {
	}
	return i
}
func (p *formatParser) number(n int) (int, error) {
	v, e := strconv.ParseInt(p.rest[:n], 10, 32)
	p.rest = p.rest[n:]
	return int(v), e
}
func (p *formatParser) position() (int, error) {
	n := p.digits()
	if n == 0 || n == len(p.rest) || p.rest[n] != '$' {
		return -1, nil
	}
	v, e := p.number(n)
	p.rest = p.rest[1:]
	if e != nil || v < 1 || v >= math.MaxInt32 {
		return -1, format.InvalidArgument("Argument number specifier must be greater than zero and less than 2147483647")
	}
	return v - 1, nil
}
func (p *formatParser) argument(pos int) (PhpValue, bool) {
	if pos < 0 {
		pos = p.next
		p.next++
	}
	if pos >= len(p.args) {
		p.missing = max(p.missing, pos+1)
		return PhpValue{}, false
	}
	return Value(p.args[pos]), true
}
func (p *formatParser) measure(precision, skipArgument bool) (int, bool, bool, error) {
	name, lo := "Width", int64(0)
	if precision {
		name = "Precision"
	}
	if p.take('*') {
		pos, e := p.position()
		if e != nil {
			return 0, false, false, e
		}
		if skipArgument {
			return 0, false, true, nil
		}
		v, ok := p.argument(pos)
		if !ok {
			return 0, false, true, nil
		}
		n, ok := v.data.(int64)
		if !ok {
			return 0, false, false, format.InvalidArgument(name + " must be an integer")
		}
		if precision {
			lo = -1
		}
		if n < lo || n > math.MaxInt32 {
			return 0, false, false, format.InvalidArgument(fmt.Sprintf("%s must be between %d and 2147483647", name, lo))
		}
		return int(n), true, false, nil
	}
	n := p.digits()
	if n == 0 {
		return 0, false, false, nil
	}
	v, e := p.number(n)
	if e != nil {
		return 0, false, false, format.InvalidArgument(name + " must be between 0 and 2147483647")
	}
	return v, true, false, nil
}
func (p *formatParser) directive() error {
	pos, e := p.position()
	if e != nil {
		return e
	}
	s := printStyle{pad: ' '}
flags:
	for len(p.rest) > 0 {
		b := p.rest[0]
		switch b {
		case '-':
			s.left = true
		case '+':
			s.plus = true
		case '0', ' ':
			s.pad = b
		case '\'':
			if len(p.rest) < 2 {
				return format.InvalidArgument("Missing padding character")
			}
			s.pad = p.rest[1]
			p.rest = p.rest[1:]
		default:
			break flags
		}
		p.rest = p.rest[1:]
	}
	width, _, skipArgument, e := p.measure(false, false)
	s.width = width
	if e != nil {
		return e
	}
	var precision int
	var hasPrecision bool
	dot := p.take('.')
	if dot {
		precision, hasPrecision, skipArgument, e = p.measure(true, skipArgument)
		if e != nil {
			return e
		}
	}
	p.take('l')
	var spec byte
	if len(p.rest) > 0 {
		spec = p.rest[0]
		p.rest = p.rest[1:]
	}
	g := strings.IndexByte("gGhH", spec) >= 0
	if precision == -1 && !g {
		return format.InvalidArgument("Precision -1 is only supported for %g, %G, %h and %H")
	}
	if skipArgument {
		return nil
	}
	v, ok := p.argument(pos)
	if !ok {
		return nil
	}
	var text string
	var sign byte
	var integer bool
	switch spec {
	case '%':
		return p.write("%")
	case 'c':
		return p.write(string([]byte{byte(Intval(v))}))
	case 's':
		text = Strval(v)
		if hasPrecision {
			text = text[:min(len(text), precision)]
		}
	case 'd':
		n := Intval(v)
		u := uint64(n)
		if n < 0 {
			u = -u
		}
		sign = s.sign(n < 0)
		text = strconv.FormatUint(u, 10)
		integer = true
	case 'u':
		text = strconv.FormatUint(uint64(Intval(v)), 10)
		integer = true
	case 'b', 'o', 'x', 'X':
		if !hasPrecision {
			base := 16
			if spec == 'b' {
				base = 2
			} else if spec == 'o' {
				base = 8
			}
			text = strconv.FormatUint(uint64(Intval(v)), base)
			if spec == 'X' {
				text = Strtoupper(text)
			}
		}
	case 'e', 'E', 'f', 'F', 'g', 'G', 'h', 'H':
		f := Floatval(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			replace := s.plus && !s.left && s.pad == '0'
			if math.IsNaN(f) {
				if replace {
					return p.write("+aN")
				}
				return p.write("NaN")
			}
			if math.IsInf(f, -1) {
				return p.write("-INF")
			}
			if replace {
				return p.write("+NF")
			}
			return p.write("INF")
		}
		places := 6
		if hasPrecision || dot && p.php85 {
			places = min(53, max(0, precision))
		}
		marker := byte('e')
		if spec == asciiUpper(spec) {
			marker = 'E'
		}
		a := math.Abs(f)
		if g {
			significant := max(1, places)
			if precision == -1 {
				significant = 0
			}
			text = general(a, significant, marker)
			sign = s.sign(math.Signbit(f))
		} else {
			if e := p.limits.CheckGrowth(p.out.Len(), places+1); e != nil {
				return e
			}
			sign = s.sign(f < 0)
			if spec == 'e' || spec == 'E' {
				m, exp, _ := strings.Cut(strconv.FormatFloat(a, 'e', places, 64), "e")
				n, _ := strconv.Atoi(exp)
				text = fmt.Sprintf("%s%c%+d", m, marker, n)
			} else {
				text = strconv.FormatFloat(a, 'f', places, 64)
			}
		}
	default:
		if spec == 0 {
			return format.InvalidArgument("Missing format specifier at end of string")
		}
		return format.InvalidArgument(fmt.Sprintf("Unknown format specifier \"%c\"", spec))
	}
	return p.field(s, text, sign, integer)
}

type printStyle struct {
	pad        byte
	left, plus bool
	width      int
}

func (s printStyle) sign(neg bool) byte {
	if neg {
		return '-'
	}
	if s.plus {
		return '+'
	}
	return 0
}
func (p *formatParser) field(s printStyle, text string, sign byte, integer bool) error {
	n := len(text) + boolInt(sign != 0)
	pad := max(0, s.width-n)
	if e := p.limits.CheckGrowth(p.out.Len(), n+pad); e != nil {
		return e
	}
	b := s.pad
	if integer && s.left && b == '0' {
		b = ' '
	}
	if !s.left && b == '0' {
		if sign != 0 {
			p.out.WriteByte(sign)
		}
		sign = 0
	}
	if !s.left && pad > 0 {
		p.out.WriteString(strings.Repeat(string([]byte{b}), pad))
	}
	if sign != 0 {
		p.out.WriteByte(sign)
	}
	p.out.WriteString(text)
	if s.left && pad > 0 {
		p.out.WriteString(strings.Repeat(string([]byte{b}), pad))
	}
	return nil
}
