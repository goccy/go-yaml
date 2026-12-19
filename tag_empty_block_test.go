package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
)

func TestEmptyTagBeforeBlockSibling(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  any
	}{
		{"string before mapping sibling", "a: !!str\nb: 1\n", map[string]any{"a": "", "b": uint64(1)}},
		{"null before mapping sibling", "a: !!null\nb: 1\n", map[string]any{"a": nil, "b": uint64(1)}},
		{"sequence before mapping sibling", "a: !!seq\nb: 1\n", map[string]any{"a": []any{}, "b": uint64(1)}},
		{"mapping before mapping sibling", "a: !!map\nb: 1\n", map[string]any{"a": map[string]any{}, "b": uint64(1)}},
		{"bare tag before mapping sibling", "a: !\nb: 1\n", map[string]any{"a": nil, "b": uint64(1)}},
		{"comment before mapping sibling", "a: !!str\n# next\nb: 1\n", map[string]any{"a": "", "b": uint64(1)}},
		{"string before sequence sibling", "- !!str\n- x\n", []any{"", "x"}},
		{"nested empty tag before outer key", "a:\n  inner: !\nb: x\n", map[string]any{"a": map[string]any{"inner": nil}, "b": "x"}},
		{"tagged nested map remains a value", "a: !custom\n  inner: x\nb: y\n", map[string]any{"a": map[string]any{"inner": "x"}, "b": "y"}},
		{"indented string remains a value", "a: !!str\n  x\n", map[string]any{"a": "x"}},
		{"indentless sequence remains a value", "a: !!seq\n- x\nb: y\n", map[string]any{"a": []any{"x"}, "b": "y"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got any
			if err := yaml.Unmarshal([]byte(tc.input), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestEmptyTagLeavesSiblingComment(t *testing.T) {
	file, err := parser.ParseBytes([]byte("a: !!str\n# next key\nb: 1\n"), parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if got := file.String(); !strings.Contains(got, "\n# next key\nb: 1") {
		t.Fatalf("sibling lost its comment: %s", got)
	}
}
