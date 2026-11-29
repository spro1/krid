# krid Design Document (working title)

**English** | [한국어](krid-design.ko.md)

- Date: 2026-11-29
- Status: Draft (before writing code)
- Goal: A dependency-free Go package that validates, normalizes and masks Korean identification numbers and contact formats. Includes go-playground/validator tag integration
- A new repository, independent of the projects in progress

## 0. Competitive check results (as of 2026-11-29)

The first check said "no Korea-specific package is visible", but a further search found some in pieces.

| Target | What it does | Overlap |
|---|---|---|
| `YooGenie/validate-registration-number` | Go. Validates resident registration numbers (주민등록번호) and foreigner registration numbers (외국인등록번호) | Partial |
| YooGenie's business number package | Go. Validates business registration numbers (사업자등록번호). A separate repository from the above | Partial |
| `arkd0ng/go-utils/validation` | Go. Among about 100 general-purpose validations, includes resident number validation for some countries | Low |
| `go-playground/validator` | The de facto standard struct validator for Go. Appears to have no Korean number tags (did not check against the full tag list) | Integration target |
| `django-korean-fields` | Python/Django. Resident, business, corporate (법인) and mobile phone fields | Different language. Reference for scope |
| eGovFrame (전자정부 표준프레임워크) `EgovNumberCheckUtil` | Java. Validates resident, corporate, business and foreigner registration numbers | Different language. Reference for scope |

In short, Go has small packages scattered around that each handle one or two kinds of number, and I did not find **one that gathers them in one place and adds validator tags**.

Not checked: these are the results of two searches. Before implementation, search pkg.go.dev once more for `korea`, `korean`, `kr`, `brn`, `rrn`.

Honest assessment: of the three projects, this is the smallest and the fastest to finish, but since it organizes scattered things rather than creating something new, its impact is also the smallest.

## 1. Background and problem

Go backends for Korean services rewrite the same validation code every time they build sign-up, settlement or tax invoice (세금계산서) features.

- Checksum code is copied from blogs and put into a `util` package in each project. There are no test vectors, and wrong implementations circulate.
- The code that normalizes input mixed with hyphens and spaces lives separately from validation.
- Resident registration numbers issued after October 2020 have random digits in the back part, so they may fail the old checksum validation, but most copied code does not account for this.
- Numbers are printed to logs as-is, because there is no masking function.

## 2. Goals and non-goals

### Goals

1. For each kind of number, provide validation, normalization, display formatting and masking through APIs of the same shape.
2. The core uses only the standard library.
3. Provide go-playground/validator tags as a separate submodule.
4. Every rule has a source and test vectors.
5. No network use.

### Non-goals

- Existence checks. Being correctly formatted is different from being an actually issued number. Business status lookup is the domain of the National Tax Service (국세청) API, and this package does not call it.
- Bank account number validation. Formats differ by bank and there are no public check rules, so it would inevitably produce wrong verdicts.
- General-purpose validation such as credit cards (Luhn) and email. These already exist in validator.
- Hangul processing (particles, initial consonants). gohangul and others exist.
- Public holidays and business days. A separate problem.

## 3. Usage

```go
import "github.com/spro1/krid"

krid.BRN.Valid("120-81-47521")          // business registration number → bool
n, err := krid.BRN.Parse(" 1208147521") // normalized value and specific error
n.String()                              // "1208147521"
n.Format()                              // "120-81-47521"

krid.Mobile.Parse("010 1234 5678")      // Format() → "010-1234-5678", E164() → "+821012345678"
krid.RRN.Mask("900101-1234567")         // "900101-1******"
```

validator integration (submodule `krid/playground`):

```go
v := validator.New()
kridpg.Register(v)

type Merchant struct {
    BizNo string `validate:"required,kr_brn"`
    Phone string `validate:"kr_phone"`
    Zip   string `validate:"kr_zip"`
}
```

## 4. Scope

| Kind | Identifier | Validation level | Phase |
|---|---|---|---|
| Business registration number | `BRN`, `kr_brn` | 10 digits + checksum | v0.1 |
| Corporate registration number (법인등록번호) | `CRN`, `kr_crn` | 13 digits + checksum | v0.1 |
| Resident registration number | `RRN`, `kr_rrn` | 13 digits + date of birth + gender/century digit. Checksum optional (5.3) | v0.1 |
| Foreigner registration number | `FRN`, `kr_frn` | 13 digits + date of birth + classification digit. Checksum optional | v0.1 |
| Mobile phone | `Mobile`, `kr_mobile` | Prefix and number of digits | v0.1 |
| All phone numbers | `Phone`, `kr_phone` | Includes area codes, internet phone, representative numbers (대표번호) and toll-free | v0.1 |
| Postal code | `Zip`, `kr_zip` | 5 digits. Old 6-digit codes distinguished with a separate error | v0.1 |
| Driver's license number | `DriverLicense`, `kr_dl` | Format only | v0.2 |
| Passport number | `Passport`, `kr_passport` | Format only (old and next-generation passports) | v0.2 |
| Vehicle registration number | `Plate`, `kr_plate` | Format and usage symbol | v0.2 |

