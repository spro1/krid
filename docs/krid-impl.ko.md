# krid 구현 설계 (v0.1)

[English](krid-impl.md) | **한국어**

- 기준 문서: `krid-design.md` (2026-11-29 초안)
- 범위: v0.1 (사업자, 법인, 주민, 외국인, 전화, 우편번호, validator 연동, 마스킹)
- 이 문서는 설계 문서를 코드로 옮길 때 필요한 결정만 적습니다. 배경과 범위는 기준 문서를 따릅니다.
- 2026-11-29 구현 완료 후 실제 코드에 맞춰 고침. 구현 중 바뀐 결정은 11절에 모았습니다.

## 1. 기준 문서에서 바꾸는 것

구현하려고 보니 그대로는 안 되는 곳이 세 군데 있습니다.

| # | 기준 문서 | 문제 | 이 설계의 결정 |
|---|---|---|---|
| 1 | 번호 타입에 `Format() string`과 `fmt.Formatter`를 둘 다 구현 (6절, 7절) | `fmt.Formatter`의 메서드가 `Format(fmt.State, rune)`이라 이름이 겹쳐 컴파일되지 않음 | `Format() string`을 유지하고 `fmt.Formatter`는 구현하지 않음. 마스킹은 아래 2번으로 해결 |
| 2 | 민감 타입의 `String()`은 원문, `%v`는 마스킹 (7절) | `String()`과 `%s`의 결과가 다른 타입이 됨. 결정 4번이 걱정한 "놀라움"의 원인 | 민감 타입(주민, 외국인)은 `String()`도 마스킹된 값. 원문은 `Reveal()`. 나머지 타입은 `String()`이 정규형 |
| 3 | `kridtest`는 v0.2 (10절) | v0.1의 속성 테스트가 유효 번호 생성기를 필요로 함 | 생성기를 v0.1에 넣음. 파일 하나 분량 |

2번의 결과로 `Number` 인터페이스의 `String()` 뜻이 타입마다 달라집니다. 그래서 `Kind[T Number]`와 `Number` 인터페이스는 코드에 두지 않습니다. 이 인터페이스를 받는 코드가 패키지 안에 없고, 메서드 이름만 맞추면 사용 모습(3절)은 그대로입니다.

## 2. 모듈과 파일

```
krid/                      module github.com/spro1/krid   (go 1.22, 표준 라이브러리만)
  errors.go                센티널 오류 6개
  digits.go                digits 타입, normalize, maskDigits
  brn.go  crn.go           사업자, 법인
  rrn.go                   주민 + 외국인 (구조가 같아 한 파일)
  phone.go  phone_table.go 전화 판정, 대역표
  zip.go
  internal/checksum/       체크섬 계산 4종. krid와 kridtest가 같이 씀
  kridtest/                유효한 가짜 번호 생성기
  kridpg/                  module github.com/spro1/krid/kridpg
    go.mod                 require: krid, go-playground/validator/v10
    register.go            태그 등록
    translate.go           한국어 메시지
```

- Go 1.22가 하한입니다. `log/slog`와 `kridtest`의 `math/rand/v2` 때문입니다. `kridpg`는 validator v10.30.6이 요구해 go 1.26입니다.
- 대역표는 "데이터 파일로 분리"(11절)를 Go 테이블 리터럴 파일 하나(`phone_table.go`)로 구현합니다. `embed`와 파서를 따로 두지 않습니다. 변경 이력은 CHANGELOG에 적습니다.
- 하위 모듈은 `kridpg/v0.1.0` 형식으로 따로 태그합니다. `go.work`는 공개 전인 krid를 원격에서 받으려다 실패해서 쓰지 않습니다. krid v0.1.0 공개 전까지 `kridpg/go.mod`에 `replace github.com/spro1/krid => ../`를 두었고, v0.1.0 태그와 함께 지워 지금은 공개된 모듈을 씁니다.

## 3. 핵심 타입

### 3.1 값 표현

