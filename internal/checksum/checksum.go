// Package checksum computes expected check digits. Inputs are ASCII digits;
// outputs are the expected ASCII check digit.
package checksum

// All four functions match eGovFrame EgovNumberCheckUtil; see egov_test.go.

// BRN takes the first 9 digits of a business registration number.
func BRN(d []byte) byte {
	w := [9]int{1, 3, 7, 1, 3, 7, 1, 3, 5}
	sum := 0
	for i, c := range d[:9] {
		sum += int(c-'0') * w[i]
	}
	sum += int(d[8]-'0') * 5 / 10
	return byte((10-sum%10)%10) + '0'
}

// CRN takes the first 12 digits of a corporate registration number.
func CRN(d []byte) byte {
	sum := 0
	for i, c := range d[:12] {
		sum += int(c-'0') * (1 + i%2)
	}
	return byte((10-sum%10)%10) + '0'
}

func idSum(d []byte) int {
	w := [12]int{2, 3, 4, 5, 6, 7, 8, 9, 2, 3, 4, 5}
	sum := 0
	for i, c := range d[:12] {
		sum += int(c-'0') * w[i]
	}
	return sum
}

// RRN takes the first 12 digits of a resident registration number.
func RRN(d []byte) byte { return byte((11-idSum(d)%11)%10) + '0' }

// FRN takes the first 12 digits of a foreigner registration number.
func FRN(d []byte) byte { return byte(((11-idSum(d)%11)%10+2)%10) + '0' }
