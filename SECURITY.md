# Security policy

## Reporting a vulnerability

Please report security issues privately through [GitHub's private vulnerability reporting](https://github.com/spro1/krid/security/advisories/new), not in a public issue.

Examples of what counts:

- a way for a resident or foreigner registration number to reach `String`, `fmt`, `slog` or another masked output path unmasked;
- a `Mask` result that keeps more digits than documented;
- a panic or unbounded resource use on any input.

Never include a real person's number in a report. Make up a number with the same shape.

Only the latest release receives fixes.

## 보안 취약점 제보

공개 이슈 대신 [GitHub 비공개 취약점 제보](https://github.com/spro1/krid/security/advisories/new)로 알려 주세요. 주민·외국인등록번호가 마스킹되지 않고 출력되는 경로, 문서보다 많은 자리를 남기는 `Mask`, 입력에 따른 panic 등이 해당합니다. 실제 번호는 절대 넣지 말고 같은 모양의 가짜 번호를 쓰세요. 수정은 최신 릴리스에만 합니다.
