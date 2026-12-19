package yaml_test

import (
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
)

func TestMarshalMapSliceNonStringKey(t *testing.T) {
	var m yaml.MapSlice
	if err := yaml.Unmarshal([]byte("1: a\n"), &m); err != nil {
		t.Fatal(err)
	}
	b, err := yaml.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "1: a\n" {
		t.Fatalf("got %q", b)
	}
	if _, err := yaml.Marshal(yaml.MapSlice{{Key: 1, Value: 2}}); err != nil {
		t.Fatal(err)
	}
}

func TestPathStringEmpty(t *testing.T) {
	if _, err := yaml.PathString(""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestReplaceWithReaderEmptyFile(t *testing.T) {
	f, err := parser.ParseBytes([]byte(""), 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := yaml.PathString("$.a")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ReplaceWithReader(f, strings.NewReader("z: 1")); err != nil {
		t.Fatal(err)
	}
}
