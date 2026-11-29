package krid_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/spro1/krid"
)

type vec struct {
	in   string
	want error  // nil means valid
	norm string // String() when valid
	why  string
}

func run[T interface{ String() string }](t *testing.T, name string, parse func(string) (T, error), vs []vec) {
	t.Helper()
	for _, v := range vs {
		got, err := parse(v.in)
		if !errors.Is(err, v.want) || (v.want == nil) != (err == nil) {
			t.Errorf("%s(%q) err = %v, want %v (%s)", name, v.in, err, v.want, v.why)
			continue
		}
		if err == nil && v.norm != "" && got.String() != v.norm {
			t.Errorf("%s(%q).String() = %q, want %q", name, v.in, got.String(), v.norm)
		}
	}
}

func TestBRN(t *testing.T) {
	run(t, "BRN", krid.BRN.Parse, []vec{
		{"120-81-47521", nil, "1208147521", "published corp number"},
		{" 1208147521", nil, "1208147521", "leading space"},
		{"124-81-00998", nil, "", "published corp number"},
		{"220.81.62517", nil, "", "dots"},
		{"１２０-８１-４７５２１", nil, "1208147521", "full-width digits"},
		{"120-81-47520", krid.ErrChecksum, "", "last digit off"},
		{"120-81-4752", krid.ErrLength, "", "9 digits"},
		{"120-81-475211", krid.ErrLength, "", "11 digits"},
		{"120-81-4752a", krid.ErrChars, "", "letter"},
		{"12081475211x", krid.ErrChars, "", "chars outrank length"},
		{"000-00-00000", krid.ErrPrefix, "", "all zeros passes checksum"},
		{"116-82-00276", nil, "", "python-stdnum doc example"},
		{"134-86-72683", nil, "", "python-stdnum doc example"},
		{"100-81-47520", krid.ErrPrefix, "", "tax office below 101"},
		{"120-00-47525", krid.ErrPrefix, "", "type code 00"},
		{"120-81-00000", krid.ErrPrefix, "", "serial 0000"},
		{"", krid.ErrLength, "", "empty"},
	})
	n, _ := krid.BRN.Parse("1208147521")
	if n.Format() != "120-81-47521" || n.Kind() != krid.BizCorpHQ || n.Kind().String() != "영리법인 본점" {
		t.Errorf("Format/Kind = %q %v", n.Format(), n.Kind())
	}
	for in, want := range map[string]string{
		"120-81-47521":     "120-81-*****",
		"120-81-47521-99":  "120-81-*****-**", // extra digits are hidden, not shifted into view
		"900101-1234567":   "90010*-*******",
		"١٢٠-٨١-٤٧٥٢١":     "١٢٠-٨١-*****", // non-ASCII digits are masked too
		"120-81-①②③④⑤":     "120-81-*****", // and other Unicode numbers
		"12\xff0-81-47521": "12\xff0-81-*****",
	} {
		if got := krid.BRN.Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBizKind(t *testing.T) {
	for code, want := range map[string]krid.BizKind{
		"01": krid.BizIndividual, "90": krid.BizExempt, "85": krid.BizCorpBranch, "82": krid.BizNonProfit,
		"83": krid.BizGovernment, "84": krid.BizForeignCorp, "80": krid.BizOther,
	} {
		// Build a number with the given middle code and a fixed-up check digit.
		for c := '0'; c <= '9'; c++ {
			s := "123" + code + "4567" + string(c)
			if n, err := krid.BRN.Parse(s); err == nil {
				if n.Kind() != want {
					t.Errorf("Kind(%s) = %v, want %v", code, n.Kind(), want)
				}
				break
			}
		}
	}
	if (krid.BizNo{}).Kind() != krid.BizUnknown || krid.BizKind(200).String() != "알 수 없음" {
		t.Error("zero/unknown kind")
	}
}

func TestCRN(t *testing.T) {
	run(t, "CRN", krid.CRN.Parse, []vec{
		{"130111-0006246", nil, "1301110006246", "published corp number"},
		{"130111-0006245", krid.ErrChecksum, "", "last digit off"},
		{"130111-000624", krid.ErrLength, "", "12 digits"},
		{"000000-0000000", krid.ErrPrefix, "", "all zeros"},
	})
	n, _ := krid.CRN.Parse("1301110006246")
	if n.Format() != "130111-0006246" {
		t.Errorf("Format = %q", n.Format())
	}
	for in, want := range map[string]string{"130111-0006246": "130111-*******", "130111-0006246-1": "130111-*******-*"} {
		if got := krid.CRN.Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRRN(t *testing.T) {
	run(t, "RRN", krid.RRN.Parse, []vec{
		{"900101-1234567", nil, "9001011******", "checksum not required by default"},
		{"000229-3234567", nil, "", "2000 leap day"},
		{"000229-9234567", krid.ErrDate, "", "1800 not leap"},
		{"900230-1234567", krid.ErrDate, "", "Feb 30"},
		{"901301-1234567", krid.ErrDate, "", "month 13"},
		{"900100-1234567", krid.ErrDate, "", "day 0"},
		{"900431-1234567", krid.ErrDate, "", "Apr 31"},
		{"900101-5234567", krid.ErrPrefix, "", "foreigner digit"},
		{"900230-5234567", krid.ErrPrefix, "", "prefix outranks date"},
		{"900101-123456", krid.ErrLength, "", "12 digits"},
	})
	run(t, "RRN.Strict", krid.RRN.Strict().Parse, []vec{
		{"900101-3234563", nil, "", "checksum ok; born 2090, so never a real number"},
		{"900101-1234567", krid.ErrChecksum, "", "checksum off"},
		{"900230-1234567", krid.ErrDate, "", "date outranks checksum"},
	})
	for in, want := range map[string]struct {
		year   int
		female bool
	}{"900101-9234567": {1890, false}, "900101-0234567": {1890, true}, "050101-3234567": {2005, false}, "050101-4234567": {2005, true}} {
		n, err := krid.RRN.Parse(in)
		if err != nil || n.Birth().Year() != want.year || n.Female() != want.female {
			t.Errorf("%s: year %d female %v err %v", in, n.Birth().Year(), n.Female(), err)
		}
	}
	n, _ := krid.RRN.Parse("900101-2234567")
	if n.Format() != "900101-2234567" || n.Reveal() != "9001012234567" || !n.Female() {
		t.Errorf("Format/Reveal/Female = %q %q %v", n.Format(), n.Reveal(), n.Female())
	}
	if b := n.Birth(); b.Year() != 1990 || b.Month() != 1 || b.Day() != 1 {
		t.Errorf("Birth = %v", b)
	}
	if got := krid.RRN.Mask("900101-1234567"); got != "900101-1******" {
		t.Errorf("Mask = %q", got)
	}
	var z krid.ResidentNo
	if !z.IsZero() || z.String() != "" || !z.Birth().IsZero() || z.Female() {
		t.Error("zero value")
	}
}

func TestFRN(t *testing.T) {
	run(t, "FRN", krid.FRN.Parse, []vec{
		{"900101-5234567", nil, "9001015******", "default"},
		{"050101-7234567", nil, "", "2000s"},
		{"900101-1234567", krid.ErrPrefix, "", "resident digit"},
	})
	if f, _ := krid.FRN.Parse("050101-8234567"); f.Birth().Year() != 2005 || !f.Female() {
		t.Errorf("FRN 2000s: %v %v", f.Birth(), f.Female())
	}
	run(t, "FRN.Strict", krid.FRN.Strict().Parse, []vec{
		{"900101-7234566", nil, "", "checksum ok; born 2090, so never a real number"},
		{"900101-5234567", krid.ErrChecksum, "", "checksum off"},
	})
	if got := krid.FRN.Mask("900101-7234566"); got != "900101-7******" {
		t.Errorf("Mask = %q", got)
	}
}

func TestPhone(t *testing.T) {
	cases := []struct {
		in, norm, format string
		kind             krid.PhoneKind
	}{
		{"010-2345-6789", "01023456789", "010-2345-6789", krid.PhoneMobile},
		{"010 2345 6789", "01023456789", "010-2345-6789", krid.PhoneMobile},
		{"+82 10-2345-6789", "01023456789", "010-2345-6789", krid.PhoneMobile},
		{"+82 (0)10 2345 6789", "01023456789", "010-2345-6789", krid.PhoneMobile},
		{"821023456789", "01023456789", "010-2345-6789", krid.PhoneMobile},
		{"02-312-4567", "023124567", "02-312-4567", krid.PhoneLandline},
		{"(02) 3123-5678", "0231235678", "02-3123-5678", krid.PhoneLandline},
		{"031-723-4567", "0317234567", "031-723-4567", krid.PhoneLandline},
		{"064-7123-5678", "06471235678", "064-7123-5678", krid.PhoneLandline},
		{"070-2345-6789", "07023456789", "070-2345-6789", krid.PhoneVoIP},
		{"0505-123-4567", "05051234567", "0505-123-4567", krid.PhoneVirtual},
		{"0505-1234-5678", "050512345678", "0505-1234-5678", krid.PhoneVirtual},
		{"080-123-4567", "0801234567", "080-123-4567", krid.PhoneTollFree},
		{"1588-1234", "15881234", "1588-1234", krid.PhoneRepresentative},
	}
	for _, c := range cases {
		p, err := krid.Phone.Parse(c.in)
		if err != nil || p.String() != c.norm || p.Format() != c.format || p.Kind() != c.kind {
			t.Errorf("Phone(%q) = %q %q %v %v", c.in, p.String(), p.Format(), p.Kind(), err)
		}
	}
	run(t, "Phone", krid.Phone.Parse, []vec{
		{"011-123-4567", krid.ErrPrefix, "", "legacy rejected by default"},
		{"099-123-4567", krid.ErrPrefix, "", "unknown band"},
		{"+1 555 123 4567", krid.ErrPrefix, "", "foreign country code"},
		{"010-123-456", krid.ErrLength, "", "too short for 010"},
		{"010-1234-5678", krid.ErrPrefix, "", "010-ABYY-YYYY needs A=2–9"},
		{"070-0234-5678", krid.ErrPrefix, "", "070 exchange starts 0"},
		{"02-123-4567", krid.ErrPrefix, "", "exchange starts 1"},
		{"080-123-4567", nil, "", "0N0 may start with 1"},
		{"0505-012-3456", nil, "", "0N0 may start with 0"},
		{"1588-12345", krid.ErrLength, "", "rep number too long"},
		{"", krid.ErrLength, "", "empty"},
		{"82", krid.ErrPrefix, "", "country code only"},
		{"0102345678990123", krid.ErrLength, "", "too many digits"},
		{"010-1234-567a", krid.ErrChars, "", "letter"},
		{"010+1234+5678", krid.ErrChars, "", "+ only at the start"},
		{"+", krid.ErrLength, "", "length outranks prefix"},
		{"+1234567890123", krid.ErrLength, "", "length outranks prefix"},
	})
	run(t, "Phone.AllowLegacy", krid.Phone.AllowLegacy().Parse, []vec{
		{"011-123-4567", nil, "0111234567", "legacy allowed"},
	})
	run(t, "Mobile", krid.Mobile.Parse, []vec{
		{"010-2345-6789", nil, "", "mobile"},
		{"02-312-4567", krid.ErrPrefix, "", "landline"},
		{"017-123-4567", krid.ErrPrefix, "", "legacy"},
	})
	if !krid.Mobile.AllowLegacy().Valid("017-123-4567") {
		t.Error("Mobile.AllowLegacy")
	}

	p, _ := krid.Mobile.Parse("010-2345-6789")
	if e, err := p.E164(); e != "+821023456789" || err != nil {
		t.Errorf("E164 = %q %v", e, err)
	}
	r, _ := krid.Phone.Parse("1588-1234")
	if _, err := r.E164(); err != krid.ErrPrefix {
		t.Errorf("rep E164 err = %v", err)
	}
	var z krid.PhoneNo
	if !z.IsZero() || z.Format() != "" {
		t.Error("zero value")
	}
	if _, err := z.E164(); err == nil {
		t.Error("zero E164")
	}
	if krid.PhoneVoIP.String() != "인터넷전화" || krid.PhoneKind(99).String() != "알 수 없음" {
		t.Error("PhoneKind.String")
	}

	for in, want := range map[string]string{
		"010-2345-6789":    "010-****-6789",
		"+82 10-2345-6789": "+82 10-****-6789",
		"02-312-4567":      "02-***-4567",
		"0505-1234-5678":   "0505-****-5678",
		"1588-1234":        "****-1234", // same as unparsable: masks never combine
		"1588-12345":       "****-*2345",
		"+82 2 312 4567":   "+82 2 *** 4567",
		"099-123-4567":     "***-***-4567", // unparsable: all but last 4
		"12":               "12",
	} {
		if got := krid.Phone.Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestZip(t *testing.T) {
	run(t, "Zip", krid.Zip.Parse, []vec{
		{"06236", nil, "06236", "5 digits"},
		{"135-080", krid.ErrLegacyZip, "", "old 6 digits"},
		{"1234", krid.ErrLength, "", "4 digits"},
		{"1234567", krid.ErrLength, "", "7 digits"},
		{"0623a", krid.ErrChars, "", "letter"},
		{"135-08a", krid.ErrChars, "", "chars outrank legacy"},
	})
	z, _ := krid.Zip.Parse("06236")
	if z.Format() != "06236" || z.IsZero() || !krid.Zip.Valid("06236") {
		t.Error("Format/IsZero/Valid")
	}
}

func TestText(t *testing.T) {
	type rec struct {
		Biz   krid.BizNo
		Corp  krid.CorpNo
		RRN   krid.ResidentNo
		FRN   krid.ForeignNo
		Phone krid.PhoneNo
		Zip   krid.ZipCode
	}
	in := `{"Biz":"120-81-47521","Corp":"1301110006246","RRN":"9001011234567","FRN":"9001015234567","Phone":"011-123-4567","Zip":"06236"}`
	var r rec
	if err := json.Unmarshal([]byte(in), &r); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(r)
	want := `{"Biz":"1208147521","Corp":"1301110006246","RRN":"9001011234567","FRN":"9001015234567","Phone":"0111234567","Zip":"06236"}`
	if string(out) != want {
		t.Errorf("round trip = %s", out)
	}
	var empty rec
	if err := json.Unmarshal([]byte(`{"Biz":"","Corp":"","RRN":"","FRN":"","Phone":"","Zip":""}`), &empty); err != nil || !empty.Biz.IsZero() || !empty.RRN.IsZero() {
		t.Errorf("empty strings: %v", err)
	}
	for _, bad := range []string{`{"Biz":"1"}`, `{"Corp":"1"}`, `{"RRN":"1"}`, `{"FRN":"1"}`, `{"Phone":"1"}`, `{"Zip":"1"}`} {
		if err := json.Unmarshal([]byte(bad), &empty); err == nil {
			t.Errorf("%s: want error", bad)
		}
	}
}

func TestValid(t *testing.T) {
	if !krid.BRN.Valid("1208147521") || !krid.CRN.Valid("1301110006246") || !krid.RRN.Valid("9001011234567") ||
		!krid.FRN.Valid("9001015234567") || !krid.Phone.Valid("02-312-4567") || krid.Zip.Valid("x") {
		t.Error("Valid")
	}
}
