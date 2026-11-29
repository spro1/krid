package krid_test

import (
	"strings"
	"testing"
	"unicode"

	"github.com/spro1/krid"
)

func FuzzParse(f *testing.F) {
	for _, s := range []string{"", "120-81-47521", "900101-3234563", "+82 10-2345-6789", "８２", "135-080", "\xff", "+"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		krid.BRN.Parse(s)
		krid.CRN.Parse(s)
		krid.Zip.Parse(s)
		krid.RRN.Strict().Parse(s)
		krid.FRN.Strict().Parse(s)
		if p, err := krid.Phone.AllowLegacy().Parse(s); err == nil {
			p.Format()
			p.E164()
			// A parsed number re-parses to itself.
			if q, err := krid.Phone.AllowLegacy().Parse(p.String()); err != nil || q != p {
				t.Errorf("reparse %q: %v", p.String(), err)
			}
		}
	})
}

// countDigits counts what maskDigits treats as a digit: any Unicode number.
func countDigits(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsNumber(r) {
			n++
		}
	}
	return n
}

func FuzzMask(f *testing.F) {
	for _, s := range []string{"", "900101-1234567", "010-2345-6789", "1588-1234", "abc", "１２３４５６７８９", "٩٠٠١٠١-١٢٣٤٥٦٧", "\xff12", "900101-1²³⁴⁵⁶⁷", "010-②③④⑤-6789"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if strings.ContainsRune(s, '*') {
			return
		}
		for _, c := range []struct {
			name string
			mask func(string) string
			keep int
		}{
			{"RRN", krid.RRN.Mask, 7}, {"FRN", krid.FRN.Mask, 7}, {"BRN", krid.BRN.Mask, 5}, {"CRN", krid.CRN.Mask, 6},
		} {
			if n := countDigits(c.mask(s)); n > c.keep {
				t.Errorf("%s.Mask(%q) kept %d digits, want <= %d", c.name, s, n, c.keep)
			}
		}
		// Phone: unparsable input and representative numbers keep at most the last 4
		// digits; other parsed input keeps at most its country code, prefix and last 4.
		for _, rule := range []krid.PhoneRule{krid.Phone, krid.Mobile, krid.Phone.AllowLegacy()} {
			m := rule.Mask(s)
			keep := 4
			if p, err := rule.Parse(s); err == nil && p.Kind() != krid.PhoneRepresentative {
				prefix := len(strings.SplitN(p.Format(), "-", 2)[0])
				keep = countDigits(s) - len(p.String()) + prefix + 4
			}
			if n := countDigits(m); n > keep {
				t.Errorf("Mask(%q) = %q kept %d digits, want <= %d", s, m, n, keep)
			}
		}
	})
}
