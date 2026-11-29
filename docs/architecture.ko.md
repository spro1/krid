# krid 아키텍처

[English](architecture.md) | **한국어**

krid가 어떻게 짜여 있는지, 왜 그렇게 짰는지를 적습니다. 사용법은 [README](../README.ko.md), 결정의 배경은 [설계 문서](krid-design.ko.md)와 [구현 설계](krid-impl.ko.md)에 있습니다.

## 1. 원칙

| 원칙 | 코드에 드러나는 곳 |
|---|---|
| 본체는 표준 라이브러리만 쓴다 | `go.mod`에 `require`가 없음. 외부 의존성은 `kridpg` 하위 모듈에만 |
| 네트워크를 쓰지 않는다 | 형식만 판정. 실존 확인은 하지 않음 |
| 불확실하면 느슨하게 | 주민·외국인번호 체크섬은 기본으로 보지 않음(`Strict()`로만) |
| 실수로 새지 않게 | 주민·외국인번호는 출력 경로마다 마스킹, 내부 저장값도 뒤섞음 |
| 검증 경로는 할당 0 | 고정 크기 배열, 감싸지 않은 센티널 오류 |
| 규칙마다 출처 | README "출처와 한계" 표, 전자정부 교차 검증 테스트 |

## 2. 모듈과 패키지

```mermaid
flowchart LR
    subgraph core["module github.com/spro1/krid (표준 라이브러리만)"]
        krid["krid<br/>규칙 값, 번호 타입, 정규화, 마스킹"]
        checksum["internal/checksum<br/>검증 숫자 계산 4종"]
        kridtest["kridtest<br/>가짜 번호 생성기"]
    end
    subgraph pg["module github.com/spro1/krid/kridpg"]
        kridpg["kridpg<br/>validator 태그, 한국어 메시지"]
    end
    validator["go-playground/validator/v10"]
    krid --> checksum
    kridtest --> checksum
    kridpg --> krid
    kridpg --> validator
```

- `internal/checksum`은 `krid`와 `kridtest`가 함께 씁니다. 생성기와 검증기가 같은 공식을 쓰므로 둘이 어긋날 수 없습니다. `internal`이라 바깥에서는 가져다 쓸 수 없습니다.
- `kridpg`를 별도 모듈로 둔 이유: 본체를 쓰는 사람이 validator와 그 의존성(`golang.org/x/crypto` 등)을 받지 않게 하려는 것입니다.

## 3. 파일 지도

| 파일 | 역할 |
|---|---|
| `errors.go` | 패키지 문서, 센티널 오류 6개와 우선순위 |
| `digits.go` | `digits` 값 타입, `normalize`, `parseFixed`, `maskDigits`, `unmarshalText` |
| `brn.go` | 사업자등록번호: `BRNRule`, `BizNo`, `BizKind` |
| `crn.go` | 법인등록번호: `CRNRule`, `CorpNo` |
| `rrn.go` | 주민·외국인등록번호: `RRNRule`, `FRNRule`, `ResidentNo`, `ForeignNo`, 공통 `idNo`, 뒤섞기 |
| `phone.go` | 전화번호 판정: `PhoneRule`, `PhoneNo` |
| `phone_table.go` | 번호 대역 데이터: `PhoneKind`, `phoneTable` |
| `zip.go` | 우편번호: `ZipRule`, `ZipCode` |
| `internal/checksum/checksum.go` | BRN, CRN, RRN, FRN 검증 숫자 |
| `kridtest/kridtest.go` | 체크섬이 맞는 가짜 번호 생성 |
| `kridpg/register.go`, `translate.go` | 태그 9개 등록, 한국어 메시지 |

## 4. 핵심 타입

번호 종류마다 **규칙 값**과 **번호 타입**이 짝을 이룹니다.

```go
var BRN BRNRule                          // 규칙 값: 상태 없음, 패키지 변수로 노출
func (BRNRule) Parse(s string) (BizNo, error)
func (BRNRule) Valid(s string) bool
func (BRNRule) Mask(s string) string

type BizNo struct{ d digits }            // 번호 타입: 검증을 통과한 값만 담음
func (BizNo) String() string             // 정규형
func (BizNo) Format() string             // 하이픈 형식
```

