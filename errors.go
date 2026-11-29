// Package krid validates, normalizes and masks Korean identification numbers
// and contact formats. It uses only the standard library and never touches the network.
//
// Passing validation means the format is correct, not that the number was ever issued.
package krid

import "errors"

// Errors are returned as-is (never wrapped) so errors.Is and == both work.
// When an input breaks several rules, the first in this order wins:
// ErrChars, ErrLength/ErrLegacyZip, ErrPrefix, ErrDate, ErrChecksum.
var (
	ErrLength    = errors.New("krid: wrong length")
	ErrChars     = errors.New("krid: unexpected characters")
	ErrChecksum  = errors.New("krid: checksum mismatch")
	ErrDate      = errors.New("krid: invalid date")
	ErrPrefix    = errors.New("krid: unknown prefix")
	ErrLegacyZip = errors.New("krid: legacy 6-digit postal code")
)
