package yaml_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/goccy/go-yaml"
)

type countValidator struct{ err error }
type countItem struct{ Count int }

func (v countValidator) Struct(value any) error {
	if item, ok := value.(countItem); ok && item.Count < 0 {
		return v.err
	}
	return nil
}

func TestValidationDoesNotCommitIncompleteFields(t *testing.T) {
	type Pair struct {
		First  countItem
		Second countItem
	}
	type Record struct {
		Slice []countItem
		Array [3]countItem
		Map   map[string]countItem
		Pair  Pair
	}
	defaults := func() Record {
		return Record{
			Slice: []countItem{{10}, {20}, {30}},
			Array: [3]countItem{{10}, {20}, {30}},
			Map:   map[string]countItem{"kept": {12}},
			Pair:  Pair{countItem{10}, countItem{20}},
		}
	}
	errFirst := errors.New("negative count")
	for _, input := range []string{
		"slice: [{count: -1}, {count: bad}, {count: 3}]",
		"array: [{count: -1}, {count: bad}, {count: 3}]",
		"map: {first: {count: -1}, second: {count: bad}}",
		"pair: {first: {count: -1}, second: {count: bad}}",
	} {
		out := defaults()
		err := yaml.UnmarshalWithOptions([]byte(input), &out, yaml.Validator(countValidator{errFirst}))
		if err != errFirst || !reflect.DeepEqual(out, defaults()) {
			t.Errorf("%s: got %+v, %v; want defaults and first validation error", input, out, err)
		}
	}
	var out Record
	err := yaml.UnmarshalWithOptions([]byte("slice: [{count: -1}, {count: -2}, {count: 3}]"), &out, yaml.Validator(countValidator{errFirst}))
	if err != errFirst || !reflect.DeepEqual(out.Slice, []countItem{{-1}, {-2}, {3}}) {
		t.Errorf("validation only: %+v, %v", out, err)
	}
}