```go
// ASCII 숫자만 담는 고정 크기 값. 제로값은 빈 번호.
type digits struct {
    b [16]byte // 전화번호가 +82 포함 14자리까지 들어오므로 13보다 크게
    n uint8
}

type BizNo      struct{ d digits }
type CorpNo     struct{ d digits }
type ResidentNo struct{ idNo }  // idNo{ x digits }: XOR로 뒤섞어 저장 (3.4)
type ForeignNo  struct{ idNo }
type PhoneNo    struct{ d digits; kind PhoneKind; split uint8 }
type ZipCode    struct{ d digits }
```

배열로 두는 이유: `Parse`와 `Valid`가 힙 할당 없이 끝나고(9절 벤치마크 조건), 값끼리 `==` 비교와 맵 키 사용이 됩니다.

### 3.2 규칙 값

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

func (r RRNRule) Strict() RRNRule        // 체크섬까지 확인
func (r FRNRule) Strict() FRNRule
func (r PhoneRule) AllowLegacy() PhoneRule // 011, 016~019 허용
```

규칙 타입을 공개하는 이유는 하나입니다. 비공개 타입의 메서드는 pkg.go.dev 문서에 나오지 않습니다.

각 규칙의 메서드:

| 메서드 | BRN | CRN | RRN | FRN | Phone/Mobile | Zip |
|---|---|---|---|---|---|---|
| `Valid(s) bool` | O | O | O | O | O | O |
| `Parse(s) (T, error)` | O | O | O | O | O | O |
| `Mask(s) string` | O | O | O | O | O | 없음 |

`Valid`는 `_, err := r.Parse(s); return err == nil` 한 줄입니다.

### 3.3 번호 타입의 메서드

| 메서드 | 일반 타입 (BizNo, CorpNo, PhoneNo, ZipCode) | 민감 타입 (ResidentNo, ForeignNo) |
|---|---|---|
| `String()` | 정규형 `1208147521` | 마스킹 `9001011******` |
| `Format()` | `120-81-47521` | `900101-1234567` (원문. 명시적으로 부른 것) |
| `Reveal()` | 없음 | 정규형 원문 |
| `GoString()` | 없음 | 마스킹. `%#v` 대비 |
| `LogValue()` | 없음 | 마스킹. `slog` 대비 |
| `MarshalText` / `UnmarshalText` | 정규형 | 정규형 원문 (JSON 왕복에 필요) |
| `IsZero()` | O | O |

추가 접근자:

- `BizNo.Kind() BizKind`: 가운데 두 자리로 개인 과세, 개인 면세, 영리법인 본점, 영리법인 지점, 비영리법인, 국가·지자체, 외국법인, 기타. 표에 없는 코드는 `BizUnknown`을 돌려주고 **검증은 통과시킵니다**.
- `ResidentNo.Birth() time.Time`, `ResidentNo.Female() bool`. `ForeignNo`도 같습니다.
- `PhoneNo.Kind() PhoneKind`, `PhoneNo.E164() (string, error)`. 대표번호는 `ErrPrefix`.

`Scanner`/`Valuer`는 기준 문서 10절대로 v0.2입니다.

### 3.4 마스킹이 막지 못하는 경로

README에 그대로 적습니다.

- 민감 타입을 필드로 가진 구조체를 `json.Marshal`하거나 `slog`의 JSON 핸들러에 구조체째 넘기면 원문이 나옵니다. `MarshalText`가 원문을 내야 JSON 왕복이 되기 때문입니다. `LogValue`는 값이 속성으로 직접 들어갈 때만 적용됩니다.
- `%d`처럼 문자열용이 아닌 서식 동사와, 소문자(비공개) 필드에 담긴 값의 `%v`는 `String()`을 거치지 않고 내부 바이트 배열을 찍습니다. `fmt.Formatter`를 구현하면 막을 수 있지만 1절 1번의 이름 충돌 때문에 넣지 않았습니다.
- 대신 주민·외국인등록번호는 내부에 고정 키로 XOR한 값을 저장합니다(`rrn.go`의 `scramble`). 찍혀도 숫자나 숫자의 ASCII 코드가 보이지 않습니다. `==` 비교와 할당 0은 그대로입니다. 실수로 로그에 남는 것을 막는 장치일 뿐 암호화는 아닙니다.

