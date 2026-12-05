package yaml_test

import (
	"encoding/json"
	"testing"

	"github.com/goccy/go-yaml"
)

func TestFlowSequenceColonInPlainScalar(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"nested sequence", "{k: [x, a:b]}", `{"k":["x","a:b"]}`},
		{"nested timestamp", "{k: {j: [2024-04-01T00:00:00Z]}}", `{"k":{"j":["2024-04-01T00:00:00Z"]}}`},
		{"multiple sequences", "{k: [[a:b], c:d]}", `{"k":[["a:b"],"c:d"]}`},
		{"spaced flow pair", "{k: [a: b]}", `{"k":[{"a":"b"}]}`},
		{"compact mapping within sequence", "{k: [{a:1}, x:y],next:2}", `{"k":[{"a":1},"x:y"],"next":2}`},
		{"plain mapping value", "{k: a:b}", `{"k":"a:b"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v any
			if err := yaml.Unmarshal([]byte(tt.input), &v); err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
