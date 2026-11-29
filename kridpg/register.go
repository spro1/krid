// Package kridpg registers krid rules as go-playground/validator tags.
//
//	v := validator.New()
//	kridpg.Register(v)
//
// Empty strings fail every tag; use "omitempty,kr_brn" for optional fields.
package kridpg

import (
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/spro1/krid"
)

var rules = map[string]func(string) bool{
	"kr_brn":        krid.BRN.Valid,
	"kr_crn":        krid.CRN.Valid,
	"kr_rrn":        krid.RRN.Valid,
	"kr_rrn_strict": krid.RRN.Strict().Valid,
	"kr_frn":        krid.FRN.Valid,
	"kr_frn_strict": krid.FRN.Strict().Valid,
	"kr_mobile":     krid.Mobile.Valid,
	"kr_phone":      krid.Phone.Valid,
	"kr_zip":        krid.Zip.Valid,
}

// Register adds the kr_* tags to v.
func Register(v *validator.Validate) error {
	for tag, valid := range rules {
		err := v.RegisterValidation(tag, func(fl validator.FieldLevel) bool {
			f := fl.Field()
			return f.Kind() == reflect.String && valid(f.String())
		})
		if err != nil {
			return err
		}
	}
	return nil
}