## 4. 공통 처리

### 4.1 정규화

```go
// s에서 숫자만 뽑아 digits로 돌려준다. max를 넘으면 ErrLength.
func normalize(s string, max int, extra string) (digits, error)
```

- 룬 단위로 한 번 순회합니다.
- `0`~`9`는 그대로, 전각 `０`~`９`(U+FF10~FF19)는 반각으로 바꿔 담습니다.
- `-`, 공백, 탭, `.`은 건너뜁니다. `extra`에 든 문자도 건너뜁니다. 전화번호만 `"()"`를 넘기고, 맨 앞 `+` 하나는 normalize 전에 뗍니다.
- 그 외 문자는 `ErrChars`.

전화번호는 기준 문서 5.5절의 "숫자만 남긴다"를 따르되, 영문자 같은 엉뚱한 문자는 다른 종류와 똑같이 `ErrChars`로 거부합니다. `+`는 맨 앞에서만 허용합니다.

### 4.2 오류 순서

오류는 센티널을 감싸지 않고 그대로 돌려줍니다(할당 없음). 여러 규칙을 어긴 입력은 아래 순서에서 먼저 걸린 것을 돌려줍니다.

1. `ErrChars`
2. `ErrLength` (우편번호 6자리는 `ErrLegacyZip`)
3. `ErrPrefix` (전화 접두와 국번 첫 자리, 주민·외국인 7번째 자리, 사업자번호 구성 범위, 전부 0인 법인번호)
4. `ErrDate`
5. `ErrChecksum`

전부 0인 번호(`000-00-00000`)는 사업자·법인 체크섬을 통과하므로 따로 거부합니다. 폼의 자리 채움 값으로 흔히 들어옵니다. 사업자번호는 python-stdnum과 같이 세무서 코드 101 이상, 구분 코드 00 아님, 일련번호 0000 아님도 확인하며, 전부 0인 번호는 여기서 걸립니다.

### 4.3 마스킹

```go
// s의 형식(하이픈, 공백)은 두고, 숫자 중 from번째(음수면 끝에서)부터 마지막 keepTail개 앞까지를 '*'로 바꾼다.
// 숫자 판정은 unicode.IsNumber: normalize가 받는 것보다 넓게 잡아 어떤 숫자도 새지 않게 한다.
func maskDigits(s string, from, keepTail int) string
```

| 종류 | 가리는 숫자 위치 | 결과 |
|---|---|---|
| RRN, FRN | 8번째부터 끝 | `900101-1******` |
| BRN | 6번째부터 끝 | `120-81-*****` |
| CRN | 7번째부터 끝 | `110111-*******` |
| Phone, Mobile | 가운데 국번 | `010-****-6789` |
| 대표번호, 해석 못 한 전화번호 | 뒤 4자리를 뺀 전부 | `****-1234` |

모든 규칙이 앞에서부터 고정된 위치를 씁니다. 처음에는 사업자·법인번호를 "뒤 n자리"로 가렸는데, 숫자가 더 붙은 입력(`120-81-47521-99`)에서 가릴 창이 밀려 숨겨야 할 숫자가 드러났습니다. 앞 기준이면 긴 입력일수록 더 많이 가립니다.

`Mask`는 검증하지 않고 입력 문자열을 그대로 훑습니다. 자릿수가 틀리거나 다른 문자가 섞여도 패닉하지 않습니다. 전화번호는 `Parse`가 실패하면 국번 위치를 알 수 없어 뒤 4자리만 남깁니다. 대표번호도 같은 규칙을 씁니다. 다르게 두면 `Phone.Mask`와 `Mobile.Mask`의 결과를 합쳐 번호 전체를 알 수 있었습니다.

## 5. 종류별 판정

체크섬 계산은 `internal/checksum`에 둡니다. 입력은 숫자 바이트, 출력은 기대하는 검증 숫자입니다.

