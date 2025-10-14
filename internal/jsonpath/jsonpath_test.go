package jsonpath_test

import (
	"encoding/json"
	"testing"

	"github.com/donovandicks/rgo/internal/jsonpath"

	"github.com/stretchr/testify/assert"
)

func TestJSONPath_Parse(t *testing.T) {
	type TestCase struct {
		path     string
		expected []string
	}

	cases := map[string]TestCase{
		"basic dot-pathing": {
			path:     "a.b.c",
			expected: []string{"a", "b", "c"},
		},
		"basic arrary-access": {
			path:     "items[0]",
			expected: []string{"items", "[0]"},
		},
		"dot and array mixing": {
			path:     "data.items[0].id",
			expected: []string{"data", "items", "[0]", "id"},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := jsonpath.Parse(tc.path)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestJSONPath_Resolve(t *testing.T) {
	type TestCase struct {
		path          string
		expected      any
		expectMissing bool
	}

	var data map[string]any
	_ = json.Unmarshal(
		[]byte(`{
	"a": {
		"b": {
			"c": 1
		}
	},
	"items": [7],
	"data": {
		"values": [
			{ "id": "abc1234" }
		]
	}
}`), &data)

	cases := map[string]TestCase{
		"basic dot-pathing": {
			path:     "a.b.c",
			expected: float64(1),
		},
		"basic array-access": {
			path:     "items[0]",
			expected: float64(7),
		},
		"dot and array mixing": {
			path:     "data.values[0].id",
			expected: "abc1234",
		},
		"missing value": {
			path:          "x.y",
			expectMissing: true,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual, found := jsonpath.Resolve(tc.path, data)
			if !tc.expectMissing {
				assert.Equal(t, tc.expected, actual, "failed to find path %s", tc.path)
			} else {
				assert.False(t, found, "unexpectedly found value for path %s", tc.path)
			}
		})
	}
}
