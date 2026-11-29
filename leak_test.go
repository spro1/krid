package krid_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/spro1/krid"
)

func TestNoLeak(t *testing.T) {
	r, _ := krid.RRN.Parse("900101-3234563")
	f, _ := krid.FRN.Parse("900101-7234566")
	for _, v := range []any{r, f, &r} {
		for _, verb := range []string{"%v", "%+v", "%s", "%q", "%#v", "%x"} {
			out := fmt.Sprintf(verb, v)
			if strings.Contains(out, "23456") || strings.Contains(out, fmt.Sprintf("%x", "23456")) {
				t.Errorf("%s of %T leaked: %s", verb, v, out)
			}
		}
		var buf bytes.Buffer
		slog.New(slog.NewTextHandler(&buf, nil)).Info("x", "id", v)
		slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "id", v)
		if strings.Contains(buf.String(), "23456") {
			t.Errorf("slog of %T leaked: %s", v, buf.String())
		}
	}
	// fmt dumps unexported fields by reflection, bypassing String. The stored digits
	// are scrambled so neither the digits nor their ASCII codes (50 51 52 53 54) appear.
	type holder struct{ rrn krid.ResidentNo }
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%v %+v %#v %v", holder{r}, holder{r}, holder{r}, &holder{r})
	slog.New(slog.NewTextHandler(&buf, nil)).Info("x", "h", holder{r})
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "h", holder{r})
	if out := buf.String(); strings.Contains(out, "23456") || strings.Contains(out, "50 51 52 53 54") {
		t.Errorf("unexported field leaked: %s", out)
	}
	// Known and documented: encoders that use MarshalText print the original, so JSON
	// round-trips. Pin it so a change to this behaviour is deliberate.
	buf.Reset()
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "p", struct{ RRN krid.ResidentNo }{r})
	if !strings.Contains(buf.String(), `"RRN":"9001013234563"`) {
		t.Errorf("slog JSON of a containing struct changed: %s", buf.String())
	}
	if got := fmt.Sprint(r); got != "9001013******" {
		t.Errorf("Sprint = %q", got)
	}
}