| 종류 | 계산 | 확신 정도 |
|---|---|---|
| BRN | 앞 9자리 × `1 3 7 1 3 7 1 3 5`의 합 + `(9번째 자리 × 5) / 10`. 검증 숫자 = `(10 - 합 % 10) % 10` | 전자정부 구현과 일치 (무작위 10만 건) |
| CRN | 앞 12자리 × `1 2` 반복의 합. 검증 숫자 = `(10 - 합 % 10) % 10` | 전자정부 구현과 일치 (무작위 10만 건) |
| RRN | 앞 12자리 × `2 3 4 5 6 7 8 9 2 3 4 5`의 합. 검증 숫자 = `(11 - 합 % 11) % 10` | 전자정부 구현과 일치 (무작위 10만 건) |
| FRN | RRN과 같은 합. 검증 숫자 = `((11 - 합 % 11) % 10 + 2) % 10` | 전자정부 구현과 일치 (무작위 10만 건) |

네 공식 모두 전자정부 `EgovNumberCheckUtil`의 로직을 Go로 옮긴 `internal/checksum/egov_test.go`와 종류마다 무작위 입력 10만 건으로 비교해 일치합니다. 전자정부는 외국인등록번호의 세기를 생년 첫 자리로 정하지만, krid는 주민번호처럼 7번째 자리로 정합니다.

체크섬이 잡지 못하는 한 자리 오류가 있습니다. CRN은 가중치 2인 자리를 5만큼 바꾸면, RRN·FRN은 합의 나머지가 0과 10일 때 검증 숫자가 같습니다. 알고리즘 자체의 성질이라 속성 테스트는 이 경우를 빼고 검사합니다.

### 5.1 주민·외국인 7번째 자리

| 값 | 세기 | 대상 | 받는 규칙 |
|---|---|---|---|
| 1, 2 | 1900 | 내국인 | RRN |
| 3, 4 | 2000 | 내국인 | RRN |
| 9, 0 | 1800 | 내국인 | RRN |
| 5, 6 | 1900 | 외국인 | FRN |
| 7, 8 | 2000 | 외국인 | FRN |

홀수는 남성, 짝수는 여성입니다(0은 여성). 날짜는 세기를 붙인 뒤 월별 일수와 윤년으로 확인합니다. 미래 날짜는 거부하지 않습니다. 시계에 의존하면 테스트와 판정이 흔들립니다.

전자정부 구현의 외국인등록번호 추가 조건(8~9번째 자리 짝수, 12번째 자리 6~9)은 넣지 않습니다. 2020년 10월 이후 발급분에는 맞지 않을 수 있고, 기준 문서의 "불확실하면 느슨하게" 원칙을 따릅니다.

### 5.2 전화번호

판정 순서:

1. 앞 공백·탭을 지우고 맨 앞 `+` 하나를 뗀 뒤 `normalize(s, 14, "()")`.
2. 숫자가 `82`로 시작하면 떼어냅니다. 남은 숫자가 `0`으로 시작하지 않으면 `0`을 붙입니다(`+82 10…`과 `+82 010…` 둘 다 받음). 국내 번호는 `0`이나 `1`로 시작하므로 `82` 접두와 헷갈리지 않습니다. 배열 뒤에 남은 바이트는 지워 `==` 비교가 맞게 합니다.
3. 숫자가 0개이거나 12자리를 넘으면 `ErrLength`.
4. 입력이 `+`로 시작했는데 `82`가 아니면 `ErrPrefix`.
5. `phone_table.go`의 표에서 접두로 찾습니다. 없으면 `ErrPrefix`, 자릿수가 범위 밖이면 `ErrLength`.
6. 010, 070, 지역번호는 접두 다음 자리(국번 첫 자리)가 2–9여야 합니다. 아니면 `ErrPrefix`. 050, 080은 세칙 제7조④가 0과 1을 허용하므로 보지 않습니다.
7. 구 식별번호(011, 016–019)는 `AllowLegacy()`일 때만 받습니다. 2021년 2G 종료로 모두 없어졌기 때문입니다. `Phone`도 같습니다. 저장 데이터를 읽는 `UnmarshalText`만 허용합니다.
8. `Mobile`은 종류가 휴대전화가 아니면 `ErrPrefix`.

