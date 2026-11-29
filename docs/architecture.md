# krid architecture

**English** | [한국어](architecture.ko.md)

How krid is put together and why. For usage see the [README](../README.md); for the background of decisions see the [design](krid-design.md) and [implementation design](krid-impl.md) documents.

## 1. Principles

| Principle | Where it shows in the code |
|---|---|
| The core uses only the standard library | No `require` in `go.mod`. External dependencies live only in the `kridpg` submodule |
| No network | Format checks only. Whether a number exists is never checked |
| When unsure, be lenient | Resident and foreigner checksums are off by default (only with `Strict()`) |
| Do not leak by accident | Resident and foreigner numbers are masked on every output path, and stored scrambled |
| Zero allocations when validating | Fixed-size arrays, unwrapped sentinel errors |
| Every rule has a source | The README "Sources and limits" table, the eGovFrame cross-check test |

## 2. Modules and packages

```mermaid
flowchart LR
    subgraph core["module github.com/spro1/krid (standard library only)"]
        krid["krid<br/>rule values, number types, normalization, masking"]
        checksum["internal/checksum<br/>4 check-digit functions"]
        kridtest["kridtest<br/>fake number generator"]
    end
    subgraph pg["module github.com/spro1/krid/kridpg"]
        kridpg["kridpg<br/>validator tags, Korean messages"]
    end
    validator["go-playground/validator/v10"]
    krid --> checksum
    kridtest --> checksum
    kridpg --> krid
    kridpg --> validator
```

- `krid` and `kridtest` share `internal/checksum`, so the generator and the validator use the same formulas and cannot drift apart. Being `internal`, it cannot be imported from outside.
- `kridpg` is a separate module so that users of the core do not download validator and its dependencies (`golang.org/x/crypto` and others).

## 3. File map

| File | Role |
|---|---|
| `errors.go` | Package doc, the 6 sentinel errors and their precedence |
| `digits.go` | The `digits` value type, `normalize`, `parseFixed`, `maskDigits`, `unmarshalText` |
| `brn.go` | Business registration number: `BRNRule`, `BizNo`, `BizKind` |
| `crn.go` | Corporate registration number: `CRNRule`, `CorpNo` |
| `rrn.go` | Resident and foreigner numbers: `RRNRule`, `FRNRule`, `ResidentNo`, `ForeignNo`, shared `idNo`, scrambling |
| `phone.go` | Phone parsing: `PhoneRule`, `PhoneNo` |
| `phone_table.go` | Number band data: `PhoneKind`, `phoneTable` |
| `zip.go` | Postal code: `ZipRule`, `ZipCode` |
| `internal/checksum/checksum.go` | BRN, CRN, RRN, FRN check digits |
| `kridtest/kridtest.go` | Fake numbers with valid checksums |
| `kridpg/register.go`, `translate.go` | Registers the 9 tags, Korean messages |

## 4. Core types

Each kind of number pairs a **rule value** with a **number type**.

```go
var BRN BRNRule                          // rule value: stateless, exposed as a package variable
func (BRNRule) Parse(s string) (BizNo, error)
func (BRNRule) Valid(s string) bool
func (BRNRule) Mask(s string) string

type BizNo struct{ d digits }            // number type: holds only values that passed validation
func (BizNo) String() string             // canonical form
func (BizNo) Format() string             // hyphenated form
```

- Options return a new rule value: `RRN.Strict()`, `Phone.AllowLegacy()`. Rule values are immutable and safe to share across goroutines.
- A number type's zero value is the empty number, checked with `IsZero()`. A failed `Parse` always returns the zero value.
- Every number type implements `encoding.TextMarshaler`/`TextUnmarshaler`, so it can be a JSON field directly. An empty string becomes the zero value.

### 4.1 `digits`: an allocation-free value

```go
type digits struct {
    b [16]byte // ASCII digits. 16 because a phone number with +82 can have up to 14
    n uint8    // length in use
}
```

- Being an array, `Parse` finishes without heap allocation (pinned by `TestValidAllocs`).
- Being a value type, it supports `==` and use as a map key. For that, bytes past `n` are always zero (phone parsing `clear`s them after removing `82`).

## 5. Processing flow

