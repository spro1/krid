<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
  <img src="docs/assets/logo-light.svg" alt="krid" width="360">
</picture>

**Validate, normalize and mask Korean ID numbers and contact formats in Go.**

Business · Corporate · Resident · Foreigner registration numbers · Phone numbers · Postal codes

[![Go Reference](https://pkg.go.dev/badge/github.com/spro1/krid.svg)](https://pkg.go.dev/github.com/spro1/krid)
[![test](https://github.com/spro1/krid/actions/workflows/test.yml/badge.svg)](https://github.com/spro1/krid/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/spro1/krid)](https://goreportcard.com/report/github.com/spro1/krid)
[![Version](https://img.shields.io/github/v/tag/spro1/krid?sort=semver&filter=v*&label=version)](https://github.com/spro1/krid/tags)
[![Go version](https://img.shields.io/github/go-mod/go-version/spro1/krid)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[**Intro page & live checker**](https://spro1.github.io/krid/) · [Documentation](https://pkg.go.dev/github.com/spro1/krid) · [Architecture](docs/architecture.md) · [한국어](README.ko.md)

</div>

---

```go
krid.BRN.Valid("120-81-47521")          // true
krid.Mobile.Parse("+82 10 2345 6789")   // 010-2345-6789, +821023456789
krid.RRN.Mask("900101-1234567")         // "900101-1******"
```

## Contents

- [Why krid](#why-krid)
- [Features](#features)
- [Install](#install)
- [Quick start](#quick-start)
- [Supported numbers](#supported-numbers)
- [Errors](#errors)
- [Masking and privacy](#masking-and-privacy)
- [validator tags](#validator-tags)
- [Test fixtures](#test-fixtures)
- [Performance](#performance)
- [Sources and limits](#sources-and-limits)
- [Contributing](#contributing)
- [License](#license)

## Why krid

Every Korean Go backend ends up copying the same checksum snippet from a blog into a `util` package. Those snippets tend to share the same bugs:

- **They reject real people.** Resident registration numbers issued since October 2020 have random trailing digits and can fail the old checksum. Most snippets enforce it anyway.
- **They accept placeholders.** `000-00-00000` passes the business and corporate checksums.
- **They miss a step.** Many business-number snippets forget to add the tens digit of (9th digit × 5).
- **They leak.** The number ends up in logs in full, because nothing masks it.

krid puts all of it in one dependency-free package, with a source and test vectors for every rule.

## Features

- **One API shape for every number:** `Valid`, `Parse` and `Mask` on a rule value; `String`, `Format` and JSON on the parsed value.
- **Normalization:** hyphens, spaces, dots, full-width digits (`１２０`) and `+82` country codes are accepted.
- **Errors you can act on:** six sentinel errors with a fixed precedence, so a form can say "wrong number of digits" apart from "check the number".
- **Masked by default in logs:** resident and foreigner numbers print masked through `String`, `fmt` and `slog`.
- **Zero dependencies, zero allocations:** the core imports only the standard library, and `Valid` never allocates.
- **Cross-checked:** checksums match eGovFrame on 100,000 random inputs per kind; the phone band table is checked against the official numbering rules.
- **validator integration:** nine tags for [go-playground/validator](https://github.com/go-playground/validator), with Korean messages.

## Install

```sh
go get github.com/spro1/krid@latest
go get github.com/spro1/krid/kridpg@latest  # optional: validator tags
```

The core needs Go 1.22+. `kridpg` needs Go 1.26+ because validator v10.30.6 does.

## Quick start

```go
package main

import (
	"errors"
	"fmt"

	"github.com/spro1/krid"
)

func main() {
	n, err := krid.BRN.Parse(" 120 81 47521 ")
	if err != nil {
		panic(err)
	}
	fmt.Println(n)          // 1208147521
	fmt.Println(n.Format()) // 120-81-47521
	fmt.Println(n.Kind())   // 영리법인 본점 (for-profit corporation, head office)

	p, _ := krid.Mobile.Parse("+82 10 2345 6789")
	fmt.Println(p.Format()) // 010-2345-6789
	e164, _ := p.E164()
	fmt.Println(e164)       // +821023456789

	r, _ := krid.RRN.Parse("900101-1234567")
	fmt.Println(r)                            // 9001011****** (masked)
	fmt.Println(r.Birth().Year(), r.Female()) // 1990 false
	_ = r.Reveal()                            // the original, only when you ask for it

	_, err = krid.Zip.Parse("135-080")
	fmt.Println(errors.Is(err, krid.ErrLegacyZip)) // true: the old 6-digit format
}
```

## Supported numbers

| Number | Rule | Tag | Checks |
|---|---|---|---|
| Business registration number (사업자등록번호) | `BRN` | `kr_brn` | 10 digits, component ranges, checksum |
| Corporate registration number (법인등록번호) | `CRN` | `kr_crn` | 13 digits, checksum |
| Resident registration number (주민등록번호) | `RRN`, `RRN.Strict()` | `kr_rrn`, `kr_rrn_strict` | 13 digits, birth date, 7th digit. Strict adds the checksum |
| Foreigner registration number (외국인등록번호) | `FRN`, `FRN.Strict()` | `kr_frn`, `kr_frn_strict` | Same as above |
| Mobile phone | `Mobile` | `kr_mobile` | 010-ABYY-YYYY (A = 2–9). Old 01X prefixes with `AllowLegacy()` |
| Phone | `Phone` | `kr_phone` | Mobile, 17 area codes, 070, 050x, 080, 15xx/16xx/18xx |
| Postal code (우편번호) | `Zip` | `kr_zip` | 5 digits. The old 6-digit form is `ErrLegacyZip` |

A correct format does not mean the number was ever issued. krid never checks existence and never touches the network.

## Errors

`Parse` returns one of six unwrapped sentinel errors. When an input breaks several rules, the first in this order wins:

| Error | Meaning |
|---|---|
| `ErrChars` | A character other than digits, hyphens, spaces or dots |
| `ErrLength` | Wrong number of digits |
| `ErrLegacyZip` | The old 6-digit postal code |
| `ErrPrefix` | Unknown prefix, type digit or component range |
| `ErrDate` | The birth date is not a real date |
| `ErrChecksum` | The check digit does not match |

```go
switch _, err := krid.BRN.Parse(input); {
case errors.Is(err, krid.ErrLength):
	return "사업자등록번호는 10자리입니다"
case err != nil:
	return "사업자등록번호를 다시 확인해 주세요"
}
```

## Masking and privacy

Every rule has a `Mask` that never panics and never validates. It keeps a fixed number of leading digits, so extra digits are hidden rather than shifted into view, and it masks any Unicode number character.

| Rule | Example |
|---|---|
| `RRN.Mask`, `FRN.Mask` | `900101-1******` |
| `BRN.Mask` | `120-81-*****` |
| `CRN.Mask` | `110111-*******` |
| `Phone.Mask` | `010-****-6789`, and `****-1234` for representative numbers |

`ResidentNo` and `ForeignNo` print masked through `String()`, `%v`, `%s`, `%q`, `%#v`, `%x` and `slog` attributes. The digits are stored XOR-scrambled, so even a reflective dump of an unexported field shows no digits. Call `Reveal()` or `Format()` when you need the original.

What masking does **not** cover:

- `MarshalText` returns the original so JSON round-trips. Anything that encodes through it prints the original: `json.Marshal` or `xml.Marshal` of a containing struct, slog's JSON handler given such a struct, and third-party JSON loggers.
- The scrambling guards against accidental logging. It is not encryption.

> [!IMPORTANT]
> Under Korea's Personal Information Protection Act, resident registration numbers may only be processed where a law allows it. Having a validator does not make collecting them lawful. krid never stores or transmits values.

## validator tags

```go
import (
	"github.com/go-playground/validator/v10"
	"github.com/spro1/krid/kridpg"
)

v := validator.New()
kridpg.Register(v)
kridpg.RegisterTranslations(v, koTranslator) // optional Korean messages

type Merchant struct {
	BizNo string `validate:"required,kr_brn"`
	Phone string `validate:"omitempty,kr_phone"`
	Zip   string `validate:"kr_zip"`
}
// BizNo은(는) 올바른 사업자등록번호가 아닙니다
```

Tags: `kr_brn`, `kr_crn`, `kr_rrn`, `kr_rrn_strict`, `kr_frn`, `kr_frn_strict`, `kr_mobile`, `kr_phone`, `kr_zip`. Empty strings fail; use `omitempty` for optional fields.

## Test fixtures

Never put real numbers in tests. `kridtest` generates numbers with valid checksums:

```go
r := rand.New(rand.NewPCG(1, 2))
kridtest.BRN(r)    // a valid business registration number
kridtest.RRN(r)    // passes RRN.Strict(); born 2090–2099, so it cannot be real
kridtest.Mobile(r) // an 010 number such as "01023456789"
```

## Performance

```
goos: darwin, goarch: arm64, cpu: Apple M5 Pro
BenchmarkValid/BRN          23.6 ns/op    0 B/op   0 allocs/op
BenchmarkValid/CRN          26.0 ns/op    0 B/op   0 allocs/op
BenchmarkValid/RRN          30.1 ns/op    0 B/op   0 allocs/op
BenchmarkValid/RRN.Strict   33.6 ns/op    0 B/op   0 allocs/op
BenchmarkValid/Phone        30.5 ns/op    0 B/op   0 allocs/op
BenchmarkValid/Zip           9.5 ns/op    0 B/op   0 allocs/op
BenchmarkMask               48.4 ns/op   16 B/op   1 allocs/op
```

Run them with `go test -bench=. -benchmem`.

## Sources and limits

| Rule | Source | Status |
|---|---|---|
| Business, corporate, resident and foreigner checksums | eGovFrame `EgovNumberCheckUtil` | Verified. Ported in `internal/checksum/egov_test.go` and compared on 100,000 random inputs per kind |
| Business number component ranges (tax office ≥ 101, type ≠ 00, serial ≠ 0000) | python-stdnum `stdnum/kr/brn.py` | Verified |
| October 2020 resident number reform | Ministry of the Interior and Safety announcement (2019-12-17) | Verified. Whether it also applies to foreigner numbers is not confirmed |
| 01X mobile prefixes | 2G shutdown (fully ended in 2021) | Verified. Rejected by default, `AllowLegacy()` for stored data |
| Phone band table (`phone_table.go`) | MSIT 「전기통신번호관리세칙」 (Notice 2021-93), Articles 7, 11, 20 | Verified, except the total lengths of 050 and 080, which follow common usage |
| Business type codes (`BizNo.Kind()`) | Widely published table | **Not verified** against an official source. Does not affect validation |

krid picks a foreigner number's century from the 7th digit (5/6 → 1900s, 7/8 → 2000s), the same rule as resident numbers. eGovFrame uses the first year digit instead.

## Contributing

Issues and pull requests are welcome, especially:

- a corrected rule, with a link to the official source;
- a number that krid rejects but should accept (please make up a number with the same shape; never post a real one).

Before sending a change, run:

```sh
go vet ./... && go test -race ./...
cd kridpg && go test ./...
```

[docs/architecture.md](docs/architecture.md) explains the layout and has a checklist for adding a new kind of number. Record rule changes in [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE)
