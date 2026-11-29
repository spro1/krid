// Package kridtest generates fake numbers for test fixtures. They pass krid
// validation (including Strict). Resident and foreigner numbers are dated in the
// future (born 2090–2099) so they cannot belong to a real person. Business and
// corporate numbers are random and may coincide with real registrations, which
// are public. Do not use real numbers in tests.
package kridtest

import (
	"fmt"
	"math/rand/v2"

	"github.com/spro1/krid/internal/checksum"
)

func fill(r *rand.Rand, b []byte) {
	for i := range b {
		b[i] = byte('0' + r.IntN(10))
	}
}

// BRN returns a 10-digit 사업자등록번호 with a valid checksum and in-range
// components (tax office 101–999, type 01–99, serial 0001–9999).
func BRN(r *rand.Rand) string {
	var b [10]byte
	copy(b[:9], fmt.Sprintf("%03d%02d%04d", 101+r.IntN(899), 1+r.IntN(99), 1+r.IntN(9999)))
	b[9] = checksum.BRN(b[:9])
	return string(b[:])
}

// CRN returns a 13-digit 법인등록번호 with a valid checksum.
func CRN(r *rand.Rand) string {
	var b [13]byte
	fill(r, b[:12])
	b[0] = byte('1' + r.IntN(9))
	b[12] = checksum.CRN(b[:12])
	return string(b[:])
}

// id builds a number born 2090–2099; codes holds the two 2000s 7th-digit values.
func id(r *rand.Rand, codes string, sum func([]byte) byte) string {
	var b [13]byte
	copy(b[:6], fmt.Sprintf("9%d%02d%02d", r.IntN(10), 1+r.IntN(12), 1+r.IntN(28)))
	b[6] = codes[r.IntN(2)]
	fill(r, b[7:12])
	b[12] = sum(b[:12])
	return string(b[:])
}

// RRN returns a 13-digit 주민등록번호 born 2090–2099 that passes RRN.Strict().
func RRN(r *rand.Rand) string { return id(r, "34", checksum.RRN) }

// FRN returns a 13-digit 외국인등록번호 born 2090–2099 that passes FRN.Strict().
func FRN(r *rand.Rand) string { return id(r, "78", checksum.FRN) }

// Mobile returns an 11-digit 010-ABYY-YYYY number with A in 2–9.
func Mobile(r *rand.Rand) string {
	var b [11]byte
	copy(b[:], "010")
	fill(r, b[3:])
	b[3] = byte('2' + r.IntN(8))
	return string(b[:])
}