- 규칙 값이 옵션을 가지면 메서드가 새 값을 돌려줍니다: `RRN.Strict()`, `Phone.AllowLegacy()`. 규칙 값은 불변이라 여러 고루틴에서 같이 써도 안전합니다.
- 번호 타입의 제로값은 "빈 번호"이고 `IsZero()`로 확인합니다. `Parse`가 실패하면 항상 제로값을 돌려줍니다.
- 모든 번호 타입은 `encoding.TextMarshaler`/`TextUnmarshaler`를 구현해 JSON 필드로 바로 쓸 수 있습니다. 빈 문자열은 제로값이 됩니다.

### 4.1 `digits`: 할당 없는 값 표현

```go
type digits struct {
    b [16]byte // ASCII 숫자. 전화번호가 +82 포함 14자리까지 들어오므로 16
    n uint8    // 쓰는 길이
}
```

- 배열이라 `Parse`가 힙 할당 없이 끝납니다(`TestValidAllocs`가 고정).
- 값 타입이라 `==` 비교와 맵 키 사용이 됩니다. 이를 위해 `n` 뒤의 바이트는 항상 0으로 둡니다(전화번호 `82` 제거 뒤 `clear`).

## 5. 처리 흐름

### 5.1 `Parse` 공통 파이프라인

```mermaid
flowchart TD
    in["입력 문자열"] --> norm["normalize<br/>숫자만 남김, 전각→반각<br/>- 공백 . 은 건너뜀"]
    norm -->|그 외 문자| eChars[ErrChars]
    norm --> len{자릿수}
    len -->|틀림| eLen["ErrLength<br/>(우편번호 6자리는 ErrLegacyZip)"]
    len --> prefix{"접두·구분 자리<br/>구성 범위"}
    prefix -->|틀림| ePrefix[ErrPrefix]
    prefix --> date{"생년월일<br/>(주민·외국인)"}
    date -->|틀림| eDate[ErrDate]
    date --> sum{"체크섬<br/>(BRN, CRN, Strict)"}
    sum -->|틀림| eSum[ErrChecksum]
    sum --> ok["번호 타입 값"]
```

이 순서가 곧 오류 우선순위입니다. 여러 규칙을 어긴 입력은 먼저 걸린 오류 하나를 돌려줍니다. 오류는 감싸지 않은 센티널이라 `errors.Is`와 `==` 둘 다 됩니다. 폼에서 "자릿수가 틀렸습니다"와 "번호를 다시 확인해 주세요"를 나눠 보여 주려는 설계입니다.

`normalize`는 자릿수 한도를 넘어도 끝까지 훑습니다. 뒤쪽에 잘못된 문자가 있으면 `ErrLength`보다 `ErrChars`가 먼저이기 때문입니다.

### 5.2 전화번호

```mermaid
flowchart TD
    in[입력] --> plus["앞 공백 제거, 맨 앞 + 기억"]
    plus --> norm["normalize (괄호도 건너뜀)"]
    norm --> cc{"82로 시작?"}
    cc -->|예| strip["82 제거<br/>0으로 시작 안 하면 0 붙임"]
    cc -->|아니오| lenchk
    strip --> lenchk{"1–12자리?"}
    lenchk -->|아니오| eLen[ErrLength]
    lenchk --> pluschk{"+로 시작했는데 82 아님?"}
    pluschk -->|예| ePrefix1[ErrPrefix]
    pluschk --> table["phoneTable에서 접두 찾기"]
    table -->|없음| ePrefix2[ErrPrefix]
    table --> range{"종류별 자릿수 범위"}
    range -->|밖| eLen2[ErrLength]
    range --> exch{"010·070·지역번호:<br/>국번 첫 자리 2–9"}
    exch -->|아님| ePrefix3[ErrPrefix]
    exch --> legacy{"01X면 AllowLegacy?<br/>Mobile이면 휴대전화?"}
    legacy -->|아님| ePrefix4[ErrPrefix]
    legacy --> ok[PhoneNo]
```

