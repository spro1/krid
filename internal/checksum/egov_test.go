package checksum

import (
	"math/rand/v2"
	"testing"
)

// Literal ports of the check-digit parts of eGovFrame EgovNumberCheckUtil
// (github.com/eGovFramework/egovframe-common-components,
// src/main/java/egovframework/com/utl/fcc/service/EgovNumberCheckUtil.java),
// kept close to the Java so they can be compared by eye.

func egovComp(n []byte) byte { // checkCompNumber
	check := []int{1, 3, 7, 1, 3, 7, 1, 3, 5}
	hap := 0
	for i := 0; i < 9; i++ {
		hap = hap + int(n[i]-'0')*check[i]
	}
	hap += int(n[8]-'0') * 5 / 10
	return byte((10-(hap%10))%10) + '0'
}

func egovBubin(n []byte) byte { // checkBubinNumber
	hap, temp := 0, 1
	for i := 0; i < 12; i++ {
		if temp == 3 {
			temp = 1
		}
		hap = hap + int(n[i]-'0')*temp
		temp++
	}
	return byte((10-(hap%10))%10) + '0'
}

func egovJumin(n []byte) byte { // checkJuminNumber
	iDAdd := "234567892345"
	total := 0
	for i := 0; i < 12; i++ {
		total += int(n[i]-'0') * int(iDAdd[i]-'0')
	}
	return byte((11-(total%11))%10) + '0'
}

func egovForeign(n []byte) byte { // checkForeignNumber
	check := 0
	for i := 0; i < 12; i++ {
		check += (9 - i%8) * int(n[i]-'0')
	}
	switch check % 11 {
	case 0:
		check = 1
	case 10:
		check = 0
	default:
		check = check % 11
	}
	if check+2 > 9 {
		check = check + 2 - 10
	} else {
		check = check + 2
	}
	return byte(check) + '0'
}

func TestMatchesEgov(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7))
	cases := []struct {
		name      string
		n         int
		got, want func([]byte) byte
	}{
		{"BRN", 9, BRN, egovComp},
		{"CRN", 12, CRN, egovBubin},
		{"RRN", 12, RRN, egovJumin},
		{"FRN", 12, FRN, egovForeign},
	}
	for _, c := range cases {
		b := make([]byte, c.n)
		for range 100_000 {
			for i := range b {
				b[i] = byte('0' + r.IntN(10))
			}
			if g, w := c.got(b), c.want(b); g != w {
				t.Fatalf("%s(%s) = %c, eGovFrame %c", c.name, b, g, w)
			}
		}
	}
}
