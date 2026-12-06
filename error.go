package format

import (
	"errors"
	"math"
)

// ErrorKind categorizes errors returned by formatting functions.
type ErrorKind int

const (
	// KindInvalidArgument indicates an invalid argument or PHP ValueError.
	KindInvalidArgument ErrorKind = iota + 1
	// KindTypeError indicates a PHP TypeError.
	KindTypeError
	// KindArgumentCount indicates a PHP ArgumentCountError.
	KindArgumentCount
	// KindJSONException indicates a PHP JsonException.
	KindJSONException
	// KindArrayIndexOverflow indicates a PHP Error when appending past MaxInt64.
	KindArrayIndexOverflow
	// KindUnsupported indicates valid PHP input not supported by this port.
	KindUnsupported
	// KindLimitExceeded indicates an output byte, collection, depth, or regex limit was exceeded.
	KindLimitExceeded
	// KindWriteFailed indicates an io.Writer rejected output.
	KindWriteFailed
)

// Sentinel errors matched via errors.Is against *Error values.
var (
	ErrInvalidArgument    = errors.New("format: invalid argument")
	ErrTypeError          = errors.New("format: type error")
	ErrArgumentCount      = errors.New("format: argument count error")
	ErrJSONException      = errors.New("format: json exception")
	ErrArrayIndexOverflow = errors.New("format: array index overflow")
	ErrUnsupported        = errors.New("format: unsupported")
	ErrLimitExceeded      = errors.New("format: limit exceeded")
	ErrWriteFailed        = errors.New("format: write failed")
)

// Error is a typed error from a formatting helper.
type Error struct {
	kind    ErrorKind
	message string
}

// NewError creates a typed Error with the given kind and message.
func NewError(kind ErrorKind, message string) *Error {
	return &Error{kind: kind, message: message}
}

// InvalidArgument returns an Error of KindInvalidArgument.
func InvalidArgument(message string) *Error {
	return NewError(KindInvalidArgument, message)
}

// Unsupported returns an Error of KindUnsupported.
func Unsupported(message string) *Error {
	return NewError(KindUnsupported, message)
}

// Kind returns the error's category.
func (e *Error) Kind() ErrorKind {
	if e == nil {
		return 0
	}
	return e.kind
}

// Message returns the error's message text.
func (e *Error) Message() string {
	if e == nil {
		return ""
	}
	return e.message
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.message
}

// Unwrap returns the sentinel error matching e.Kind for errors.Is.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	switch e.kind {
	case KindInvalidArgument:
		return ErrInvalidArgument
	case KindTypeError:
		return ErrTypeError
	case KindArgumentCount:
		return ErrArgumentCount
	case KindJSONException:
		return ErrJSONException
	case KindArrayIndexOverflow:
		return ErrArrayIndexOverflow
	case KindUnsupported:
		return ErrUnsupported
	case KindLimitExceeded:
		return ErrLimitExceeded
	case KindWriteFailed:
		return ErrWriteFailed
	default:
		return nil
	}
}

// Limits configures resource budgets for fallible PHP and Laravel formatting helpers.
type Limits struct {
	// MaxOutputBytes is the maximum output or intermediate result size in bytes.
	MaxOutputBytes int
	// MaxCollectionItems is the maximum number of items in a returned collection.
	MaxCollectionItems int
}

// DefaultLimits returns the default 8 MiB / 100,000-item budget.
func DefaultLimits() Limits {
	return Limits{
		MaxOutputBytes:     8 * 1024 * 1024,
		MaxCollectionItems: 100_000,
	}
}

// UnlimitedLimits returns an unbounded Limits budget for trusted library calls.
func UnlimitedLimits() Limits {
	return Limits{
		MaxOutputBytes:     math.MaxInt,
		MaxCollectionItems: math.MaxInt,
	}
}

// CheckOutput verifies bytes fits within MaxOutputBytes.
func (l Limits) CheckOutput(bytes int) error {
	return l.CheckGrowth(0, bytes)
}

// CheckGrowth verifies current + extra fits within MaxOutputBytes without overflow.
func (l Limits) CheckGrowth(current, extra int) error {
	if current < 0 || extra < 0 || current > l.MaxOutputBytes || extra > l.MaxOutputBytes-current {
		return NewError(KindLimitExceeded, "formatting output byte limit exceeded")
	}
	return nil
}

// ArrayDepthLimit is the maximum nesting depth allowed for PHP arrays.
const ArrayDepthLimit = 512

// CheckArrayDepth verifies depth is below ArrayDepthLimit.
func CheckArrayDepth(depth int) error {
	if depth >= ArrayDepthLimit {
		return NewError(KindLimitExceeded, "PHP array nesting limit exceeded")
	}
	return nil
}
