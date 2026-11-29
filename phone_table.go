package krid

// PhoneKind is the category of a phone number.
type PhoneKind uint8

const (
	KindUnknown        PhoneKind = iota
	KindMobile                   // 010
	KindLegacyMobile             // 011, 016–019
	KindLandline                 // 02, 031–064
	KindVoIP                     // 070
	KindVirtual                  // 050x 안심번호 등
	KindTollFree                 // 080
	KindRepresentative           // 15xx, 16xx, 18xx
)

var phoneKindNames = [...]string{"알 수 없음", "휴대전화", "휴대전화(구 식별번호)", "유선전화", "인터넷전화", "평생번호", "수신자 부담", "대표번호"}

func (k PhoneKind) String() string {
	if int(k) < len(phoneKindNames) {
		return phoneKindNames[k]
	}
	return phoneKindNames[0]
}

type phonePrefix struct {
	prefix   string
	kind     PhoneKind
	min, max uint8 // total national digits
	split    uint8 // digits in the first group of Format
	exch     bool  // first digit after the prefix must be 2–9 (세칙 제7조②, 제20조④⑤)
}

// phoneTable is the number band data, checked against 과기정통부 「전기통신번호관리세칙」
// (고시 제2021-93호): area codes (제7조③), 010-ABYY-YYYY and 070-ABYY-YYYY with A=2–9
// (제20조④⑤), 15YY/16YY/18YY 4-digit special numbers (제11조). Record every change in CHANGELOG.md.
// shortcut: 050 and 080 total lengths are not stated in the rule; they follow common usage.
var phoneTable = []phonePrefix{
	{"010", KindMobile, 11, 11, 3, true},
	{"011", KindLegacyMobile, 10, 11, 3, false},
	{"016", KindLegacyMobile, 10, 11, 3, false},
	{"017", KindLegacyMobile, 10, 11, 3, false},
	{"018", KindLegacyMobile, 10, 11, 3, false},
	{"019", KindLegacyMobile, 10, 11, 3, false},
	{"02", KindLandline, 9, 10, 2, true},
	{"031", KindLandline, 10, 11, 3, true},
	{"032", KindLandline, 10, 11, 3, true},
	{"033", KindLandline, 10, 11, 3, true},
	{"041", KindLandline, 10, 11, 3, true},
	{"042", KindLandline, 10, 11, 3, true},
	{"043", KindLandline, 10, 11, 3, true},
	{"044", KindLandline, 10, 11, 3, true},
	{"051", KindLandline, 10, 11, 3, true},
	{"052", KindLandline, 10, 11, 3, true},
	{"053", KindLandline, 10, 11, 3, true},
	{"054", KindLandline, 10, 11, 3, true},
	{"055", KindLandline, 10, 11, 3, true},
	{"061", KindLandline, 10, 11, 3, true},
	{"062", KindLandline, 10, 11, 3, true},
	{"063", KindLandline, 10, 11, 3, true},
	{"064", KindLandline, 10, 11, 3, true},
	{"070", KindVoIP, 11, 11, 3, true},
	{"050", KindVirtual, 11, 12, 4, false},
	{"080", KindTollFree, 10, 11, 3, false},
	{"15", KindRepresentative, 8, 8, 4, false},
	{"16", KindRepresentative, 8, 8, 4, false},
	{"18", KindRepresentative, 8, 8, 4, false},
}