대역표는 과기정통부 「전기통신번호관리세칙」(고시 제2021-93호)과 대조했습니다: 지역번호 목록(제7조③), `010-ABYY-YYYY`·`070-ABYY-YYYY`의 A=2–9(제20조④⑤), 대표번호 15YY·16YY·18YY(제11조). 050·080의 전체 자릿수는 세칙에 없어 관행을 따릅니다.

```go
var phoneTable = []struct {
    prefix   string
    kind     PhoneKind
    min, max uint8
    split    uint8 // Format의 첫 묶음 자릿수
    exch     bool  // 국번 첫 자리 2–9 확인
}{
    {"010", PhoneMobile, 11, 11, 3, true},
    {"011", PhoneLegacyMobile, 10, 11, 3, false}, // 016, 017, 018, 019 같음
    {"02", PhoneLandline, 9, 10, 2, true},
    {"031", PhoneLandline, 10, 11, 3, true},      // 032, 033, 041~044, 051~055, 061~064 같음
    {"070", PhoneVoIP, 11, 11, 3, true},
    {"050", PhoneVirtual, 11, 12, 4, false},
    {"080", PhoneTollFree, 10, 11, 3, false},
    {"15", PhoneRepresentative, 8, 8, 4, false},  // 16, 18 같음
}
```

`Format()`의 끊는 자리:

| 종류 | 규칙 | 예 |
|---|---|---|
| 대표번호 | 4-4 | `1588-1234` |
| 050x | 4-(나머지)-4 | `0507-1234-5678` |
| 그 외 | 접두-(나머지)-4 | `02-312-4567`, `010-2345-6789` |

### 5.3 우편번호

숫자 5자리면 통과, 6자리면 `ErrLegacyZip`, 나머지는 `ErrLength`. `Format()`은 `String()`과 같습니다.

## 6. validator 연동 (`kridpg`)

```go
package kridpg

func Register(v *validator.Validate) error
func RegisterTranslations(v *validator.Validate, t ut.Translator) error
```

| 태그 | 규칙 |
|---|---|
| `kr_brn` | `krid.BRN` |
| `kr_crn` | `krid.CRN` |
| `kr_rrn`, `kr_rrn_strict` | `krid.RRN`, `krid.RRN.Strict()` |
| `kr_frn`, `kr_frn_strict` | `krid.FRN`, `krid.FRN.Strict()` |
| `kr_mobile` | `krid.Mobile` |
| `kr_phone` | `krid.Phone` |
| `kr_zip` | `krid.Zip` |

- 구현은 `map[string]func(string) bool` 하나를 돌며 `RegisterValidation`을 부르는 것이 전부입니다.
- 필드가 문자열이 아니면 `false`.
- 빈 문자열은 `false`입니다. 선택 항목은 validator의 관례대로 `omitempty,kr_brn`으로 씁니다.
- 한국어 메시지는 validator가 이미 의존하는 `universal-translator`를 씁니다. 새 의존성은 없습니다. 태그마다 문장 하나씩입니다("{0}은(는) 올바른 사업자등록번호가 아닙니다").

## 7. `kridtest`

```go
package kridtest

func BRN(r *rand.Rand) string
func CRN(r *rand.Rand) string
func RRN(r *rand.Rand) string    // 체크섬까지 맞음. Strict 통과
func FRN(r *rand.Rand) string
func Mobile(r *rand.Rand) string // 010 + 8자리
```

`*rand.Rand`를 받아 테스트가 시드로 재현되게 합니다. 무작위 자리를 채우고 `internal/checksum`으로 마지막 자리를 붙입니다. 패키지 문서 첫 줄에 "테스트 픽스처용이며 생성된 번호는 실존 여부와 무관"이라고 적습니다.

## 8. 테스트

