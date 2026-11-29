package krid

// ZipRule validates 우편번호: 5 digits (국가기초구역번호, since August 2015).
// Whether the code is actually assigned is not checked.
type ZipRule struct{}

// Zip is the rule for 우편번호.
var Zip ZipRule

// ZipCode is a validated 5-digit postal code.
type ZipCode struct {
	_ [0]*ZipCode // blocks conversion from other number types with the same layout
	d digits
}

// Parse normalizes s and validates it. Errors: ErrChars, ErrLegacyZip for the
// old 6-digit format (so forms can say so), ErrLength otherwise.
func (ZipRule) Parse(s string) (ZipCode, error) {
	d, err := normalize(s, 6, "")
	if err != nil {
		return ZipCode{}, err
	}
	switch d.n {
	case 5:
		return ZipCode{d: d}, nil
	case 6:
		return ZipCode{}, ErrLegacyZip
	}
	return ZipCode{}, ErrLength
}

// Valid reports whether Parse succeeds. It does not allocate.
func (r ZipRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// String returns the 5 digits.
func (z ZipCode) String() string { return z.d.str() }

// Format returns the 5 digits; postal codes have no separators.
func (z ZipCode) Format() string { return z.d.str() }

// IsZero reports whether z is the empty zero value.
func (z ZipCode) IsZero() bool { return z.d.n == 0 }

// MarshalText returns the 5 digits.
func (z ZipCode) MarshalText() ([]byte, error) { return []byte(z.d.str()), nil }

// UnmarshalText parses b with Zip. Empty input gives the zero value.
func (z *ZipCode) UnmarshalText(b []byte) error {
	return unmarshalText(z, b, ZipRule{}.Parse)
}
