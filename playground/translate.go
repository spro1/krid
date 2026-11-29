package kridpg

import (
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

var messages = map[string]string{
	"kr_brn":        "{0}은(는) 올바른 사업자등록번호가 아닙니다",
	"kr_crn":        "{0}은(는) 올바른 법인등록번호가 아닙니다",
	"kr_rrn":        "{0}은(는) 올바른 주민등록번호가 아닙니다",
	"kr_rrn_strict": "{0}은(는) 올바른 주민등록번호가 아닙니다",
	"kr_frn":        "{0}은(는) 올바른 외국인등록번호가 아닙니다",
	"kr_frn_strict": "{0}은(는) 올바른 외국인등록번호가 아닙니다",
	"kr_mobile":     "{0}은(는) 올바른 휴대전화 번호가 아닙니다",
	"kr_phone":      "{0}은(는) 올바른 전화번호가 아닙니다",
	"kr_zip":        "{0}은(는) 올바른 우편번호가 아닙니다",
}

// RegisterTranslations adds Korean messages for the kr_* tags to t.
func RegisterTranslations(v *validator.Validate, t ut.Translator) error {
	for tag, msg := range messages {
		err := v.RegisterTranslation(tag, t,
			func(t ut.Translator) error { return t.Add(tag, msg, false) },
			func(t ut.Translator, fe validator.FieldError) string {
				s, _ := t.T(tag, fe.Field())
				return s
			})
		if err != nil {
			return err
		}
	}
	return nil
}
