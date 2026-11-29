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

// countDigits counts what maskDigits treats as a digit: any Unicode digit.
func countDigits(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

func FuzzMask(f *testing.F) {
	for _, s := range []string{"", "900101-1234567", "010-2345-6789", "1588-1234", "abc", "１２３４５６７８９", "٩٠٠١٠١-١٢٣٤٥٦٧", "\xff12"} {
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
		// Phone: unparsable input keeps at most the last 4 digits; parsed input hides at least 3.
		for _, rule := range []krid.PhoneRule{krid.Phone, krid.Mobile, krid.Phone.AllowLegacy()} {
			m := rule.Mask(s)
			if _, err := rule.Parse(s); err != nil {
				if countDigits(m) > 4 {
					t.Errorf("Mask(%q) = %q kept more than 4 digits", s, m)
				}
			} else if strings.Count(m, "*") < 3 {
				t.Errorf("Mask(%q) = %q hid fewer than 3 digits", s, m)
			}
		}
	})
}
