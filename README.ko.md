# krid

[English](README.md) | **한국어**

[![test](https://github.com/spro1/krid/actions/workflows/test.yml/badge.svg)](https://github.com/spro1/krid/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spro1/krid.svg)](https://pkg.go.dev/github.com/spro1/krid)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

한국 식별번호와 연락처 형식을 검증, 정규화, 마스킹하는 Go 패키지입니다. 본체는 표준 라이브러리만 쓰고 네트워크를 쓰지 않습니다. go-playground/validator 태그는 하위 모듈 `krid/kridpg`로 제공합니다.

```go
import "github.com/spro1/krid"

krid.BRN.Valid("120-81-47521")          // true
n, err := krid.BRN.Parse(" 1208147521") // errors.Is(err, krid.ErrChecksum) 등으로 원인 구분
n.Format()                              // "120-81-47521"

p, _ := krid.Mobile.Parse("+82 10 2345 6789")
p.Format()                              // "010-2345-6789"
p.E164()                                // "+821023456789", nil

krid.RRN.Mask("900101-1234567")         // "900101-1******"
r, _ := krid.RRN.Parse("900101-1234567")
fmt.Println(r)                          // "9001011******" — 원문은 r.Reveal()
```

```go
v := validator.New()
kridpg.Register(v)
kridpg.RegisterTranslations(v, koTranslator) // 한국어 오류 메시지 (선택)

type Merchant struct {
    BizNo string `validate:"required,kr_brn"`
    Phone string `validate:"omitempty,kr_phone"`
}
```

## 지원 범위

| 종류 | 규칙 | 태그 | 확인하는 것 |
|---|---|---|---|
| 사업자등록번호 | `BRN` | `kr_brn` | 10자리, 구성 범위, 체크섬 |
| 법인등록번호 | `CRN` | `kr_crn` | 13자리, 체크섬 |
| 주민등록번호 | `RRN`, `RRN.Strict()` | `kr_rrn`, `kr_rrn_strict` | 13자리, 생년월일, 7번째 자리. Strict는 체크섬까지 |
| 외국인등록번호 | `FRN`, `FRN.Strict()` | `kr_frn`, `kr_frn_strict` | 위와 같음 |
| 휴대전화 | `Mobile` | `kr_mobile` | 010. 구 식별번호는 `AllowLegacy()` |
| 전화번호 | `Phone` | `kr_phone` | 휴대전화, 지역번호, 070, 050x, 080, 대표번호 |
| 우편번호 | `Zip` | `kr_zip` | 5자리. 구 6자리는 `ErrLegacyZip` |

형식이 맞다는 것은 실제로 발급된 번호라는 뜻이 아닙니다.

## 설치

```sh
go get github.com/spro1/krid             # 본체: 표준 라이브러리만
go get github.com/spro1/krid/kridpg  # validator 태그 (선택)
```

Go 1.22 이상이 필요합니다. `kridpg`는 validator v10.30.6을 따라 Go 1.26 이상입니다.

## 흔한 구현과 다른 점

- **2020년 10월 이후 주민등록번호**: 새로 발급된 번호는 뒷자리가 임의 번호라 예전 체크섬을 통과하지 못할 수 있습니다. 인터넷에 도는 코드 대부분은 체크섬을 강제해 정상 사용자를 막습니다. `RRN`은 기본으로 체크섬을 보지 않고, 레거시 데이터 정리에만 `RRN.Strict()`를 씁니다.
- **`000-00-00000`**: 사업자·법인번호 체크섬을 통과합니다. 폼의 자리 채움 값으로 흔히 들어오므로 거부합니다.
- **사업자등록번호 마지막 가중치**: 9번째 자리 × 5의 십의 자리를 한 번 더 더하는 단계를 빠뜨린 구현이 많습니다.
- **정규화**: 하이픈, 공백, 점, 전각 숫자를 받습니다. 그 외 문자는 `ErrChars`로 거부합니다.
- **로그 마스킹**: 주민·외국인등록번호 타입은 `String()`, `%v`, `%s`, `%q`, `%#v`, `slog`에서 마스킹된 값을 냅니다.

## 마스킹이 막지 못하는 경로

- 번호 타입을 필드로 가진 구조체를 `json.Marshal`하면 원문이 나옵니다. JSON 왕복을 위해 `MarshalText`가 원문을 내기 때문입니다. `slog`의 JSON 핸들러에 그런 구조체를 통째로 넘겨도 같습니다.
- 소문자(비공개) 필드에 담긴 번호를 `%v`로 찍거나 `%d`처럼 문자열용이 아닌 서식 동사를 쓰면 `fmt`가 `String()`을 거치지 않고 내부 바이트를 찍습니다. 주민·외국인등록번호는 내부에 뒤섞은(XOR) 값으로 저장해 숫자도 ASCII 코드도 보이지 않게 했습니다. 실수로 로그에 남는 것을 막는 장치일 뿐 암호화는 아닙니다.

## 개인정보

주민등록번호는 개인정보 보호법상 법령에 근거가 있을 때만 처리할 수 있습니다. 이 검증기가 있다는 것이 수집해도 된다는 뜻은 아닙니다. 이 패키지는 값을 저장하거나 전송하지 않습니다.

테스트에는 `krid/kridtest`로 체크섬이 맞는 번호를 만들어 쓰세요. 주민·외국인번호는 2090–2099년생이라 실존할 수 없습니다. 실제 번호를 테스트 코드에 넣지 마세요.

## 출처와 한계

| 규칙 | 출처 | 상태 |
|---|---|---|
| 사업자·법인·주민·외국인등록번호 체크섬 | 전자정부 표준프레임워크 `EgovNumberCheckUtil` | 확인. `internal/checksum/egov_test.go`에 원본 로직을 옮겨 두고 종류마다 무작위 입력 10만 건으로 비교 |
| 사업자등록번호 구성 범위 (세무서 코드 101 이상, 구분 코드 00 아님, 일련번호 0000 아님) | python-stdnum `stdnum/kr/brn.py` | 확인 |
| 2020년 10월 주민등록번호 개편 | 행정안전부 발표 보도 (2019-12-17): 신규 부여·변경 번호의 성별 자리 뒤 6자리를 임의번호로 | 확인. 외국인등록번호에도 적용되는지는 확인하지 못함 |
| 01X 휴대전화 식별번호 | 2G 종료 보도 (2021년 LG유플러스 019 종료로 완전 종료) | 확인. 그래서 기본 거부, 저장 데이터용으로 `AllowLegacy()` |
| 전화번호 대역표 (`phone_table.go`) | 과기정통부 「전기통신번호관리세칙」 (고시 제2021-93호) 제7조, 제11조, 제20조 | 확인: 지역번호 목록, 010·070·지역번호 뒤 국번호 첫 자리 2–9, 대표번호 15YY/16YY/18YY. **미확인**: 050·080 전체 자릿수 (세칙에 없음, 관행을 따름) |
| 사업자 구분 코드 (`BizNo.Kind()`) | 널리 알려진 표. 국세청 공식 표는 찾지 못함. 80의 뜻은 출처마다 다름 | **미확인**. 검증 결과에는 영향 없음 |

전자정부 구현과 다른 점: 외국인등록번호의 세기를 전자정부는 생년 첫 자리(0–2면 2000년대)로 정하지만, krid는 7번째 자리(5·6은 1900년대, 7·8은 2000년대)로 정합니다. 주민등록번호와 같은 규칙입니다.

## 문서

- [아키텍처](docs/architecture.ko.md): 패키지 구조, 처리 흐름, 마스킹과 개인정보 설계, 테스트 전략
- [설계 문서](docs/krid-design.ko.md), [구현 설계](docs/krid-impl.ko.md): 결정의 배경과 구현 중 바뀐 것
- [CHANGELOG](CHANGELOG.md)

## 라이선스

MIT. [LICENSE](LICENSE)를 보세요.
