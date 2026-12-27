package yaml

import (
	"strings"
	"testing"

	"github.com/goccy/go-yaml/ast"
)

func TestErrUnsupportedPositionTypeNilNode(t *testing.T) {
	tests := []struct {
		name string
		fn   func(ast.Node) error
		want string
	}{
		{
			name: "head",
			fn:   ErrUnsupportedHeadPositionType,
			want: "unsupported comment head position for <nil>",
		},
		{
			name: "line",
			fn:   ErrUnsupportedLinePositionType,
			want: "unsupported comment line position for <nil>",
		},
		{
			name: "foot",
			fn:   ErrUnsupportedFootPositionType,
			want: "unsupported comment foot position for <nil>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn(nil)
			if err == nil {
				t.Fatal("expected non-nil error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("unexpected error: got %q, want it to contain %q", err.Error(), tt.want)
			}
		})
	}
}
