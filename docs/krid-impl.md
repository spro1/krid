# krid implementation design (v0.1)

**English** | [한국어](krid-impl.ko.md)

- Base document: `krid-design.md` (2026-11-29 draft)
- Scope: v0.1 (business registration number (사업자등록번호), corporate registration number (법인등록번호), resident registration number (주민등록번호), foreigner registration number (외국인등록번호), phone, postal code, validator integration, masking)
- This document records only the decisions needed to turn the design document into code. Background and scope follow the base document.
- Revised on 2026-11-29 after implementation to match the actual code. Decisions that changed during implementation are collected in section 11.

## 1. Changes from the base document

Three places in the base document do not work as written once you try to implement them.

| # | Base document | Problem | Decision in this design |
|---|---|---|---|
| 1 | Number types implement both `Format() string` and `fmt.Formatter` (sections 6, 7) | The `fmt.Formatter` method is `Format(fmt.State, rune)`, so the names collide and it does not compile | Keep `Format() string` and do not implement `fmt.Formatter`. Masking is solved by item 2 below |
| 2 | For sensitive types, `String()` returns the raw value and `%v` is masked (section 7) | `String()` and `%s` give different results for the same type. This is the source of the "surprise" that decision 4 worried about | For sensitive types (resident, foreigner), `String()` also returns the masked value. The raw value comes from `Reveal()`. For the other types, `String()` is the canonical form |
| 3 | `kridtest` is v0.2 (section 10) | v0.1 property tests need a valid-number generator | Put the generator in v0.1. It is one file |

As a result of item 2, the meaning of `String()` in the `Number` interface differs by type. So `Kind[T Number]` and the `Number` interface are not in the code. No code in the package takes this interface, and as long as the method names match, usage (section 3) stays the same.

## 2. Modules and files

```
krid/                      module github.com/spro1/krid   (go 1.22, standard library only)
  errors.go                6 sentinel errors
  digits.go                digits type, normalize, maskDigits
  brn.go  crn.go           business, corporate
  rrn.go                   resident + foreigner (same structure, one file)
  phone.go  phone_table.go phone checks, number range table
  zip.go
  internal/checksum/       4 checksum calculations. Shared by krid and kridtest
  kridtest/                generator of valid fake numbers
  kridpg/                  module github.com/spro1/krid/kridpg
    go.mod                 require: krid, go-playground/validator/v10
    register.go            tag registration
    translate.go           Korean messages
```

- Go 1.22 is the minimum, because of `log/slog` and `math/rand/v2` in `kridtest`. `kridpg` is go 1.26 because validator v10.30.6 requires it.
- The number range table's "split into a data file" (section 11) is implemented as a single Go table literal file (`phone_table.go`). There is no separate `embed` or parser. Change history goes in the CHANGELOG.
- The submodule is tagged separately in the form `kridpg/v0.1.0`. `go.work` is not used because it tried to fetch the unpublished krid from the remote and failed. Until krid v0.1.0 was published, `kridpg/go.mod` used `replace github.com/spro1/krid => ../`; it was removed when v0.1.0 was tagged, and `kridpg` now requires the published module.

## 3. Core types

### 3.1 Value representation

```go
// Fixed-size value holding ASCII digits only. The zero value is an empty number.
type digits struct {
    b [16]byte // Larger than 13 because phone numbers can arrive with +82 at up to 14 digits
    n uint8
}

type BizNo      struct{ d digits }
type CorpNo     struct{ d digits }
type ResidentNo struct{ idNo }  // idNo{ x digits }: stored XOR-scrambled (3.4)
type ForeignNo  struct{ idNo }
type PhoneNo    struct{ d digits; kind PhoneKind; split uint8 }
type ZipCode    struct{ d digits }
```

Why an array: `Parse` and `Valid` finish without heap allocation (the benchmark condition in section 9), and values can be compared with `==` and used as map keys.

### 3.2 Rule values

