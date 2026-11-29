package krid

import "github.com/spro1/krid/internal/checksum"

// CRNRule validates 법인등록번호 (13 digits, checksum).
type CRNRule struct{}

// CRN is the rule for 법인등록번호.
var CRN CRNRule

// CorpNo is a validated 법인등록번호. The zero value is empty.
type CorpNo struct{ d digits }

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
	return CorpNo{d}, nil
}

func (r CRNRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Mask keeps only the first 6 digits: "110111-*******". Extra digits are hidden too.
func (CRNRule) Mask(s string) string { return maskDigits(s, 6, 0) }

func (n CorpNo) String() string               { return n.d.str() }
func (n CorpNo) Format() string               { return n.d.join(6) }
func (n CorpNo) IsZero() bool                 { return n.d.n == 0 }
func (n CorpNo) MarshalText() ([]byte, error) { return []byte(n.d.str()), nil }

func (n *CorpNo) UnmarshalText(b []byte) error {
	return unmarshalText(n, b, CRN.Parse)
}