### 5.1 The common `Parse` pipeline

```mermaid
flowchart TD
    in["input string"] --> norm["normalize<br/>keep digits, full-width → ASCII<br/>skip - space ."]
    norm -->|other characters| eChars[ErrChars]
    norm --> len{digit count}
    len -->|wrong| eLen["ErrLength<br/>(6-digit postal code: ErrLegacyZip)"]
    len --> prefix{"prefix / type digit<br/>component ranges"}
    prefix -->|wrong| ePrefix[ErrPrefix]
    prefix --> date{"birth date<br/>(resident, foreigner)"}
    date -->|wrong| eDate[ErrDate]
    date --> sum{"checksum<br/>(BRN, CRN, Strict)"}
    sum -->|wrong| eSum[ErrChecksum]
    sum --> ok["number type value"]
```

This order is the error precedence: an input that breaks several rules returns the first error hit. Errors are unwrapped sentinels, so both `errors.Is` and `==` work. The point is to let a form say "wrong number of digits" apart from "please check the number".

`normalize` keeps scanning past the digit limit, because a bad character further on must win over `ErrLength`.

### 5.2 Phone numbers

```mermaid
flowchart TD
    in[input] --> plus["trim leading space, remember a leading +"]
    plus --> norm["normalize (parentheses skipped too)"]
    norm --> cc{"starts with 82?"}
    cc -->|yes| strip["drop 82<br/>prepend 0 if it does not start with 0"]
    cc -->|no| lenchk
    strip --> lenchk{"1–12 digits?"}
    lenchk -->|no| eLen[ErrLength]
    lenchk --> pluschk{"leading + but not 82?"}
    pluschk -->|yes| ePrefix1[ErrPrefix]
    pluschk --> table["look up prefix in phoneTable"]
    table -->|none| ePrefix2[ErrPrefix]
    table --> range{"length range for the kind"}
    range -->|outside| eLen2[ErrLength]
    range --> exch{"010, 070, area codes:<br/>exchange starts 2–9"}
    exch -->|no| ePrefix3[ErrPrefix]
    exch --> legacy{"01X needs AllowLegacy?<br/>Mobile needs a mobile?"}
    legacy -->|fails| ePrefix4[ErrPrefix]
    legacy --> ok[PhoneNo]
```

All number bands live in one table in `phone_table.go`. Each row holds the prefix, kind, minimum and maximum length, the first group length for `Format`, and whether the exchange digit is checked. When the numbering plan changes, edit this table and record it in CHANGELOG.

### 5.3 Resident and foreigner numbers

Both share one embedded `idNo` because their structure is identical. The 7th digit decides the century and resident/foreigner; a mismatch with the rule (RRN/FRN) is `ErrPrefix`.

| 7th digit | Century | Holder |
|---|---|---|
| 9, 0 | 1800 | Resident |
| 1, 2 | 1900 | Resident |
| 3, 4 | 2000 | Resident |
| 5, 6 | 1900 | Foreigner |
| 7, 8 | 2000 | Foreigner |

Future birth dates are accepted. Results that depend on the clock would make tests and production drift.

## 6. Masking and privacy

### 6.1 `Mask`

Every `Mask` is built on one function, `maskDigits(s, from, keepTail)`. It walks the input without validating it, turns digits into `*`, and keeps formatting such as hyphens and spaces.

| Rule | Keeps | Example |
|---|---|---|
| RRN, FRN | First 7 digits | `900101-1******` |
| BRN | First 5 digits | `120-81-*****` |
| CRN | First 6 digits | `110111-*******` |
| Phone, Mobile | Prefix and last 4 digits | `010-****-6789` |
| Representative numbers, unparsable phone input | Last 4 digits | `****-1234` |

Three design rules:

1. **Fixed positions counted from the front.** An input with extra digits gets more of them hidden. Hiding "the last n digits" instead shifts the window on long input and exposes digits meant to be hidden.
2. **Every Unicode number character is masked** (`unicode.IsNumber`: digits of any script, superscripts, circled numbers). This is wider than what `normalize` accepts (ASCII, full-width), so even input that would be rejected never keeps digits in its mask.
3. **Masks of the same number never combine into the original.** That is why representative numbers use the same rule as unparsable input (keep the last 4).

