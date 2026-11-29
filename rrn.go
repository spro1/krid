package krid

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/spro1/krid/internal/checksum"
)

// RRNRule validates 주민등록번호. By default it checks length, birth date and the
// 7th digit only, because numbers issued from October 2020 use random trailing
// digits and may fail the old checksum. Use Strict for the checksum.
type RRNRule struct{ strict bool }

// FRNRule validates 외국인등록번호. Same structure and defaults as RRNRule.
type FRNRule struct{ strict bool }

var (
	// RRN validates 주민등록번호 (resident registration number) without the checksum.
	RRN RRNRule
	// FRN validates 외국인등록번호 (foreigner registration number) without the checksum.
	FRN FRNRule
)

// Strict also checks the legacy checksum. Only for numbers issued before October 2020.
func (RRNRule) Strict() RRNRule { return RRNRule{strict: true} }

// Strict also checks the legacy checksum. Only for numbers issued before October 2020.
func (FRNRule) Strict() FRNRule { return FRNRule{strict: true} }

// Parse normalizes s and validates it. Hyphens, spaces, tabs, dots and full-width
// digits are accepted. Errors, in order of precedence: ErrChars, ErrLength,
// ErrPrefix (7th digit not 1–4, 9 or 0), ErrDate, ErrChecksum (Strict only).
func (r RRNRule) Parse(s string) (ResidentNo, error) {
	id, err := parseID(s, false, r.strict)
	return ResidentNo{idNo: id}, err
}

// Parse normalizes s and validates it like RRNRule.Parse, except that the 7th
// digit must be 5–8.
func (r FRNRule) Parse(s string) (ForeignNo, error) {
	id, err := parseID(s, true, r.strict)
	return ForeignNo{idNo: id}, err
}

// Valid reports whether Parse succeeds. It does not allocate.
func (r RRNRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Valid reports whether Parse succeeds. It does not allocate.
func (r FRNRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Mask keeps the birth date and 7th digit: "900101-1******".
func (RRNRule) Mask(s string) string { return maskDigits(s, 7, 0) }

// Mask keeps the birth date and 7th digit: "900101-5******".
func (FRNRule) Mask(s string) string { return maskDigits(s, 7, 0) }

// ResidentNo is a validated 주민등록번호. String, %v, %s, %q, %#v and slog
// attributes print the masked value; call Reveal or Format for the original.
//
// MarshalText returns the original so JSON round-trips. Anything that encodes
// through it therefore prints the original: json.Marshal or xml.Marshal of a
// containing struct or slice, slog's JSON handler given such a struct, and
// third-party JSON loggers.
type ResidentNo struct {
	_ [0]*ResidentNo // blocks conversion from ForeignNo
	idNo
}

// ForeignNo is a validated 외국인등록번호. Printing and encoding behave like ResidentNo.
type ForeignNo struct {
	_ [0]*ForeignNo // blocks conversion from ResidentNo
	idNo
}

// UnmarshalText parses b with RRN. Empty input gives the zero value.
func (n *ResidentNo) UnmarshalText(b []byte) error {
	return unmarshalText(n, b, RRNRule{}.Parse)
}

// UnmarshalText parses b with FRN. Empty input gives the zero value.
func (n *ForeignNo) UnmarshalText(b []byte) error {
	return unmarshalText(n, b, FRNRule{}.Parse)
}

// idNo stores its digits scrambled so a reflective dump (fmt of an unexported
// struct field, which bypasses String) does not show them in clear.
// This is obfuscation against accidental logging, not encryption.
type idNo struct{ x digits }

var idKey = [16]byte{0xa5, 0x3c, 0x96, 0x5a, 0xc3, 0x69, 0x0f, 0xf0, 0x5a, 0xa5, 0x96, 0x3c, 0x69, 0xc3, 0xf0, 0x0f}

// scramble is its own inverse.
func scramble(d digits) digits {
	for i := range d.b {
		d.b[i] ^= idKey[i]
	}
	return d
}

func (n idNo) d() digits { return scramble(n.x) }

func (n idNo) masked() string {
	if n.x.n != 13 {
		return ""
	}
	d := n.d()
	return string(d.b[:7]) + "******"
}

// String returns the masked value, e.g. "9001011******".
func (n idNo) String() string { return n.masked() }

// GoString masks %#v output too.
func (n idNo) GoString() string { return strconv.Quote(n.masked()) }

// LogValue masks the value in log/slog.
func (n idNo) LogValue() slog.Value { return slog.StringValue(n.masked()) }

// Format returns the original with a hyphen: "900101-1234567".
func (n idNo) Format() string { return n.d().join(6) }

// Reveal returns the original digits.
func (n idNo) Reveal() string { return n.d().str() }

// IsZero reports whether the value is the empty zero value.
func (n idNo) IsZero() bool { return n.x.n == 0 }

// MarshalText returns the original digits so JSON round-trips.
// Marshalling a struct that holds this value therefore exposes it.
func (n idNo) MarshalText() ([]byte, error) { return []byte(n.d().str()), nil }

// Birth returns the birth date in UTC, or the zero time for an empty value.
func (n idNo) Birth() time.Time {
	if n.x.n != 13 {
		return time.Time{}
	}
	y, m, d := birth(n.d())
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

// Female reports whether the 7th digit is even.
func (n idNo) Female() bool { return n.x.n == 13 && (n.d().b[6]-'0')%2 == 0 }

func two(b []byte) int { return int(b[0]-'0')*10 + int(b[1]-'0') }

func century(c byte) (base int, foreign, ok bool) {
	switch c {
	case '1', '2':
		return 1900, false, true
	case '3', '4':
		return 2000, false, true
	case '9', '0':
		return 1800, false, true
	case '5', '6':
		return 1900, true, true
	case '7', '8':
		return 2000, true, true
	}
	return 0, false, false
}

func birth(d digits) (y, m, day int) {
	base, _, _ := century(d.b[6])
	return base + two(d.b[0:2]), two(d.b[2:4]), two(d.b[4:6])
}

func daysIn(y, m int) int {
	switch m {
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

func parseID(s string, foreign, strict bool) (idNo, error) {
	d, err := parseFixed(s, 13)
	if err != nil {
		return idNo{}, err
	}
	if _, f, ok := century(d.b[6]); !ok || f != foreign {
		return idNo{}, ErrPrefix
	}
	// Future dates are accepted: depending on the clock would make results drift.
	y, m, day := birth(d)
	if m < 1 || m > 12 || day < 1 || day > daysIn(y, m) {
		return idNo{}, ErrDate
	}
	if strict {
		want := checksum.RRN(d.b[:12])
		if foreign {
			want = checksum.FRN(d.b[:12])
		}
		if want != d.b[12] {
			return idNo{}, ErrChecksum
		}
	}
	return idNo{scramble(d)}, nil
}
