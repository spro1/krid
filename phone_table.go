package krid

// PhoneKind is the category of a phone number.
type PhoneKind uint8

const (
	PhoneUnknown        PhoneKind = iota
	PhoneMobile                   // 010
	PhoneLegacyMobile             // 011, 016–019
	PhoneLandline                 // 02, 031–064
	PhoneVoIP                     // 070
	PhoneVirtual                  // 050x 안심번호 등
	PhoneTollFree                 // 080
	PhoneRepresentative           // 15xx, 16xx, 18xx
)

var phoneKindNames = [...]string{"알 수 없음", "휴대전화", "휴대전화(구 식별번호)", "유선전화", "인터넷전화", "평생번호", "수신자 부담", "대표번호"}

// String returns the Korean name of the category.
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
	{"010", PhoneMobile, 11, 11, 3, true},
	{"011", PhoneLegacyMobile, 10, 11, 3, false},
	{"016", PhoneLegacyMobile, 10, 11, 3, false},
	{"017", PhoneLegacyMobile, 10, 11, 3, false},
	{"018", PhoneLegacyMobile, 10, 11, 3, false},
	{"019", PhoneLegacyMobile, 10, 11, 3, false},
	{"02", PhoneLandline, 9, 10, 2, true},
	{"031", PhoneLandline, 10, 11, 3, true},
	{"032", PhoneLandline, 10, 11, 3, true},
	{"033", PhoneLandline, 10, 11, 3, true},
	{"041", PhoneLandline, 10, 11, 3, true},
	{"042", PhoneLandline, 10, 11, 3, true},
	{"043", PhoneLandline, 10, 11, 3, true},
	{"044", PhoneLandline, 10, 11, 3, true},
	{"051", PhoneLandline, 10, 11, 3, true},
	{"052", PhoneLandline, 10, 11, 3, true},
	{"053", PhoneLandline, 10, 11, 3, true},
	{"054", PhoneLandline, 10, 11, 3, true},
	{"055", PhoneLandline, 10, 11, 3, true},
	{"061", PhoneLandline, 10, 11, 3, true},
	{"062", PhoneLandline, 10, 11, 3, true},
	{"063", PhoneLandline, 10, 11, 3, true},
	{"064", PhoneLandline, 10, 11, 3, true},
	{"070", PhoneVoIP, 11, 11, 3, true},
	{"050", PhoneVirtual, 11, 12, 4, false},
	{"080", PhoneTollFree, 10, 11, 3, false},
	{"15", PhoneRepresentative, 8, 8, 4, false},
	{"16", PhoneRepresentative, 8, 8, 4, false},
	{"18", PhoneRepresentative, 8, 8, 4, false},
}
