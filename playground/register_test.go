package kridpg_test

import (
	"strings"
	"testing"

	"github.com/go-playground/locales/ko"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/spro1/krid/playground"
)

func newV(t *testing.T) (*validator.Validate, ut.Translator) {
	v := validator.New()
	if err := kridpg.Register(v); err != nil {
		t.Fatal(err)
	}
	tr, _ := ut.New(ko.New()).GetTranslator("ko")
	if err := kridpg.RegisterTranslations(v, tr); err != nil {
		t.Fatal(err)
	}
	return v, tr
}

func TestTags(t *testing.T) {
	v, _ := newV(t)
	cases := []struct{ tag, ok, bad string }{
		{"kr_brn", "120-81-47521", "120-81-47520"},
		{"kr_crn", "130111-0006246", "130111-0006245"},
		{"kr_rrn", "900101-1234567", "900230-1234567"},
		{"kr_rrn_strict", "900101-1234568", "900101-1234567"},
		{"kr_frn", "900101-5234567", "900101-1234567"},
		{"kr_frn_strict", "900101-5234561", "900101-5234567"},
		{"kr_mobile", "010-2345-6789", "02-312-4567"},
		{"kr_phone", "02-312-4567", "099-123-4567"},
		{"kr_zip", "06236", "135-080"},
	}
	for _, c := range cases {
		if err := v.Var(c.ok, c.tag); err != nil {
			t.Errorf("%s(%q): %v", c.tag, c.ok, err)
		}
		if err := v.Var(c.bad, c.tag); err == nil {
			t.Errorf("%s(%q): want error", c.tag, c.bad)
		}
	}
	if v.Var("", "kr_brn") == nil || v.Var("", "omitempty,kr_brn") != nil {
		t.Error("empty / omitempty")
	}
	if v.Var(1208147521, "kr_brn") == nil {
		t.Error("non-string field must fail")
	}
}

func TestKoreanMessage(t *testing.T) {
	v, tr := newV(t)
	type Merchant struct {
		BizNo string `validate:"required,kr_brn"`
		Phone string `validate:"kr_phone"`
	}
	err := v.Struct(Merchant{BizNo: "123", Phone: "02-312-4567"})
	errs, ok := err.(validator.ValidationErrors)
	if !ok || len(errs) != 1 {
		t.Fatalf("err = %v", err)
	}
	if msg := errs[0].Translate(tr); !strings.Contains(msg, "BizNo") || !strings.Contains(msg, "사업자등록번호") {
		t.Errorf("message = %q", msg)
	}
}
