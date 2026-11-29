package krid

import "strings"

// PhoneRule validates Korean phone numbers. "+82" and "82" prefixes are accepted
// and normalized to the domestic form.
type PhoneRule struct{ mobileOnly, legacy bool }

var (
	Phone  PhoneRule                     // any number in the band table
	Mobile = PhoneRule{mobileOnly: true} // 010 only, unless AllowLegacy
)

// AllowLegacy also accepts the old mobile prefixes 011 and 016–019.
func (r PhoneRule) AllowLegacy() PhoneRule { r.legacy = true; return r }

// PhoneNo is a validated phone number in domestic form.
type PhoneNo struct {
	d     digits
	kind  PhoneKind
	split uint8
}

func (r PhoneRule) Parse(s string) (PhoneNo, error) {
	t := strings.TrimLeft(s, " \t")
	plus := strings.HasPrefix(t, "+")
	if plus {
		t = t[1:]
	}
	d, err := normalize(t, 14, "()")
	if err != nil {
		return PhoneNo{}, err
	}
	// Domestic numbers start with 0 or 1, so a leading 82 is always the country code.
	cc := d.has("82")
	if cc {
		copy(d.b[:], d.b[2:d.n])
		d.n -= 2
		if d.n == 0 || d.b[0] != '0' {
			copy(d.b[1:], d.b[:d.n])
			d.b[0] = '0'
			d.n++
		}
		clear(d.b[d.n:]) // keep values comparable with ==
	}
	if d.n == 0 || d.n > 12 {
		return PhoneNo{}, ErrLength
	}
	if plus && !cc {
		return PhoneNo{}, ErrPrefix
	}
	var e *phonePrefix
	for i := range phoneTable {
		if d.has(phoneTable[i].prefix) {
			e = &phoneTable[i]
			break
		}
	}
	if e == nil {
		return PhoneNo{}, ErrPrefix
	}
	if d.n < e.min || d.n > e.max {
		return PhoneNo{}, ErrLength
	}
	if e.exch && d.b[len(e.prefix)] < '2' {
		return PhoneNo{}, ErrPrefix
	}
	if e.kind == KindLegacyMobile && !r.legacy {
		return PhoneNo{}, ErrPrefix
	}
	if r.mobileOnly && e.kind != KindMobile && e.kind != KindLegacyMobile {
		return PhoneNo{}, ErrPrefix
	}
	return PhoneNo{d: d, kind: e.kind, split: e.split}, nil
}

func (r PhoneRule) Valid(s string) bool { _, err := r.Parse(s); return err == nil }

// Mask hides the middle group: "010-****-6789". Representative numbers and input
// that does not parse keep only the last 4 digits ("****-1234"), so masks of the
// same number from different rules never combine into the whole number.
func (r PhoneRule) Mask(s string) string {
	p, err := r.Parse(s)
	if err != nil || p.kind == KindRepresentative {
		return maskDigits(s, 0, 4)
	}
	// The national digits after the prefix are a suffix of the input digits, even with +82.
	return maskDigits(s, -(int(p.d.n) - int(p.split)), 4)
}

func (p PhoneNo) String() string  { return p.d.str() }
func (p PhoneNo) Kind() PhoneKind { return p.kind }
func (p PhoneNo) IsZero() bool    { return p.d.n == 0 }

// Format returns the hyphenated form: "010-2345-6789", "02-312-4567", "1588-1234".
func (p PhoneNo) Format() string { return p.d.join(int(p.split), int(p.d.n)-4) }

// E164 returns "+82…". Representative numbers (15xx etc.) have no E.164 form: ErrPrefix.
func (p PhoneNo) E164() (string, error) {
	if p.d.n == 0 || p.kind == KindRepresentative {
		return "", ErrPrefix
	}
	return "+82" + string(p.d.b[1:p.d.n]), nil
}

func (p PhoneNo) MarshalText() ([]byte, error) { return []byte(p.d.str()), nil }

// UnmarshalText uses Phone with legacy prefixes allowed, to not reject stored data.
func (p *PhoneNo) UnmarshalText(b []byte) error {
	return unmarshalText(p, b, Phone.AllowLegacy().Parse)
}
