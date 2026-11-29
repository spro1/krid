package krid

import "github.com/spro1/krid/internal/checksum"

// BRNRule validates 사업자등록번호 (business registration number): 10 digits,
// component ranges and checksum.
type BRNRule struct{}

// BRN is the rule for 사업자등록번호.
var BRN BRNRule

// BizNo is a validated 사업자등록번호. The zero value is empty.
type BizNo struct {
	_ [0]*BizNo // blocks conversion from other number types with the same layout
	d digits
}

// Parse normalizes s and validates it. Hyphens, spaces, tabs, dots and full-width
// digits are accepted. Errors, in order of precedence: ErrChars, ErrLength,
// ErrPrefix (component ranges, including 000-00-00000), ErrChecksum.
func (BRNRule) Parse(s string) (BizNo, error) {
	d, err := parseFixed(s, 10)
	if err != nil {
		return BizNo{}, err
	}
	// Component ranges as in python-stdnum (stdnum/kr/brn.py): tax office code
	// at least 101, type code not 00, serial not 0000. Also rejects 000-00-00000,
	// which passes the checksum and is a common placeholder.
	if string(d.b[:3]) < "101" || string(d.b[3:5]) == "00" || string(d.b[5:9]) == "0000" {
		return BizNo{}, ErrPrefix
	}
	if checksum.BRN(d.b[:9]) != d.b[9] {
		return BizNo{}, ErrChecksum
	}
	return BizNo{d: d}, nil
}

// Valid reports whether Parse succeeds. It does not allocate.
func (r BRNRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Mask keeps only the first 5 digits: "120-81-*****". Extra digits are hidden too.
func (BRNRule) Mask(s string) string { return maskDigits(s, 5, 0) }

// String returns the 10 digits without separators.
func (n BizNo) String() string { return n.d.str() }

// Format returns the hyphenated form "120-81-47521".
func (n BizNo) Format() string { return n.d.join(3, 5) }

// IsZero reports whether n is the empty zero value.
func (n BizNo) IsZero() bool { return n.d.n == 0 }

// MarshalText returns the digits without separators.
func (n BizNo) MarshalText() ([]byte, error) { return []byte(n.d.str()), nil }

// UnmarshalText parses b with BRN. Empty input gives the zero value.
func (n *BizNo) UnmarshalText(b []byte) error {
	return unmarshalText(n, b, BRNRule{}.Parse)
}

// BizKind is read from the middle two digits (4th–5th) of a 사업자등록번호.
type BizKind uint8

const (
	BizUnknown     BizKind = iota
	BizIndividual          // 개인 과세 (01–79)
	BizExempt              // 개인 면세 (90–99)
	BizCorpHQ              // 영리법인 본점 (81, 86, 87, 88)
	BizCorpBranch          // 영리법인 지점 (85)
	BizNonProfit           // 비영리법인 (82)
	BizGovernment          // 국가·지자체 (83)
	BizForeignCorp         // 외국법인 (84)
	BizOther               // 기타 (80, 89)
)

var bizKindNames = [...]string{"알 수 없음", "개인 과세", "개인 면세", "영리법인 본점", "영리법인 지점", "비영리법인", "국가·지자체", "외국법인", "기타"}

// String returns the Korean name of the business type.
func (k BizKind) String() string {
	if int(k) < len(bizKindNames) {
		return bizKindNames[k]
	}
	return bizKindNames[0]
}

// Kind reports the business type. Codes not in the table give BizUnknown;
// validation does not depend on it.
func (n BizNo) Kind() BizKind {
	// shortcut: code table is the commonly published one, not checked against 국세청 source.
	if n.d.n != 10 {
		return BizUnknown
	}
	c := int(n.d.b[3]-'0')*10 + int(n.d.b[4]-'0')
	switch {
	case c >= 1 && c <= 79:
		return BizIndividual
	case c >= 90:
		return BizExempt
	case c == 81 || c == 86 || c == 87 || c == 88:
		return BizCorpHQ
	case c == 85:
		return BizCorpBranch
	case c == 82:
		return BizNonProfit
	case c == 83:
		return BizGovernment
	case c == 84:
		return BizForeignCorp
	case c == 80 || c == 89:
		return BizOther
	}
	return BizUnknown
}