| 파일 | 내용 |
|---|---|
| `krid_test.go` | 유효·무효 벡터 테이블. 행마다 어떤 규칙을 시험하는지와 기대 오류 |
| `prop_test.go` (`package krid_test`) | `kridtest` 번호는 항상 `Valid`. 체크섬 종류는 한 자리를 바꾸면 무효. 알고리즘이 못 잡는 경우는 제외(CRN ±5, RRN·FRN 제외) |
| `fuzz_test.go` | `FuzzParse`, `FuzzMask`: 어떤 입력에도 패닉하지 않음. `Mask` 결과에 가려야 할 위치의 숫자가 남지 않음 |
| `prop_test.go` (`TestValidAllocs`) | `testing.AllocsPerRun`으로 종류마다 `Valid`의 할당이 0 |
| `internal/checksum/egov_test.go` | 전자정부 로직을 Go로 옮겨 종류마다 무작위 입력 10만 건으로 체크섬 비교 |
| `leak_test.go` | 민감 타입을 `%v`, `%s`, `%q`, `%#v`, `slog` 텍스트·JSON 핸들러로 찍은 결과에 원문 뒷자리가 없음 |
| `kridpg/register_test.go` | 태그별 통과·실패 한 건씩, 비문자열 필드, 한국어 메시지 |

손으로 계산해 둔 시작 벡터:

| 종류 | 값 | 기대 |
|---|---|---|
| BRN | `124-81-00998`, `220-81-62517`, `120-81-47521` (공개된 법인 번호) | 유효 |
| BRN | `120-81-47520` | `ErrChecksum` |
| CRN | `130111-0006246` (공개된 법인 번호) | 유효 |
| RRN | `900101-1234567` | 기본 유효, Strict는 `ErrChecksum` |
| RRN | `900101-3234563` | Strict 유효 (2090년생이라 실존할 수 없음) |
| RRN | `900230-1234567` | `ErrDate` |
| RRN | `900101-5234567` | `ErrPrefix` (외국인 자리) |
| FRN | `900101-7234566` | Strict 유효 (2090년생이라 실존할 수 없음) |

주민·외국인 벡터는 만들어 낸 번호입니다. 사업자·법인 벡터는 공시된 번호라 저장소에 넣어도 됩니다.

교차 검증은 `internal/checksum/egov_test.go`에 있습니다. 전자정부 로직을 Go로 옮겨 종류마다 무작위 입력 10만 건으로 비교하며, 회귀 테스트로 남깁니다.

CI는 GitHub Actions 한 파일로 두 모듈에서 `go vet ./...`, `go test -race -cover ./...`, `govulncheck`, `gofmt` 검사를 돌립니다. 퍼징은 CI에서 시드 코퍼스만 실행합니다.

## 9. 구현 순서

| 순서 | 작업 | 끝났다는 기준 |
|---|---|---|
| 0 | pkg.go.dev에서 `korea`, `korean`, `kr`, `brn`, `rrn` 재검색 (기준 문서 0절) | 같은 범위의 패키지가 없음을 확인 |
| 1 | `errors.go`, `digits.go`와 테스트 | 정규화·마스킹 벡터 통과, 퍼징 통과 |
| 2 | `internal/checksum`, `brn.go`, `crn.go` | 공개 번호 벡터 통과 |
| 3 | `rrn.go` (주민 + 외국인) | 날짜·7번째 자리·Strict 벡터 통과, `leak_test.go` 통과 |
| 4 | `phone.go`, `phone_table.go`, `zip.go` | 대역표의 행마다 최소·최대 자릿수 벡터 통과 |
| 5 | `kridtest`, 속성 테스트, 할당 테스트 | 커버리지 95% 이상 |
| 6 | `kridpg` 모듈 | 태그 9개 등록, 한국어 메시지 |
| 7 | README (흔한 구현의 버그 사례, 3.4절의 한계, 개인정보 고지), CI, `v0.1.0` 태그 | - |

1~4가 첫째 날, 5~7이 둘째 날 분량입니다.

## 10. 코드 전에 확인할 것

