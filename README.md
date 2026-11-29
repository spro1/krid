# krid

**English** | [한국어](README.ko.md)

[![test](https://github.com/spro1/krid/actions/workflows/test.yml/badge.svg)](https://github.com/spro1/krid/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spro1/krid.svg)](https://pkg.go.dev/github.com/spro1/krid)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go package that validates, normalizes and masks Korean identification numbers and contact formats. The core uses only the standard library and never touches the network. Tags for go-playground/validator are in the submodule `krid/kridpg`.

```go
import "github.com/spro1/krid"

krid.BRN.Valid("120-81-47521")          // true
n, err := krid.BRN.Parse(" 1208147521") // tell causes apart with errors.Is(err, krid.ErrChecksum) etc.
n.Format()                              // "120-81-47521"

p, _ := krid.Mobile.Parse("+82 10 2345 6789")
p.Format()                              // "010-2345-6789"
p.E164()                                // "+821023456789", nil

krid.RRN.Mask("900101-1234567")         // "900101-1******"
r, _ := krid.RRN.Parse("900101-1234567")
fmt.Println(r)                          // "9001011******" — the original is r.Reveal()
```

```go
v := validator.New()
kridpg.Register(v)
kridpg.RegisterTranslations(v, koTranslator) // Korean error messages (optional)

type Merchant struct {
    BizNo string `validate:"required,kr_brn"`
    Phone string `validate:"omitempty,kr_phone"`
}
```

## Supported numbers

| Number | Rule | Tag | Checks |
|---|---|---|---|
| Business registration number (사업자등록번호) | `BRN` | `kr_brn` | 10 digits, component ranges, checksum |
| Corporate registration number (법인등록번호) | `CRN` | `kr_crn` | 13 digits, checksum |
| Resident registration number (주민등록번호) | `RRN`, `RRN.Strict()` | `kr_rrn`, `kr_rrn_strict` | 13 digits, birth date, 7th digit. Strict adds the checksum |
| Foreigner registration number (외국인등록번호) | `FRN`, `FRN.Strict()` | `kr_frn`, `kr_frn_strict` | Same as above |
| Mobile phone | `Mobile` | `kr_mobile` | 010. Old 01X prefixes with `AllowLegacy()` |
| Phone | `Phone` | `kr_phone` | Mobile, area codes, 070, 050x, 080, 15xx/16xx/18xx |
| Postal code (우편번호) | `Zip` | `kr_zip` | 5 digits. The old 6-digit form is `ErrLegacyZip` |

A correct format does not mean the number was ever issued.

## Install

```sh
go get github.com/spro1/krid             # core: standard library only
go get github.com/spro1/krid/kridpg  # validator tags (optional)
```

Requires Go 1.22 or later. `kridpg` needs Go 1.26 or later because of validator v10.30.6.

## How it differs from common snippets

- **Resident numbers issued from October 2020**: the trailing digits are random, so they may fail the old checksum. Most code found online enforces the checksum and rejects real users. `RRN` skips the checksum by default; use `RRN.Strict()` only to clean up legacy data.
- **`000-00-00000`**: passes the business and corporate checksums. It is a common form placeholder, so it is rejected.
- **The last business-number weight**: many implementations forget to add the tens digit of (9th digit × 5) once more.
- **Normalization**: hyphens, spaces, dots and full-width digits are accepted. Anything else is `ErrChars`.
- **Masking in logs**: resident and foreigner number types print masked through `String()`, `%v`, `%s`, `%q`, `%#v` and `slog`.

## What masking does not cover

- `json.Marshal` of a struct holding a number type prints the original, because `MarshalText` must return it for JSON to round-trip. Passing such a struct whole to slog's JSON handler does the same.
- Printing a number held in an unexported field with `%v`, or using a non-string verb such as `%d`, makes `fmt` dump the internal bytes without calling `String()`. Resident and foreigner numbers are stored XOR-scrambled, so neither the digits nor their ASCII codes appear. This guards against accidental logging only; it is not encryption.

## Privacy

Under Korea's Personal Information Protection Act, resident registration numbers may only be processed where a law allows it. Having a validator does not make collecting them lawful. This package never stores or transmits values.

In tests, generate numbers with valid checksums using `krid/kridtest`. Its resident and foreigner numbers are born 2090–2099, so they cannot belong to a real person. Do not put real numbers in test code.

## Sources and limits

| Rule | Source | Status |
|---|---|---|
| Business, corporate, resident and foreigner checksums | eGovFrame `EgovNumberCheckUtil` | Verified. The original logic is ported in `internal/checksum/egov_test.go` and compared on 100,000 random inputs per kind |
| Business number component ranges (tax office ≥ 101, type ≠ 00, serial ≠ 0000) | python-stdnum `stdnum/kr/brn.py` | Verified |
| October 2020 resident number reform | Ministry of the Interior and Safety announcement (2019-12-17): the 6 digits after the sex digit are random for newly issued or changed numbers | Verified. Whether it also applies to foreigner numbers is not confirmed |
| 01X mobile prefixes | 2G shutdown coverage (fully ended with LG U+ 019 in 2021) | Verified. Hence rejected by default, with `AllowLegacy()` for stored data |
| Phone band table (`phone_table.go`) | MSIT "전기통신번호관리세칙" (Notice 2021-93), Articles 7, 11, 20 | Verified: area codes, exchange digit 2–9 after 010/070/area codes, 15YY/16YY/18YY. **Not verified**: total lengths of 050 and 080 (not in the rule; follows common usage) |
| Business type codes (`BizNo.Kind()`) | Widely published table. No official NTS table found; the meaning of 80 differs between sources | **Not verified**. Does not affect validation |

Difference from eGovFrame: eGovFrame picks a foreigner number's century from the first year digit (0–2 means 2000s); krid uses the 7th digit (5/6 for 1900s, 7/8 for 2000s), the same rule as resident numbers.

## Documents

- [Architecture](docs/architecture.md): package layout, processing flow, masking and privacy design, test strategy
- [Design](docs/krid-design.md) and [implementation design](docs/krid-impl.md): background of decisions and what changed during implementation
- [CHANGELOG](CHANGELOG.md)

## License

MIT. See [LICENSE](LICENSE).