```go
type BRNRule   struct{}
type CRNRule   struct{}
type RRNRule   struct{ strict bool }
type FRNRule   struct{ strict bool }
type PhoneRule struct{ mobileOnly, legacy bool }
type ZipRule   struct{}

var (
    BRN    BRNRule
    CRN    CRNRule
    RRN    RRNRule
    FRN    FRNRule
    Phone  PhoneRule
    Mobile = PhoneRule{mobileOnly: true}
    Zip    ZipRule
)

func (r RRNRule) Strict() RRNRule        // also checks the checksum
func (r FRNRule) Strict() FRNRule
func (r PhoneRule) AllowLegacy() PhoneRule // allows 011, 016–019
```

There is one reason to export the rule types: methods of unexported types do not appear in the pkg.go.dev documentation.

Methods of each rule:

| Method | BRN | CRN | RRN | FRN | Phone/Mobile | Zip |
|---|---|---|---|---|---|---|
| `Valid(s) bool` | O | O | O | O | O | O |
| `Parse(s) (T, error)` | O | O | O | O | O | O |
| `Mask(s) string` | O | O | O | O | O | None |

`Valid` is the one line `_, err := r.Parse(s); return err == nil`.

### 3.3 Methods of number types

| Method | Regular types (BizNo, CorpNo, PhoneNo, ZipCode) | Sensitive types (ResidentNo, ForeignNo) |
|---|---|---|
| `String()` | Canonical form `1208147521` | Masked `9001011******` |
| `Format()` | `120-81-47521` | `900101-1234567` (raw value. Called explicitly) |
| `Reveal()` | None | Canonical raw value |
| `GoString()` | None | Masked. Covers `%#v` |
| `LogValue()` | None | Masked. Covers `slog` |
| `MarshalText` / `UnmarshalText` | Canonical form | Canonical raw value (needed for JSON round trips) |
| `IsZero()` | O | O |

Additional accessors:

- `BizNo.Kind() BizKind`: from the middle two digits: individual taxable, individual tax-exempt, for-profit corporation head office, for-profit corporation branch, non-profit corporation, national/local government, foreign corporation, other. A code not in the table returns `BizUnknown` and **still passes validation**.
- `ResidentNo.Birth() time.Time`, `ResidentNo.Female() bool`. `ForeignNo` has the same.
- `PhoneNo.Kind() PhoneKind`, `PhoneNo.E164() (string, error)`. Representative numbers return `ErrPrefix`.

`Scanner`/`Valuer` are v0.2, as in section 10 of the base document.

### 3.4 Paths masking does not block

These go into the README as written.

- If you `json.Marshal` a struct that has a sensitive type as a field, or pass the whole struct to `slog`'s JSON handler, the raw value comes out. This is because `MarshalText` must emit the raw value for JSON round trips to work. `LogValue` applies only when the value goes directly into an attribute.
- Non-string format verbs such as `%d`, and `%v` on a value held in a lowercase (unexported) field, print the internal byte array without going through `String()`. Implementing `fmt.Formatter` would block this, but it was left out because of the name collision in section 1, item 1.
- Instead, resident and foreigner registration numbers are stored internally XORed with a fixed key (`scramble` in `rrn.go`). If printed, neither the digits nor their ASCII codes are visible. `==` comparison and zero allocations are unchanged. This only guards against accidentally ending up in logs; it is not encryption.

## 4. Common processing

### 4.1 Normalization

```go
// Extracts only the digits from s and returns them as digits. ErrLength if longer than max.
func normalize(s string, max int, extra string) (digits, error)
```

- Iterates once, rune by rune.
- `0`–`9` are kept as is; full-width `０`–`９` (U+FF10–FF19) are converted to half-width.
- `-`, spaces, tabs and `.` are skipped. Characters in `extra` are also skipped. Only phone numbers pass `"()"`; a single leading `+` is stripped before normalizing.
- Any other character is `ErrChars`.

Phone numbers follow "keep only the digits" from section 5.5 of the base document, but stray characters such as letters are rejected with `ErrChars`, the same as for the other kinds. `+` is allowed only at the start.