> 2026-11-29 구현 후 확인 결과: FRN 공식은 전자정부 소스와 일치(10만 건 비교). 주민번호 개편은 2020년 10월 시행, 신규·변경 번호 대상으로 확인(외국인 적용 여부는 미확인). 전화 대역표는 「전기통신번호관리세칙」(고시 제2021-93호)과 대조함(050·080 전체 자릿수 제외). 사업자 구분 코드표는 미확인. 경쟁 재검색에서 Go로 한곳에 모은 패키지는 여전히 없음(`beautiful-store/validate-registration-number`는 주민·외국인만). 사업자등록번호에 python-stdnum의 구성 범위 확인을 추가함. 자세한 것은 README의 "출처와 한계".

기준 문서가 "출처 확인 후"로 미뤄 둔 항목 중 v0.1을 막는 것만 추렸습니다. 아래는 이 설계에서도 확인하지 못했습니다.

| 항목 | 틀렸을 때의 영향 | 확인할 곳 |
|---|---|---|
| FRN 체크섬 공식 | `FRN.Strict()`가 정상 번호를 거부. 기본 모드는 영향 없음 | 전자정부 `EgovNumberCheckUtil` 소스 |
| 2020년 10월 주민번호 개편의 시행일과 범위 (외국인등록번호 포함 여부) | 문서와 README의 설명이 틀림. 코드는 이미 느슨한 쪽이 기본이라 영향 없음 | 행정안전부 보도자료 |
| 사업자번호 구분 코드표 | `Kind()`가 틀린 종류를 돌려줌. 검증 결과는 영향 없음 | 국세청 자료 |
| 전화 대역표 (050x 자릿수, 대표번호 대역, 구 식별번호의 현재 상태) | 정상 번호를 거부하거나 없는 대역을 통과 | 과기정통부 전기통신번호관리세칙 |
| 주민번호 처리 근거 조문 | README 고지 문구 | 개인정보 보호법 제24조의2 원문 |

세 번째까지는 틀려도 기본 모드의 판정이 바뀌지 않도록 설계했습니다. 실제 사용자를 막을 수 있는 것은 전화 대역표 하나입니다.

## 11. 구현 중 바뀐 것

| 항목 | 처음 설계 | 구현 | 이유 |
|---|---|---|---|
| Go 하한 | 1.21 | 1.22 | `math/rand/v2` |
| 하위 모듈 연결 | `go.work` | `replace ../` | 공개 전 모듈을 workspace 모드가 원격에서 찾음 |
| `digits` 배열 | 13바이트 | 16바이트 | 전화번호 +82 입력 |
| 사업자번호 | 체크섬 + 전부 0 거부 | 체크섬 + 구성 범위 | python-stdnum과 맞춤 |
| 전화번호 | 접두와 자릿수 | 국번 첫 자리 2–9 추가 | 세칙 제7조②, 제20조④⑤ |
| 사업자·법인 마스크 | 뒤 n자리 | 앞 n자리만 남김 | 긴 입력에서 숨긴 자리가 드러남 |
| 대표번호 마스크 | 뒤 4자리 가림 | 뒤 4자리만 남김 | 규칙별 마스크를 합치면 번호 전체가 드러남 |
| 주민·외국인 저장값 | 원문 | XOR로 뒤섞음 | 비공개 필드 출력 시 원문 노출 |
| 마스크 숫자 판정 | ASCII, 전각 | 모든 유니코드 숫자형 문자 (`unicode.IsNumber`) | 다른 문자 체계의 숫자가 그대로 보임 |
| 속성 테스트 | 한 자리 바꾸면 항상 무효 | CRN ±5, RRN·FRN 제외 | 체크섬 알고리즘이 원래 못 잡음 |
| 전자정부 교차 검증 | Java 실행 비교 | Go로 옮긴 로직과 비교 | Java 없이 CI에서 돌고, 저장소에 회귀 테스트로 남음 |
| `UnmarshalText` | 타입마다 작성 | 제네릭 함수 하나 | 같은 코드 6벌 |
| 하위 모듈 이름 | `playground` (패키지 `kridpg`) | `kridpg` | 가져오는 경로와 패키지 이름을 맞춤 |