번호 대역은 `phone_table.go`의 표 하나에 모여 있습니다. 행마다 접두, 종류, 최소·최대 자릿수, `Format`의 첫 묶음 길이, 국번 첫 자리 확인 여부가 들어 있습니다. 번호 체계가 바뀌면 이 표만 고치고 CHANGELOG에 적습니다.

### 5.3 주민·외국인등록번호

두 종류는 구조가 같아 `idNo` 하나를 임베드해 공유합니다. 7번째 자리가 세기와 내·외국인을 정하고, 규칙(RRN/FRN)과 맞지 않으면 `ErrPrefix`입니다.

| 7번째 자리 | 세기 | 대상 |
|---|---|---|
| 9, 0 | 1800 | 내국인 |
| 1, 2 | 1900 | 내국인 |
| 3, 4 | 2000 | 내국인 |
| 5, 6 | 1900 | 외국인 |
| 7, 8 | 2000 | 외국인 |

미래 생년월일은 거부하지 않습니다. 시계에 따라 판정이 바뀌면 테스트와 운영 결과가 흔들리기 때문입니다.

## 6. 마스킹과 개인정보

### 6.1 `Mask`

모든 `Mask`는 `maskDigits(s, from, keepTail)` 하나로 구현합니다. 입력 문자열을 검증하지 않고 그대로 훑으면서, 숫자만 `*`로 바꾸고 하이픈이나 공백 같은 형식은 둡니다.

| 규칙 | 남기는 것 | 예 |
|---|---|---|
| RRN, FRN | 앞 7자리 | `900101-1******` |
| BRN | 앞 5자리 | `120-81-*****` |
| CRN | 앞 6자리 | `110111-*******` |
| Phone, Mobile | 접두와 뒤 4자리 | `010-****-6789` |
| 대표번호, 해석 못 한 전화번호 | 뒤 4자리 | `****-1234` |

설계 규칙 세 가지:

1. **앞에서부터 고정된 위치.** 숫자가 더 붙은 입력은 더 많이 가립니다. "뒤 n자리를 가린다"고 하면 긴 입력에서 가릴 자리가 밀려 숨긴 숫자가 드러납니다.
2. **모든 유니코드 숫자형 문자를 가린다** (`unicode.IsNumber`: 다른 문자 체계의 숫자, 위첨자, 원 숫자). `normalize`가 받는 것(ASCII, 전각)보다 넓게 잡습니다. 거부될 입력이라도 마스크 결과에 숫자가 남지 않게 하려는 것입니다.
3. **같은 번호에 대한 마스크는 합쳐도 원문이 되지 않는다.** 대표번호를 해석 못 한 입력과 같은 규칙(뒤 4자리)으로 가리는 이유입니다.

`FuzzMask`가 이 성질들을 무작위 입력으로 확인합니다.

### 6.2 민감 타입의 출력 경로

`ResidentNo`, `ForeignNo`는 사람이 실수로 로그에 남길 수 있는 경로를 하나씩 막습니다.

| 경로 | 처리 |
|---|---|
| `String()`, `%v`, `%s`, `%q`, `%x` | `String()`이 마스킹된 값 |
| `%#v` | `GoString()`이 마스킹된 값 |
| `slog` 속성 | `LogValue()`가 마스킹된 값 |
| 비공개 필드의 `%v`, `%d` | `fmt`가 메서드를 우회해 내부 바이트를 찍음. 저장값을 고정 키로 XOR해 숫자가 보이지 않게 함 |
| 원문이 필요할 때 | `Reveal()`, `Format()`을 명시적으로 부름 |
| JSON | `MarshalText`가 원문. 왕복을 위해 남긴 알려진 노출 경로 |

XOR 뒤섞기는 자기 자신이 역함수이고 결정적이라 `==` 비교가 그대로 됩니다. 키가 코드에 있으므로 암호화가 아니라 우발적 노출을 막는 장치입니다.

`leak_test.go`가 위 경로마다 원문 숫자와 그 ASCII 코드가 나오지 않음을 확인합니다.

## 7. 체크섬과 출처 검증

