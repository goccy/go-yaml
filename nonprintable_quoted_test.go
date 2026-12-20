package yaml_test

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestRawNonPrintableInQuotedScalars(t *testing.T) {
	for _, src := range []string{
		"\"a\x7fb\"",
		"'a\x7fb'",
		"\"a\x01b\"",
		"'a\x01b'",
		"key: \"a\x1bb\"",
		"key: 'a\x1bb'",
	} {
		var v interface{}
		if err := yaml.Unmarshal([]byte(src), &v); err == nil {
			t.Errorf("expected error for %q, got value %v", src, v)
		}
	}
	// Escaped forms are valid YAML and must keep parsing.
	var v string
	if err := yaml.Unmarshal([]byte(`"a\x7fb"`), &v); err != nil || v != "a\x7fb" {
		t.Errorf("escaped DEL: got %q, err %v", v, err)
	}
	// Tab stays allowed inside quotes.
	if err := yaml.Unmarshal([]byte("\"a\tb\""), &v); err != nil {
		t.Errorf("tab in double quotes: %v", err)
	}
	if err := yaml.Unmarshal([]byte("'a\tb'"), &v); err != nil {
		t.Errorf("tab in single quotes: %v", err)
	}
}