### 4.2 Error order

Errors are returned as sentinels without wrapping (no allocation). For input that breaks several rules, the first one hit in the order below is returned.

1. `ErrChars`
2. `ErrLength` (`ErrLegacyZip` for a 6-digit postal code)
3. `ErrPrefix` (phone prefix and first digit of the exchange, 7th digit of resident/foreigner numbers, business number component ranges, all-zero corporate number)
4. `ErrDate`
5. `ErrChecksum`

An all-zero number (`000-00-00000`) passes the business and corporate checksums, so it is rejected separately. It often arrives as a form placeholder value. Like python-stdnum, business registration numbers are also checked for a tax office code (세무서 코드) of 101 or higher, a type code other than 00, and a serial number other than 0000; all-zero numbers are caught here.

### 4.3 Masking

```go
// Keeps the format of s (hyphens, spaces) and replaces the digits from the from-th (counting from the end if negative) up to before the last keepTail with '*'.
// Digits are detected with unicode.IsNumber: wider than what normalize accepts, so no digit leaks.
func maskDigits(s string, from, keepTail int) string
```

| Kind | Masked digit positions | Result |
|---|---|---|
| RRN, FRN | 8th to end | `900101-1******` |
| BRN | 6th to end | `120-81-*****` |
| CRN | 7th to end | `110111-*******` |
| Phone, Mobile | middle exchange | `010-****-6789` |
| Representative numbers, unparsable phone numbers | all but the last 4 | `****-1234` |

Every rule uses a fixed position counted from the front. At first, business and corporate numbers were masked as "last n digits", but with input that had extra digits appended (`120-81-47521-99`) the masking window shifted and digits that should be hidden were exposed. Counting from the front, longer input gets more masking.

`Mask` does not validate; it scans the input string as is. It does not panic if the digit count is wrong or other characters are mixed in. For phone numbers, if `Parse` fails the exchange position is unknown, so only the last 4 digits are kept. Representative numbers use the same rule. Had they been different, combining the results of `Phone.Mask` and `Mobile.Mask` would have revealed the whole number.

## 5. Checks by kind

Checksum calculation lives in `internal/checksum`. Input is digit bytes; output is the expected check digit.

| Kind | Calculation | Confidence |
|---|---|---|
| BRN | Sum of the first 9 digits × `1 3 7 1 3 7 1 3 5` + `(9th digit × 5) / 10`. Check digit = `(10 - sum % 10) % 10` | Matches eGovFrame (100,000 random inputs) |
| CRN | Sum of the first 12 digits × repeating `1 2`. Check digit = `(10 - sum % 10) % 10` | Matches eGovFrame (100,000 random inputs) |
| RRN | Sum of the first 12 digits × `2 3 4 5 6 7 8 9 2 3 4 5`. Check digit = `(11 - sum % 11) % 10` | Matches eGovFrame (100,000 random inputs) |
| FRN | Same sum as RRN. Check digit = `((11 - sum % 11) % 10 + 2) % 10` | Matches eGovFrame (100,000 random inputs) |

All four formulas match `internal/checksum/egov_test.go`, a Go port of the logic in eGovFrame (전자정부 표준프레임워크) `EgovNumberCheckUtil`, when compared on 100,000 random inputs per kind. eGovFrame determines the century of a foreigner registration number from the first digit of the birth year, but krid determines it from the 7th digit, as with resident registration numbers.

There are single-digit errors the checksum cannot catch. For CRN, changing a weight-2 digit by 5; for RRN and FRN, when the remainder of the sum is 0 versus 10, the check digit is the same. This is a property of the algorithm itself, so property tests exclude these cases.

### 5.1 7th digit of resident and foreigner numbers

| Value | Century | Holder | Accepting rule |
|---|---|---|---|
| 1, 2 | 1900 | Korean national | RRN |
| 3, 4 | 2000 | Korean national | RRN |
| 9, 0 | 1800 | Korean national | RRN |
| 5, 6 | 1900 | Foreigner | FRN |
| 7, 8 | 2000 | Foreigner | FRN |