`internal/checksum`의 함수는 ASCII 숫자 바이트를 받아 기대하는 검증 숫자를 돌려줍니다.

| 종류 | 공식 |
|---|---|
| BRN | 앞 9자리 × `1 3 7 1 3 7 1 3 5`의 합 + ⌊9번째 × 5 / 10⌋, `(10 − 합 mod 10) mod 10` |
| CRN | 앞 12자리 × `1 2` 반복의 합, `(10 − 합 mod 10) mod 10` |
| RRN | 앞 12자리 × `2 3 4 5 6 7 8 9 2 3 4 5`의 합, `(11 − 합 mod 11) mod 10` |
| FRN | RRN 값에 2를 더해 mod 10 |

`egov_test.go`에 전자정부 표준프레임워크 `EgovNumberCheckUtil`의 계산부를 원본에 가깝게 옮겨 두고, 종류마다 무작위 입력 10만 건으로 결과가 같은지 확인합니다. 원본이 바뀌면 이 테스트를 갱신해 다시 대조합니다.

## 8. validator 연동

`kridpg.Register`는 태그 이름과 `Valid` 함수를 짝지은 표를 돌며 `RegisterValidation`을 부릅니다. 규칙 판정은 전부 본체에 있고 이 모듈은 연결만 합니다.

- 문자열이 아닌 필드는 실패입니다.
- 빈 문자열도 실패입니다. 선택 항목은 `omitempty,kr_brn`처럼 씁니다.
- `RegisterTranslations`는 validator가 이미 쓰는 universal-translator로 한국어 메시지를 붙입니다. 새 의존성은 없습니다.

## 9. 테스트 전략

| 층 | 파일 | 확인하는 것 |
|---|---|---|
| 규칙 벡터 | `krid_test.go` | 종류별 유효·무효 입력과 기대 오류. 행마다 무엇을 시험하는지 주석 |
| 교차 검증 | `internal/checksum/egov_test.go` | 전자정부 구현과 체크섬 일치 |
| 속성 | `prop_test.go` | `kridtest` 번호는 항상 유효. 한 자리를 바꾸면 무효(알고리즘이 못 잡는 경우 제외) |
| 할당 | `prop_test.go` | 종류마다 `Valid` 할당 0 |
| 유출 | `leak_test.go` | 민감 타입의 모든 출력 경로에 원문 없음 |
| 퍼징 | `fuzz_test.go` | `Parse`는 패닉 없음, 전화번호는 정규형을 다시 파싱하면 같은 값. `Mask`는 남기는 숫자 수 상한 |
| 연동 | `kridpg/register_test.go` | 태그별 통과·실패, 비문자열 필드, 한국어 메시지 |

테스트에 쓰는 주민·외국인번호는 모두 만들어 낸 것입니다. 체크섬까지 맞는 번호는 2090년생(7번째 자리 3, 7)으로 만들어 실존할 수 없게 했습니다.

CI(`.github/workflows/test.yml`)는 두 모듈에서 `go vet`, `go test -race -cover`, `govulncheck`, `gofmt` 검사를 돌립니다.

## 10. 새 번호 종류를 넣는 법

1. `<종류>.go`에 규칙 타입, 패키지 변수, 번호 타입을 만듭니다. 기존 `crn.go`가 가장 짧은 본보기입니다.
2. `Parse`는 `parseFixed`나 `normalize`로 시작하고, 5.1의 오류 순서를 따릅니다.
3. `Valid`는 `Parse`를 부르는 한 줄, `UnmarshalText`는 `unmarshalText` 한 줄입니다.
4. 민감 정보라면 `idNo`처럼 마스킹된 `String`, `GoString`, `LogValue`와 뒤섞인 저장을 둡니다.
5. 체크섬이 있으면 `internal/checksum`에 넣고 출처 구현과 비교하는 테스트를 붙입니다.
6. `krid_test.go`에 벡터, `TestValidAllocs`와 `FuzzParse`에 한 줄씩, `kridpg`에 태그와 메시지를 추가합니다.
7. README 두 벌의 지원 범위와 출처 표, CHANGELOG를 갱신합니다.
