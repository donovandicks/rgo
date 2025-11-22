//go:build unit

package jsonpath_test

import (
	"encoding/json"
	"testing"

	"github.com/donovandicks/rgo/server/internal/jsonpath"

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
		"single element": {
			path:     "root",
			expected: []string{"root"},
		},
		"multiple array accesses": {
			path:     "matrix[0][1]",
			expected: []string{"matrix", "[0]", "[1]"},
		},
		"double-digit array index": {
			path:     "items[42]",
			expected: []string{"items", "[42]"},
		},
		"array access at start": {
			path:     "[0].id",
			expected: []string{"[0]", "id"},
		},
		"deeply nested path": {
			path:     "a.b.c.d.e.f",
			expected: []string{"a", "b", "c", "d", "e", "f"},
		},
		"complex nested arrays": {
			path:     "root.items[5].nested[10].value",
			expected: []string{"root", "items", "[5]", "nested", "[10]", "value"},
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
	},
	"matrix": [[1, 2, 3], [4, 5, 6]],
	"nested": {
		"level1": {
			"level2": {
				"level3": {
					"value": "deep"
				}
			}
		}
	},
	"users": [
		{"name": "Alice", "scores": [90, 85, 88]},
		{"name": "Bob", "scores": [75, 80, 82]}
	],
	"root": "top-level"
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
		"nested arrays": {
			path:     "matrix[1][2]",
			expected: float64(6),
		},
		"deeply nested object": {
			path:     "nested.level1.level2.level3.value",
			expected: "deep",
		},
		"array of objects with nested arrays": {
			path:     "users[1].scores[0]",
			expected: float64(75),
		},
		"single key access": {
			path:     "root",
			expected: "top-level",
		},
		"missing nested key": {
			path:          "a.b.d",
			expectMissing: true,
		},
		"out of bounds array": {
			path:          "items[10]",
			expectMissing: true,
		},
		"array access on non-array": {
			path:          "root[0]",
			expectMissing: true,
		},
		"key access on array": {
			path:          "items.field",
			expectMissing: true,
		},
		"complex path with multiple arrays": {
			path:     "users[0].scores[2]",
			expected: float64(88),
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			t.Parallel()

			actual, found := jsonpath.Resolve(tc.path, data)
			if !tc.expectMissing {
				assert.Equal(t, tc.expected, actual, "failed to find path %s", tc.path)
			} else {
				assert.False(t, found, "unexpectedly found value for path %s", tc.path)
			}
		})
	}
}
