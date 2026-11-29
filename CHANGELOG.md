# Changelog

## v0.1.0 (unreleased)

First release.

- Validation, normalization and masking for business (사업자등록번호), corporate (법인등록번호), resident (주민등록번호) and foreigner (외국인등록번호) registration numbers, phone numbers and postal codes.
- Checksums verified against eGovFrame `EgovNumberCheckUtil` on 100,000 random inputs per kind (`internal/checksum/egov_test.go`).
- Business numbers also check component ranges (tax office ≥ 101, type ≠ 00, serial ≠ 0000), as in python-stdnum.
- Phone band table: 010, 011/016–019 (legacy, opt-in), 02, 031–064, 070, 050x, 080, 15xx/16xx/18xx. Checked against MSIT 「전기통신번호관리세칙」 (Notice 2021-93): area code list, exchange digit 2–9 after 010/070/area codes, 15YY/16YY/18YY blocks. Total lengths of 050 and 080 follow common usage.
- Resident and foreigner numbers print masked through `String`, `fmt` verbs and `slog`, and are stored XOR-scrambled so unexported-field dumps show no digits.
- `Mask` keeps a fixed number of leading digits and masks every Unicode number character (digits of any script, superscripts, circled numbers).
- go-playground/validator tags with Korean messages (`kridpg` submodule).
- `kridtest` generator for numbers with valid checksums; resident and foreigner numbers are born 2090–2099 so they cannot be real.

첫 릴리스입니다.

- 사업자·법인·주민·외국인등록번호, 전화번호, 우편번호의 검증, 정규화, 마스킹.
- 체크섬을 전자정부 표준프레임워크 `EgovNumberCheckUtil`과 종류마다 무작위 입력 10만 건으로 대조 (`internal/checksum/egov_test.go`).
- 사업자등록번호 구성 범위 확인(세무서 코드 101 이상, 구분 코드 00 아님, 일련번호 0000 아님). python-stdnum과 같음.
- 전화 대역표: 010, 011/016–019(구 식별번호, 선택), 02, 031–064, 070, 050x, 080, 15xx/16xx/18xx. 「전기통신번호관리세칙」(고시 제2021-93호)과 대조: 지역번호 목록, 010·070·지역번호 뒤 국번 첫 자리 2–9, 15YY/16YY/18YY. 050·080 전체 자릿수는 관행을 따름.
- 주민·외국인등록번호는 `String`, `fmt` 서식, `slog`에서 마스킹되고, 내부에 XOR로 뒤섞어 저장해 비공개 필드 출력에도 숫자가 보이지 않음.
- `Mask`는 앞에서부터 정해진 자리 수만 남기고, 모든 유니코드 숫자형 문자(다른 문자 체계의 숫자, 위첨자, 원 숫자)를 가림.
- go-playground/validator 태그와 한국어 메시지 (`kridpg` 하위 모듈).
- 체크섬이 맞는 번호 생성기 `kridtest`. 주민·외국인번호는 2090–2099년생이라 실존할 수 없음.
