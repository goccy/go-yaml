package yaml_test

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestRejectNonPrintableAndPlainComma(t *testing.T) {
	for _, src := range []string{",", "a: ,", "0\x7f", "a: \x7f", "a: \x01"} {
		var v interface{}
		if err := yaml.Unmarshal([]byte(src), &v); err == nil {
			t.Errorf("Unmarshal(%q): expected an error, got value %#v", src, v)
		}
	}
	for _, src := range []string{"a,b", "a: b,c", "[a, b]", "a: \"x\ty\""} {
		var v interface{}
		if err := yaml.Unmarshal([]byte(src), &v); err != nil {
			t.Errorf("Unmarshal(%q): unexpected error %v", src, err)
		}
	}
}