`FuzzMask` checks these properties on random input.

### 6.2 Output paths of the sensitive types

`ResidentNo` and `ForeignNo` close, one by one, the paths through which someone could log them by accident.

| Path | Handling |
|---|---|
| `String()`, `%v`, `%s`, `%q`, `%x` | `String()` returns the masked value |
| `%#v` | `GoString()` returns the masked value |
| `slog` attribute | `LogValue()` returns the masked value |
| `%v` of an unexported field, `%d` | `fmt` bypasses methods and dumps internal bytes. Stored digits are XOR'ed with a fixed key so no digits appear |
| When the original is needed | Call `Reveal()` or `Format()` explicitly |
| JSON | `MarshalText` returns the original. A known exposure kept for round-tripping |

XOR scrambling is its own inverse and deterministic, so `==` keeps working. The key is in the code, so this is protection against accidental exposure, not encryption.

`leak_test.go` checks that none of these paths prints the original digits or their ASCII codes.

## 7. Checksums and verification against sources

Functions in `internal/checksum` take ASCII digit bytes and return the expected check digit.

| Kind | Formula |
|---|---|
| BRN | Sum of the first 9 digits × `1 3 7 1 3 7 1 3 5` + ⌊9th × 5 / 10⌋, `(10 − sum mod 10) mod 10` |
| CRN | Sum of the first 12 digits × alternating `1 2`, `(10 − sum mod 10) mod 10` |
| RRN | Sum of the first 12 digits × `2 3 4 5 6 7 8 9 2 3 4 5`, `(11 − sum mod 11) mod 10` |
| FRN | The RRN value plus 2, mod 10 |

`egov_test.go` ports the calculation parts of eGovFrame's `EgovNumberCheckUtil`, kept close to the original, and checks that results match on 100,000 random inputs per kind. If the original changes, update this test and compare again.

## 8. validator integration

`kridpg.Register` walks a table pairing tag names with `Valid` functions and calls `RegisterValidation`. All rule logic lives in the core; this module only connects it.

- Non-string fields fail.
- Empty strings fail too. Use `omitempty,kr_brn` for optional fields.
- `RegisterTranslations` adds Korean messages through universal-translator, which validator already uses. No new dependency.

## 9. Test strategy

| Layer | File | What it checks |
|---|---|---|
| Rule vectors | `krid_test.go` | Valid and invalid inputs per kind with the expected error. Each row says what it tests |
| Cross-check | `internal/checksum/egov_test.go` | Checksums match eGovFrame |
| Properties | `prop_test.go` | `kridtest` numbers are always valid. Changing one digit invalidates them (except cases the algorithm cannot catch) |
| Allocations | `prop_test.go` | Zero allocations in `Valid` for every kind |
| Leaks | `leak_test.go` | No original digits on any output path of the sensitive types |
| Fuzzing | `fuzz_test.go` | `Parse` never panics; a parsed phone number re-parses to itself. `Mask` keeps at most a bounded number of digits |
| Integration | `kridpg/register_test.go` | Pass and fail per tag, non-string fields, Korean messages |

Every resident and foreigner number in the tests is made up. The ones with valid checksums are born in 2090 (7th digit 3 and 7), so they cannot exist.

CI (`.github/workflows/test.yml`) runs `go vet`, `go test -race -cover`, `govulncheck` and a `gofmt` check on both modules.

## 10. Adding a new kind of number

1. Create `<kind>.go` with the rule type, the package variable and the number type. `crn.go` is the shortest example.
2. Start `Parse` with `parseFixed` or `normalize`, and follow the error order in 5.1.
3. `Valid` is one line calling `Parse`; `UnmarshalText` is one line calling `unmarshalText`.
4. For sensitive data, give it masked `String`, `GoString` and `LogValue` and scrambled storage, like `idNo`.
5. Put any checksum in `internal/checksum` with a test comparing it against its source implementation.
6. Add vectors to `krid_test.go`, a line each to `TestValidAllocs` and `FuzzParse`, and the tag and message to `kridpg`.
7. Update the support and source tables in both READMEs, and CHANGELOG.