Odd is male, even is female (0 is female). The date is checked against days per month and leap years after applying the century. Future dates are not rejected; depending on the clock would make tests and results unstable.

The extra conditions for foreigner registration numbers in the eGovFrame implementation (8th–9th digits even, 12th digit 6–9) are not included. They may not hold for numbers issued after October 2020, and this follows the base document's "when unsure, be lenient" principle.

### 5.2 Phone numbers

Check order:

1. Trim leading spaces and tabs, strip one leading `+`, then `normalize(s, 14, "()")`.
2. If the digits start with `82`, strip it. If the remaining digits do not start with `0`, prepend `0` (accepts both `+82 10…` and `+82 010…`). Domestic numbers start with `0` or `1`, so they are not confused with an `82` prefix. Leftover bytes at the end of the array are cleared so `==` comparison works.
3. If there are 0 digits or more than 12, `ErrLength`.
4. If the input started with `+` but not `82`, `ErrPrefix`.
5. Look up the prefix in the table in `phone_table.go`. If not found, `ErrPrefix`; if the digit count is out of range, `ErrLength`.
6. For 010, 070 and area codes, the digit after the prefix (first digit of the exchange) must be 2–9. Otherwise `ErrPrefix`. 050 and 080 are not checked because Article 7(4) of the Rules allows 0 and 1.
7. Old identification numbers (011, 016–019) are accepted only with `AllowLegacy()`, because they were all retired with the 2G shutdown in 2021. `Phone` is the same. Only `UnmarshalText`, which reads stored data, allows them.
8. `Mobile` returns `ErrPrefix` if the kind is not mobile.

The number range table was checked against the MSIT Telecommunications Numbering Management Rules (과기정통부 「전기통신번호관리세칙」) (Notice No. 2021-93 (고시 제2021-93호)): the area code list (Article 7(3)), A=2–9 in `010-ABYY-YYYY` and `070-ABYY-YYYY` (Article 20(4) and (5)), and representative numbers 15YY, 16YY, 18YY (Article 11). The total digit counts for 050 and 080 are not in the Rules, so common practice is followed.

```go
var phoneTable = []struct {
    prefix   string
    kind     PhoneKind
    min, max uint8
    split    uint8 // digit count of the first group in Format
    exch     bool  // check exchange first digit 2–9
}{
    {"010", PhoneMobile, 11, 11, 3, true},
    {"011", PhoneLegacyMobile, 10, 11, 3, false}, // same for 016, 017, 018, 019
    {"02", PhoneLandline, 9, 10, 2, true},
    {"031", PhoneLandline, 10, 11, 3, true},      // same for 032, 033, 041–044, 051–055, 061–064
    {"070", PhoneVoIP, 11, 11, 3, true},
    {"050", PhoneVirtual, 11, 12, 4, false},
    {"080", PhoneTollFree, 10, 11, 3, false},
    {"15", PhoneRepresentative, 8, 8, 4, false},  // same for 16, 18
}
```

Break points in `Format()`:

| Kind | Rule | Example |
|---|---|---|
| Representative number | 4-4 | `1588-1234` |
| 050x | 4-(rest)-4 | `0507-1234-5678` |
| Others | prefix-(rest)-4 | `02-312-4567`, `010-2345-6789` |

### 5.3 Postal codes

5 digits passes, 6 digits is `ErrLegacyZip`, anything else is `ErrLength`. `Format()` is the same as `String()`.

## 6. validator integration (`kridpg`)

```go
package kridpg

func Register(v *validator.Validate) error
func RegisterTranslations(v *validator.Validate, t ut.Translator) error
```

