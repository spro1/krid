package krid

// ZipRule validates 우편번호: 5 digits (국가기초구역번호, since August 2015).
// Whether the code is actually assigned is not checked.
type ZipRule struct{}

// Zip is the rule for 우편번호.
var Zip ZipRule

// ZipCode is a validated 5-digit postal code.
type ZipCode struct{ d digits }

// Parse returns ErrLegacyZip for the old 6-digit format so forms can say so.
func (ZipRule) Parse(s string) (ZipCode, error) {
	d, err := normalize(s, 6, "")
	if err != nil {
		return ZipCode{}, err
	}
	switch d.n {
	case 5:
		return ZipCode{d}, nil
	case 6:
		return ZipCode{}, ErrLegacyZip
	}
	return ZipCode{}, ErrLength
}

func (r ZipRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

func (z ZipCode) String() string               { return z.d.str() }
func (z ZipCode) Format() string               { return z.d.str() }
func (z ZipCode) IsZero() bool                 { return z.d.n == 0 }
func (z ZipCode) MarshalText() ([]byte, error) { return []byte(z.d.str()), nil }

func (z *ZipCode) UnmarshalText(b []byte) error {
	return unmarshalText(z, b, Zip.Parse)
}
