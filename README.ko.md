<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
  <img src="docs/assets/logo-light.svg" alt="krid" width="360">
</picture>

**한국 식별번호와 연락처를 검증, 정규화, 마스킹하는 Go 패키지**

사업자·법인·주민·외국인등록번호 · 전화번호 · 우편번호

[![Go Reference](https://pkg.go.dev/badge/github.com/spro1/krid.svg)](https://pkg.go.dev/github.com/spro1/krid)
[![test](https://github.com/spro1/krid/actions/workflows/test.yml/badge.svg)](https://github.com/spro1/krid/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/spro1/krid)](https://goreportcard.com/report/github.com/spro1/krid)
[![Version](https://img.shields.io/github/v/tag/spro1/krid?sort=semver&filter=v*&label=version)](https://github.com/spro1/krid/tags)
[![Go version](https://img.shields.io/github/go-mod/go-version/spro1/krid)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[**소개 페이지와 번호 검사기**](https://spro1.github.io/krid/) · [API 문서](https://pkg.go.dev/github.com/spro1/krid) · [아키텍처](docs/architecture.ko.md) · [English](README.md)

</div>

---

```go
krid.BRN.Valid("120-81-47521")          // true
krid.Mobile.Parse("+82 10 2345 6789")   // 010-2345-6789, +821023456789
krid.RRN.Mask("900101-1234567")         // "900101-1******"
```

## 목차

- [왜 krid인가](#왜-krid인가)
- [기능](#기능)
- [설치](#설치)
- [빠른 시작](#빠른-시작)
- [지원 번호](#지원-번호)
- [오류](#오류)
- [마스킹과 개인정보](#마스킹과-개인정보)
- [validator 태그](#validator-태그)
- [테스트용 번호](#테스트용-번호)
- [성능](#성능)
- [출처와 한계](#출처와-한계)
- [기여하기](#기여하기)
- [라이선스](#라이선스)

## 왜 krid인가

한국 서비스의 Go 백엔드는 가입, 정산, 세금계산서 기능을 만들 때마다 블로그의 체크섬 코드를 `util` 패키지에 복사합니다. 그런 코드에는 같은 버그가 반복됩니다.

- **정상 사용자를 막습니다.** 2020년 10월 이후 발급된 주민등록번호는 뒷자리가 임의번호라 예전 체크섬을 통과하지 못할 수 있는데, 대부분 체크섬을 강제합니다.
- **자리 채움 값을 통과시킵니다.** `000-00-00000`은 사업자·법인번호 체크섬을 통과합니다.
- **계산 단계를 빠뜨립니다.** 사업자등록번호에서 9번째 자리 × 5의 십의 자리를 한 번 더 더하는 단계를 빠뜨린 구현이 많습니다.
- **로그에 원문이 남습니다.** 마스킹 함수가 없어서입니다.

krid는 이것을 의존성 없는 패키지 하나에 모으고, 규칙마다 출처와 테스트 벡터를 둡니다.

## 기능

- **모든 번호에 같은 모양의 API:** 규칙 값에는 `Valid`, `Parse`, `Mask`, 파싱 결과에는 `String`, `Format`, JSON.
- **정규화:** 하이픈, 공백, 점, 전각 숫자(`１２０`), `+82` 국가번호를 받습니다.
- **원인을 구분하는 오류:** 우선순위가 정해진 센티널 오류 6개. 폼에서 "자릿수가 틀렸습니다"와 "번호를 다시 확인해 주세요"를 나눠 보여 줄 수 있습니다.
- **로그에는 기본으로 마스킹:** 주민·외국인등록번호는 `String`, `fmt`, `slog`에서 마스킹된 값이 나옵니다.
- **의존성 0, 할당 0:** 본체는 표준 라이브러리만 쓰고, `Valid`는 메모리를 할당하지 않습니다.
- **교차 검증:** 체크섬은 전자정부 구현과 종류마다 무작위 입력 10만 건으로 일치를 확인했고, 전화 대역표는 공식 번호 체계 고시와 대조했습니다.
- **validator 연동:** [go-playground/validator](https://github.com/go-playground/validator)용 태그 9개와 한국어 메시지.

## 설치

```sh
go get github.com/spro1/krid@latest
go get github.com/spro1/krid/kridpg@latest  # 선택: validator 태그
```

본체는 Go 1.22 이상, `kridpg`는 validator v10.30.6을 따라 Go 1.26 이상이 필요합니다.

## 빠른 시작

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
	fmt.Println(n.Kind())   // 영리법인 본점

	p, _ := krid.Mobile.Parse("+82 10 2345 6789")
	fmt.Println(p.Format()) // 010-2345-6789
	e164, _ := p.E164()
	fmt.Println(e164)       // +821023456789

	r, _ := krid.RRN.Parse("900101-1234567")
	fmt.Println(r)                            // 9001011****** (마스킹됨)
	fmt.Println(r.Birth().Year(), r.Female()) // 1990 false
	_ = r.Reveal()                            // 원문은 명시적으로 부를 때만

	_, err = krid.Zip.Parse("135-080")
	fmt.Println(errors.Is(err, krid.ErrLegacyZip)) // true: 구 6자리 우편번호
}
```

## 지원 번호

| 번호 | 규칙 | 태그 | 확인하는 것 |
|---|---|---|---|
| 사업자등록번호 | `BRN` | `kr_brn` | 10자리, 구성 범위, 체크섬 |
| 법인등록번호 | `CRN` | `kr_crn` | 13자리, 체크섬 |
| 주민등록번호 | `RRN`, `RRN.Strict()` | `kr_rrn`, `kr_rrn_strict` | 13자리, 생년월일, 7번째 자리. Strict는 체크섬까지 |
| 외국인등록번호 | `FRN`, `FRN.Strict()` | `kr_frn`, `kr_frn_strict` | 위와 같음 |
| 휴대전화 | `Mobile` | `kr_mobile` | 010-ABYY-YYYY (A = 2–9). 구 01X는 `AllowLegacy()` |
| 전화번호 | `Phone` | `kr_phone` | 휴대전화, 지역번호 17개, 070, 050x, 080, 15xx·16xx·18xx |
| 우편번호 | `Zip` | `kr_zip` | 5자리. 구 6자리는 `ErrLegacyZip` |

형식이 맞다는 것은 실제로 발급된 번호라는 뜻이 아닙니다. krid는 실존 여부를 확인하지 않고 네트워크를 쓰지 않습니다.

## 오류

`Parse`는 감싸지 않은 센티널 오류 6개 중 하나를 돌려줍니다. 여러 규칙을 어긴 입력은 아래 순서에서 먼저 걸린 것을 돌려줍니다.

| 오류 | 뜻 |
|---|---|
| `ErrChars` | 숫자, 하이픈, 공백, 점 외의 문자 |
| `ErrLength` | 자릿수가 맞지 않음 |
| `ErrLegacyZip` | 구 6자리 우편번호 |
| `ErrPrefix` | 접두, 구분 자리, 구성 범위가 맞지 않음 |
| `ErrDate` | 생년월일이 실제 날짜가 아님 |
| `ErrChecksum` | 검증 숫자가 맞지 않음 |

```go
switch _, err := krid.BRN.Parse(input); {
case errors.Is(err, krid.ErrLength):
	return "사업자등록번호는 10자리입니다"
case err != nil:
	return "사업자등록번호를 다시 확인해 주세요"
}
```

## 마스킹과 개인정보

모든 규칙에는 패닉하지 않고 검증도 하지 않는 `Mask`가 있습니다. 앞에서부터 정해진 자리 수만 남기므로 숫자가 더 붙은 입력은 더 많이 가려지고, 모든 유니코드 숫자형 문자를 가립니다.

| 규칙 | 예 |
|---|---|
| `RRN.Mask`, `FRN.Mask` | `900101-1******` |
| `BRN.Mask` | `120-81-*****` |
| `CRN.Mask` | `110111-*******` |
| `Phone.Mask` | `010-****-6789`, 대표번호는 `****-1234` |

`ResidentNo`와 `ForeignNo`는 `String()`, `%v`, `%s`, `%q`, `%#v`, `%x`, `slog` 속성에서 마스킹된 값을 냅니다. 내부에 XOR로 뒤섞어 저장하므로 비공개 필드를 리플렉션으로 찍어도 숫자가 보이지 않습니다. 원문이 필요하면 `Reveal()`이나 `Format()`을 부릅니다.

마스킹이 막지 **못하는** 것:

- `MarshalText`는 JSON 왕복을 위해 원문을 냅니다. 이를 거치는 인코딩은 원문을 찍습니다: 번호를 담은 구조체의 `json.Marshal`·`xml.Marshal`, 그런 구조체를 받은 `slog` JSON 핸들러, 외부 JSON 로거.
- 뒤섞기는 실수로 로그에 남는 것을 막는 장치일 뿐 암호화가 아닙니다.

> [!IMPORTANT]
> 주민등록번호는 개인정보 보호법상 법령에 근거가 있을 때만 처리할 수 있습니다. 검증기가 있다는 것이 수집해도 된다는 뜻은 아닙니다. krid는 값을 저장하거나 전송하지 않습니다.

## validator 태그

```go
import (
	"github.com/go-playground/validator/v10"
	"github.com/spro1/krid/kridpg"
)

v := validator.New()
kridpg.Register(v)
kridpg.RegisterTranslations(v, koTranslator) // 한국어 메시지 (선택)

type Merchant struct {
	BizNo string `validate:"required,kr_brn"`
	Phone string `validate:"omitempty,kr_phone"`
	Zip   string `validate:"kr_zip"`
}
// BizNo은(는) 올바른 사업자등록번호가 아닙니다
```

태그: `kr_brn`, `kr_crn`, `kr_rrn`, `kr_rrn_strict`, `kr_frn`, `kr_frn_strict`, `kr_mobile`, `kr_phone`, `kr_zip`. 빈 문자열은 실패하므로 선택 항목에는 `omitempty`를 붙입니다.

## 테스트용 번호

테스트에 실제 번호를 넣지 마세요. `kridtest`가 체크섬이 맞는 번호를 만듭니다.

```go
r := rand.New(rand.NewPCG(1, 2))
kridtest.BRN(r)    // 유효한 사업자등록번호
kridtest.RRN(r)    // RRN.Strict() 통과. 2090–2099년생이라 실존할 수 없음
kridtest.Mobile(r) // "01023456789" 같은 010 번호
```

## 성능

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

`go test -bench=. -benchmem`으로 직접 돌려 볼 수 있습니다.

## 출처와 한계

| 규칙 | 출처 | 상태 |
|---|---|---|
| 사업자·법인·주민·외국인등록번호 체크섬 | 전자정부 표준프레임워크 `EgovNumberCheckUtil` | 확인. `internal/checksum/egov_test.go`에 옮겨 두고 종류마다 무작위 입력 10만 건으로 비교 |
| 사업자등록번호 구성 범위 (세무서 코드 101 이상, 구분 코드 00 아님, 일련번호 0000 아님) | python-stdnum `stdnum/kr/brn.py` | 확인 |
| 2020년 10월 주민등록번호 개편 | 행정안전부 발표 (2019-12-17) | 확인. 외국인등록번호에도 적용되는지는 확인하지 못함 |
| 01X 휴대전화 식별번호 | 2G 종료 (2021년 완전 종료) | 확인. 기본 거부, 저장 데이터용으로 `AllowLegacy()` |
| 전화 대역표 (`phone_table.go`) | 「전기통신번호관리세칙」 (과기정통부 고시 제2021-93호) 제7조, 제11조, 제20조 | 확인. 050·080 전체 자릿수는 세칙에 없어 관행을 따름 |
| 사업자 구분 코드 (`BizNo.Kind()`) | 널리 알려진 표 | 공식 출처와 **미확인**. 검증 결과에는 영향 없음 |

외국인등록번호의 세기는 주민등록번호와 같이 7번째 자리(5·6은 1900년대, 7·8은 2000년대)로 정합니다. 전자정부 구현은 생년 첫 자리로 정합니다.

## 기여하기

이슈와 풀 리퀘스트를 환영합니다. 특히 이런 것들입니다.

- 공식 출처 링크와 함께 규칙을 바로잡는 것
- krid가 거부하지만 받아야 하는 번호 (같은 모양으로 만들어 낸 번호를 올려 주세요. 실제 번호는 절대 올리지 마세요)

변경을 보내기 전에 돌려 주세요.

```sh
go vet ./... && go test -race ./...
cd kridpg && go test ./...
```

[docs/architecture.ko.md](docs/architecture.ko.md)에 구조와 새 번호 종류를 추가하는 순서가 있습니다. 규칙 변경은 [CHANGELOG.md](CHANGELOG.md)에 적습니다.

## 라이선스

[MIT](LICENSE)