| Tag | Rule |
|---|---|
| `kr_brn` | `krid.BRN` |
| `kr_crn` | `krid.CRN` |
| `kr_rrn`, `kr_rrn_strict` | `krid.RRN`, `krid.RRN.Strict()` |
| `kr_frn`, `kr_frn_strict` | `krid.FRN`, `krid.FRN.Strict()` |
| `kr_mobile` | `krid.Mobile` |
| `kr_phone` | `krid.Phone` |
| `kr_zip` | `krid.Zip` |

- The whole implementation is a loop over one `map[string]func(string) bool` that calls `RegisterValidation`.
- If the field is not a string, `false`.
- An empty string is `false`. Optional fields use validator's convention, `omitempty,kr_brn`.
- Korean messages use `universal-translator`, which validator already depends on. No new dependency. One sentence per tag (e.g. "{0}은(는) 올바른 사업자등록번호가 아닙니다", meaning "{0} is not a valid business registration number").

## 7. `kridtest`

```go
package kridtest

func BRN(r *rand.Rand) string
func CRN(r *rand.Rand) string
func RRN(r *rand.Rand) string    // checksum correct too. Passes Strict
func FRN(r *rand.Rand) string
func Mobile(r *rand.Rand) string // 010 + 8 digits
```

Taking a `*rand.Rand` makes tests reproducible by seed. Random digits are filled in and the last digit is appended with `internal/checksum`. The first line of the package documentation says "for test fixtures; generated numbers have nothing to do with whether such a number exists".

## 8. Tests

| File | Contents |
|---|---|
| `krid_test.go` | Tables of valid and invalid vectors. Each row states which rule it tests and the expected error |
| `prop_test.go` (`package krid_test`) | `kridtest` numbers are always `Valid`. For checksum kinds, changing one digit makes it invalid, except changes the algorithm cannot catch (CRN ±5; RRN/FRN excluded) |
| `fuzz_test.go` | `FuzzParse`, `FuzzMask`: no panic on any input. No digits remain in the positions `Mask` should hide |
| `prop_test.go` (`TestValidAllocs`) | `testing.AllocsPerRun` shows 0 allocations for `Valid` for every kind |
| `internal/checksum/egov_test.go` | Checksums match a Go port of eGovFrame on 100,000 random inputs per kind |
| `leak_test.go` | Printing sensitive types with `%v`, `%s`, `%q`, `%#v`, and the `slog` text and JSON handlers shows none of the trailing raw digits |
| `kridpg/register_test.go` | One pass and one fail per tag, non-string fields, Korean messages |

Starting vectors computed by hand:

| Kind | Value | Expected |
|---|---|---|
| BRN | `124-81-00998`, `220-81-62517`, `120-81-47521` (published corporate numbers) | Valid |
| BRN | `120-81-47520` | `ErrChecksum` |
| CRN | `130111-0006246` (published corporate number) | Valid |
| RRN | `900101-1234567` | Valid by default, `ErrChecksum` with Strict |
| RRN | `900101-3234563` | Valid with Strict (born 2090, so never a real number) |
| RRN | `900230-1234567` | `ErrDate` |
| RRN | `900101-5234567` | `ErrPrefix` (foreigner digit) |
| FRN | `900101-7234566` | Valid with Strict (born 2090, so never a real number) |

The resident and foreigner vectors are made-up numbers. The business and corporate vectors are publicly disclosed numbers, so they can go in the repository.

The cross-check is `internal/checksum/egov_test.go`: the eGovFrame logic ported to Go, compared on 100,000 random inputs per kind and kept as a regression test.

CI is a single GitHub Actions file that runs `go vet ./...`, `go test -race -cover ./...`, `govulncheck` and a `gofmt` check in both modules. Fuzzing in CI runs only the seed corpus.

## 9. Implementation order

