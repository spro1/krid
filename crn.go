package krid

import "github.com/spro1/krid/internal/checksum"

// CRNRule validates 법인등록번호 (corporate registration number): 13 digits and checksum.
type CRNRule struct{}

// CRN is the rule for 법인등록번호.
var CRN CRNRule

// CorpNo is a validated 법인등록번호. The zero value is empty.
type CorpNo struct {
	_ [0]*CorpNo // blocks conversion from other number types with the same layout
	d digits
}

// Parse normalizes s and validates it. Hyphens, spaces, tabs, dots and full-width
// digits are accepted. Errors, in order of precedence: ErrChars, ErrLength,
// ErrPrefix (all zeros), ErrChecksum.
func (CRNRule) Parse(s string) (CorpNo, error) {
	d, err := parseFixed(s, 13)
	if err != nil {
		return CorpNo{}, err
	}
	if d.zero() {
		return CorpNo{}, ErrPrefix
	}
	if checksum.CRN(d.b[:12]) != d.b[12] {
		return CorpNo{}, ErrChecksum
	}
	return CorpNo{d: d}, nil
}

// Valid reports whether Parse succeeds. It does not allocate.
func (r CRNRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Mask keeps only the first 6 digits: "110111-*******". Extra digits are hidden too.
func (CRNRule) Mask(s string) string { return maskDigits(s, 6, 0) }

// String returns the 13 digits without separators.
func (n CorpNo) String() string { return n.d.str() }

// Format returns the hyphenated form "110111-1234567".
func (n CorpNo) Format() string { return n.d.join(6) }

// IsZero reports whether n is the empty zero value.
func (n CorpNo) IsZero() bool { return n.d.n == 0 }

// MarshalText returns the digits without separators.
func (n CorpNo) MarshalText() ([]byte, error) { return []byte(n.d.str()), nil }

// UnmarshalText parses b with CRN. Empty input gives the zero value.
func (n *CorpNo) UnmarshalText(b []byte) error {
	return unmarshalText(n, b, CRNRule{}.Parse)
}