## 5. Validation rules

The rules below summarize widely known information. During implementation, each item will be checked against an official source or the eGovFrame implementation to build test vectors.

### 5.1 Business registration number (10 digits)

- Multiply the first 9 digits by the weights `1 3 7 1 3 7 1 3 5` and sum.
- For the product of the 9th digit and 5, add the quotient of division by 10 once more.
- `(10 - sum mod 10) mod 10` must equal the last digit.
- Provide `Kind()` based on the middle two digits (individual/corporate classification code): individual taxable, individual tax-exempt, corporation, etc. The classification code table will be added after its source is confirmed.

### 5.2 Corporate registration number (13 digits)

- Multiply the first 12 digits alternately by the weights `1 2` and sum.
- `(10 - sum mod 10) mod 10` must equal the last digit.

### 5.3 Resident registration number (13 digits)

- The first 6 digits must be a real date. The century is determined by the 7th digit.
- Keep a table of the allowed values of the 7th digit and their meaning (Korean national/foreigner, gender, century).
- Checksum: weights `2 3 4 5 6 7 8 9 2 3 4 5`, `(11 - sum mod 11) mod 10`.

**The checksum is not enforced by default.** For numbers newly issued since October 2020, the back digits (except the gender digit) were changed to random numbers, so there may be valid numbers that fail the existing checksum. So there are two modes.

| Mode | Behavior | Use |
|---|---|---|
| `RRN` (default) | Checks only number of digits, date and 7th digit | General use such as new sign-ups |
| `RRN.Strict()` | Also checks the checksum | Cleaning legacy data that only contains numbers issued before 2020-10 |

The validator tags are also split into `kr_rrn` and `kr_rrn_strict`. This distinction is the most substantive difference from the scattered existing packages. The exact effective date and scope of the system change will be confirmed with Ministry of the Interior and Safety (행정안전부) materials before implementation.

### 5.4 Foreigner registration number

- The structure is the same as the resident registration number, and the 7th digit holds a value for foreigners.
- The checksum formula differs from the resident registration number. The formula will be added after its source is confirmed, and likewise the default check is without the checksum.

### 5.5 Phone numbers

Keep only the digits of the input, replace a `+82` or `82` prefix with `0`, then classify.

| Kind | Prefix | Total digits |
|---|---|---|
| Mobile phone | 010 | 11 |
| Mobile phone (old prefixes) | 011, 016, 017, 018, 019 | 10~11. Rejected by `Mobile` by default, allowed via an option |
| Seoul | 02 | 9~10 |
| Regional | 031~033, 041~044, 051~055, 061~064 | 10~11 |
| Internet phone | 070 | 11 |
| Safe numbers (안심번호), etc. | 050x | 11~12 |
| Toll-free | 080 | 10~11 |
| Representative number | 15xx, 16xx, 18xx | 8 |

The `Parse` result provides `Kind()`, `Format()` (hyphenated) and `E164()`. Representative numbers have no E.164 representation, so `E164()` returns an error. The number range table will be checked against the Ministry of Science and ICT (과기정통부) numbering plan materials before implementation.

### 5.6 Postal codes

- 5 digits (the national basic zone number (국가기초구역번호) introduced in August 2015).
- Old 6-digit postal codes are distinguished with `ErrLegacyZip`, so that "format error" and "old number" can be reported separately.
- Whether a code is actually assigned is not checked.

### 5.7 v0.2 items

- Driver's license number: 12 digits `region(2)-year(2)-serial(6)-check(2)`. Also accepts the old notation where the region is written in Hangul and normalizes it to digits. Format only.
- Passport number: old type (1 letter + 8 digits) and next-generation passport (1 letter + 3 digits + 1 letter + 4 digits). Format only.
- Vehicle registration number: `12가 3456`, `123가 4567`, and the old format with a region name attached. Provide `Usage()` based on the usage symbol (private, commercial, rental car, etc.).

## 6. API design

Each kind is exposed as a value with the same set of methods.

```go
type Kind[T Number] interface {
    Valid(s string) bool
    Parse(s string) (T, error)
    Mask(s string) string   // does not panic even if the format is wrong; masks as much as possible
}

type Number interface {
    String() string  // canonical form without separators
    Format() string  // human-readable format
}
```

Errors make the cause distinguishable.