| Step | Task | Done when |
|---|---|---|
| 0 | Re-search pkg.go.dev for `korea`, `korean`, `kr`, `brn`, `rrn` (base document section 0) | Confirmed there is no package with the same scope |
| 1 | `errors.go`, `digits.go` and tests | Normalization and masking vectors pass, fuzzing passes |
| 2 | `internal/checksum`, `brn.go`, `crn.go` | Published number vectors pass |
| 3 | `rrn.go` (resident + foreigner) | Date, 7th digit and Strict vectors pass, `leak_test.go` passes |
| 4 | `phone.go`, `phone_table.go`, `zip.go` | Min and max digit-count vectors pass for every row of the range table |
| 5 | `kridtest`, property tests, allocation tests | Coverage 95% or higher |
| 6 | `kridpg` module | 9 tags registered, Korean messages |
| 7 | README (bug examples from common implementations, the limits in section 3.4, privacy notice), CI, `v0.1.0` tag | - |

Steps 1–4 are the first day's work, 5–7 the second day's.

## 10. Things to check before coding

> Results checked after implementation on 2026-11-29: the FRN formula matches the eGovFrame source (100,000-case comparison). The resident registration number overhaul took effect in October 2020 and was confirmed to apply to new and changed numbers (whether it applies to foreigners is unconfirmed). The phone range table was checked against the MSIT Numbering Management Rules (Notice 2021-93) except the total lengths of 050 and 080. The business type code table remains unconfirmed. A fresh competitor search still found no Go package that covers all of these in one place (`beautiful-store/validate-registration-number` covers only resident and foreigner numbers). The python-stdnum component range check was added for business registration numbers. Details are in the README's "Sources and limits".

Of the items the base document deferred "until sources are confirmed", only those that block v0.1 are listed. The following were not confirmed in this design either.

| Item | Impact if wrong | Where to check |
|---|---|---|
| FRN checksum formula | `FRN.Strict()` rejects valid numbers. No impact in default mode | eGovFrame `EgovNumberCheckUtil` source |
| Effective date and scope of the October 2020 resident registration number overhaul (whether foreigner registration numbers are included) | The descriptions in the docs and README are wrong. No impact on code, which already defaults to the lenient side | Ministry of the Interior and Safety (행정안전부) press release |
| Business number type code table | `Kind()` returns the wrong kind. No impact on validation results | National Tax Service (국세청) materials |
| Phone range table (050x digit count, representative number ranges, current status of old identification numbers) | Rejects valid numbers or accepts nonexistent ranges | MSIT Telecommunications Numbering Management Rules |
| Legal provision for handling resident registration numbers | README notice wording | Text of Article 24-2 of the Personal Information Protection Act (개인정보 보호법) |

The first three are designed so that even if wrong, default-mode results do not change. The only one that could block real users is the phone range table.

## 11. What changed during implementation

| Item | Original design | Implementation | Reason |
|---|---|---|---|
| Minimum Go | 1.21 | 1.22 | `math/rand/v2` |
| Submodule linking | `go.work` | `replace ../` | Workspace mode looked up the unpublished module on the remote |
| `digits` array | 13 bytes | 16 bytes | Phone input with +82 |
| Business registration number | Checksum + all-zero rejection | Checksum + component ranges | Aligned with python-stdnum |
| Phone numbers | Prefix and digit count | Added exchange first digit 2–9 | Article 7(2), Article 20(4) and (5) of the Rules |
| Business/corporate mask | Last n digits | Keep only the first n digits | Hidden digits were exposed on long input |
| Representative number mask | Mask the last 4 digits | Keep only the last 4 digits | Combining per-rule masks revealed the whole number |
| Stored value of resident/foreigner numbers | Raw value | Scrambled with XOR | Raw value exposed when unexported fields are printed |
| Mask digit detection | ASCII, full-width | All Unicode number characters (`unicode.IsNumber`) | Digits from other scripts were shown as is |
| Property tests | Changing one digit always invalidates | Excludes CRN ±5, RRN and FRN | The checksum algorithms inherently cannot catch these |
| eGovFrame cross-check | Run and compare in Java | Compare against logic ported to Go | A Go port runs in CI without a Java runtime and stays in the repository as a regression test |
| `UnmarshalText` | Written per type | One generic function | Same code six times |
| Submodule name | `playground` (package `kridpg`) | `kridpg` | Import path and package name should match |
