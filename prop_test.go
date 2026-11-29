package krid_test

import (
	"math/rand/v2"
	"testing"

	"github.com/spro1/krid"
	"github.com/spro1/krid/kridtest"
)

func TestGenerated(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	checks := []struct {
		name  string
		gen   func(*rand.Rand) string
		valid func(string) bool
		sum   bool // changing one digit by anything but ±5 must fail
	}{
		{"BRN", kridtest.BRN, krid.BRN.Valid, true},
		{"CRN", kridtest.CRN, krid.CRN.Valid, true},
		// RRN/FRN fold mod 11 into one digit (sum%11 of 0 and 10 both give 1),
		// so some single-digit errors pass by design of the algorithm.
		{"RRN", kridtest.RRN, krid.RRN.Strict().Valid, false},
		{"FRN", kridtest.FRN, krid.FRN.Strict().Valid, false},
		{"Mobile", kridtest.Mobile, krid.Mobile.Valid, false},
	}
	for _, c := range checks {
		for range 2000 {
			s := c.gen(r)
			if !c.valid(s) {
				t.Fatalf("%s: generated %q is invalid", c.name, s)
			}
			if !c.sum {
				continue
			}
			b := []byte(s)
			i := r.IntN(len(b))
			// CRN weights alternate 1 2, so ±5 on a weight-2 digit is invisible.
			delta := byte([]int{1, 2, 3, 4, 6, 7, 8, 9}[r.IntN(8)])
			b[i] = '0' + (b[i]-'0'+delta)%10
			if c.valid(string(b)) {
				t.Fatalf("%s: %q with digit %d changed (%q) still valid", c.name, s, i, b)
			}
		}
	}
}

func TestValidAllocs(t *testing.T) {
	cases := map[string]func(){
		"BRN":    func() { krid.BRN.Valid("120-81-47521") },
		"CRN":    func() { krid.CRN.Valid("130111-0006246") },
		"RRN":    func() { krid.RRN.Strict().Valid("900101-3234563") },
		"FRN":    func() { krid.FRN.Valid("900101-7234566") },
		"Phone":  func() { krid.Phone.Valid("+82 10-2345-6789") },
		"Mobile": func() { krid.Mobile.Valid("010-2345-6789") },
		"Zip":    func() { krid.Zip.Valid("06236") },
	}
	for name, f := range cases {
		if a := testing.AllocsPerRun(100, f); a != 0 {
			t.Errorf("%s.Valid allocs = %v, want 0", name, a)
		}
	}
}

func BenchmarkValid(b *testing.B) {
	cases := []struct {
		name  string
		valid func(string) bool
		in    string
	}{
		{"BRN", krid.BRN.Valid, "120-81-47521"},
		{"CRN", krid.CRN.Valid, "130111-0006246"},
		{"RRN", krid.RRN.Valid, "900101-1234567"},
		{"RRN.Strict", krid.RRN.Strict().Valid, "900101-3234563"},
		{"Phone", krid.Phone.Valid, "+82 10-2345-6789"},
		{"Zip", krid.Zip.Valid, "06236"},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				c.valid(c.in)
			}
		})
	}
}

func BenchmarkMask(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		krid.RRN.Mask("900101-1234567")
	}
}