```go
var (
    ErrLength   = errors.New("krid: wrong length")
    ErrChars    = errors.New("krid: unexpected characters")
    ErrChecksum = errors.New("krid: checksum mismatch")
    ErrDate     = errors.New("krid: invalid date")
    ErrPrefix   = errors.New("krid: unknown prefix")
    ErrLegacyZip = errors.New("krid: legacy 6-digit postal code")
)
```

By checking with `errors.Is`, a form can show "The number of digits is wrong" and "Please check the number again" separately.

Normalization rules: remove hyphens, spaces and dots. Convert full-width digits to half-width. Any other character is `ErrChars`.

Implement `Scanner`/`Valuer` from `database/sql` and `encoding.TextMarshaler` on the number types, so they can be used directly as struct field types.

## 7. Personal information

This package handles sensitive numbers, so this is part of the design.

- A number type's `String()` returns the canonical form, but `fmt.Formatter` and `slog.LogValuer` are implemented so that **the masked value** appears when printed with `fmt`'s `%v` and with `slog`. When the original is needed, call `Reveal()` explicitly. This is a default that prevents accidental leaks into logs. It applies to resident registration numbers, foreigner registration numbers, driver's license numbers and passport numbers.
- The package does not store or transmit values.
- Notice in the README: under the Personal Information Protection Act (개인정보 보호법), resident registration numbers may only be processed when there is a legal basis, so state that the existence of this validator does not mean it is fine to collect them. The article citation will be added after confirmation.
- Test vectors use generated fake numbers that only pass the checksum. No real numbers go into the repository.

## 8. Package structure

```
krid/                 Core. Uses only the standard library
  brn.go crn.go rrn.go frn.go phone.go zip.go
  normalize.go mask.go errors.go
krid/playground/      Separate go.mod. go-playground/validator tag registration and Korean error messages
krid/kridtest/        Valid number generator for tests (fake numbers with correct checksums)
```

`kridtest` is used to build fixtures in the test code of services that use this package. Its purpose is to reduce the practice of putting real numbers in tests.

## 9. Testing

| Layer | Method |
|---|---|
| Rules | Valid/invalid vector tables for each kind. Each vector has a comment on which rule it tests |
| Cross-validation | Compare verdicts with eGovFrame `EgovNumberCheckUtil` on 100,000 random inputs (development script) |
| Property tests | Numbers produced by `kridtest` are always `Valid`; changing one digit always makes checksum kinds invalid |
| Fuzzing | `Parse` and `Mask` do not panic on any input |
| Benchmarks | `Valid` runs without allocation |

## 10. Phases

| Phase | Scope | Completion criteria |
|---|---|---|
| v0.1 | Business, corporate, resident, foreigner, phone and postal code numbers. validator integration. Masking | Source and vectors for every rule. Coverage 95% or higher |
| v0.2 | Driver's license, passport and vehicle numbers. `kridtest` generator. SQL/JSON interfaces | - |
| v1.0 | Freeze the API. Apply for listing on awesome-go and the community list in the go-playground/validator docs | Incorporate feedback from external users |

v0.1 is about two weekend days of work.

## 11. Risks

| Risk | Mitigation |
|---|---|
| Small impact. Perception that anyone can write this code in 30 minutes | Base the differentiation on "correctness": handling post-2020 resident numbers, test vectors, log masking by default. Show examples of bugs in common implementations on the first screen of the README |
| Wrong rules block legitimate users | A source for every rule. For uncertain cases, default to the lenient side (optional checksum, no existence check) |
| Numbering scheme changes (phone ranges, passport format, etc.) | Separate the range tables into data files and record change history in the CHANGELOG |
| Concerns about distributing a resident number validator at all | Do format validation only, and separate the generator into `kridtest`, stating that it is for testing. Masking as the default behavior |
| The same thing may already exist | Do the re-check in section 0 first |

## 12. Decisions needed

1. Name. `krid` (default proposal), `krvalid`, `kokr`.
2. Whether to include resident registration numbers in v0.1. Including them makes the package much more useful but brings the burden of section 7. This document includes them.
3. Whether to put the validator integration in a submodule or a separate repository. A submodule is recommended.
4. Whether to make log masking the default behavior. This document makes it the default, but `%v` not printing the original may be surprising.

## References

- Introduction to YooGenie's Go validation packages — https://yoogenie.github.io/categories/%EC%98%A4%ED%94%88%EC%86%8C%EC%8A%A4/
- arkd0ng/go-utils/validation — https://pkg.go.dev/github.com/arkd0ng/go-utils/validation
- eGovFrame number validity check — https://www.egovframe.go.kr/wiki/doku.php?id=egovframework:%EB%B2%88%ED%98%B8%EC%9C%A0%ED%9A%A8%EC%84%B1%EC%B2%B4%ED%81%AC
- django-korean-fields — https://github.com/bluedisk/django-korean-fields
- go-playground/validator — https://github.com/go-playground/validator
