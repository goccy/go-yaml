package yaml_test

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestEncoder_MarshalNilMapKey(t *testing.T) {
	got, err := yaml.Marshal(map[any]any{nil: 1})
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	if want := "null: 1\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	var decoded map[any]any
	if err := yaml.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if len(decoded) != 1 {
		t.Fatalf("decoded %d entries, want 1: %#v", len(decoded), decoded)
	}
}
