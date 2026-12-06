package php

import (
	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/str"
)

const (
	// PREG_SPLIT_NO_EMPTY is PHP's preg_split flag to omit empty fields and captures.
	PREG_SPLIT_NO_EMPTY = 1
	// PREG_SPLIT_DELIM_CAPTURE is PHP's preg_split flag to include captured delimiters.
	PREG_SPLIT_DELIM_CAPTURE = 2
	// PREG_SPLIT_OFFSET_CAPTURE is PHP's preg_split flag to include byte offsets.
	PREG_SPLIT_OFFSET_CAPTURE = 4
)

// SplitOptions is the PHP preg_split() limit and flag bitmask, e.g. SplitOptions{Limit: 2}.
type SplitOptions struct {
	// Limit is PHP preg_split()'s field limit, with zero and -1 meaning unlimited.
	Limit int
	// Flags are PHP preg_split()'s flags, e.g. PREG_SPLIT_NO_EMPTY.
	Flags int
}

// SplitPart is a PHP preg_split() field, optionally carrying its original byte offset.
type SplitPart struct {
	// Text is the PHP preg_split() field as arbitrary bytes.
	Text []byte
	// Offset is the PHP byte offset, or -1 if not requested or the capture did not participate.
	Offset int
}

// PregSplit implements PHP preg_split() for the PCRE subset supported by str.
// For example, PregSplit("/,/", "a,b") returns the byte fields "a" and "b".
func PregSplit[T bytesOrString](pattern string, subject T) ([]SplitPart, error) {
	return PregSplitWith(pattern, subject, SplitOptions{})
}

// PregSplitWith implements PHP preg_split() with a limit and flags, e.g. PREG_SPLIT_DELIM_CAPTURE.
func PregSplitWith[T bytesOrString](pattern string, subject T, options SplitOptions) ([]SplitPart, error) {
	return PregSplitWithLimits(pattern, subject, options, format.DefaultLimits())
}

// PregSplitWithLimits implements PHP preg_split() with output byte and item ceilings.
// It shares the time-bounded matcher used by Stringable::split.
func PregSplitWithLimits[T bytesOrString](pattern string, subject T, options SplitOptions, limits Limits) ([]SplitPart, error) {
	parts, err := str.SplitRegexWithLimits(pattern, string(subject), options.Limit, options.Flags, limits)
	if err != nil {
		return nil, err
	}
	out := make([]SplitPart, len(parts))
	for i, part := range parts {
		if part.Offset >= 0 {
			out[i].Text = []byte(part.Text)
		}
		out[i].Offset = -1
		if options.Flags&PREG_SPLIT_OFFSET_CAPTURE != 0 {
			out[i].Offset = part.Offset
		}
	}
	return out, nil
}
