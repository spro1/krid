package krid

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// digits holds ASCII digits in a fixed array so parsing never allocates.
type digits struct {
	b [16]byte
	n uint8
}

func (d digits) str() string { return string(d.b[:d.n]) }

func (d digits) has(p string) bool {
	return int(d.n) >= len(p) && string(d.b[:len(p)]) == p
}

func (d digits) zero() bool {
	for _, c := range d.b[:d.n] {
		if c != '0' {
			return false
		}
	}
	return true
}

// join inserts '-' before each cut position; cuts out of range are ignored.
func (d digits) join(cuts ...int) string {
	if d.n == 0 {
		return ""
	}
	var b strings.Builder
	prev := 0
	for _, c := range cuts {
		if c <= prev || c >= int(d.n) {
			continue
		}
		b.Write(d.b[prev:c])
		b.WriteByte('-')
		prev = c
	}
	b.Write(d.b[prev:d.n])
	return b.String()
}

func digitOf(r rune) (byte, bool) {
	switch {
	case r >= '0' && r <= '9':
		return byte(r), true
	case r >= '０' && r <= '９':
		return byte(r-'０') + '0', true
	}
	return 0, false
}

// normalize keeps digits (full-width ones become ASCII) and skips '-', ' ', '\t', '.'
// and any rune in extra. Any other rune is ErrChars; more than limit digits is ErrLength.
func normalize(s string, limit int, extra string) (digits, error) {
	var d digits
	over := false
	for _, r := range s {
		c, ok := digitOf(r)
		if !ok {
			if r == '-' || r == ' ' || r == '\t' || r == '.' || strings.ContainsRune(extra, r) {
				continue
			}
			return digits{}, ErrChars
		}
		if int(d.n) >= limit {
			over = true // keep scanning: ErrChars outranks ErrLength
			continue
		}
		d.b[d.n] = c
		d.n++
	}
	if over {
		return digits{}, ErrLength
	}
	return d, nil
}

// unmarshalText parses b into *dst; empty input resets *dst to the zero value.
func unmarshalText[T any](dst *T, b []byte, parse func(string) (T, error)) error {
	if len(b) == 0 {
		var zero T
		*dst = zero
		return nil
	}
	v, err := parse(string(b))
	if err == nil {
		*dst = v
	}
	return err
}

func parseFixed(s string, n int) (digits, error) {
	d, err := normalize(s, n, "")
	if err != nil {
		return digits{}, err
	}
	if int(d.n) != n {
		return digits{}, ErrLength
	}
	return d, nil
}

// maskDigits replaces digits of s with '*' from the from-th digit (negative counts
// from the end) up to, but not including, the last keepTail digits. Any Unicode
// number (digits, superscripts, circled numbers…) counts, wider than normalize
// accepts, so nothing digit-like slips through.
// Other bytes are kept as they were. It never validates and never panics.
func maskDigits(s string, from, keepTail int) string {
	n := 0
	for _, r := range s {
		if unicode.IsNumber(r) {
			n++
		}
	}
	if from < 0 {
		from += n
	}
	from = max(from, 0)
	to := n - keepTail
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if unicode.IsNumber(r) && i >= from && i < to {
			b.WriteByte('*')
		} else {
			b.WriteString(s[:size])
		}
		if unicode.IsNumber(r) {
			i++
		}
		s = s[size:]
	}
	return b.String()
}
