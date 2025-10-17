//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/pkg/rules"

	"github.com/stretchr/testify/assert"
)

func TestOperations_strings(t *testing.T) {
	cases := map[string]struct {
		op       rules.OpName
		a        any
		b        any
		expected bool
	}{
		"OpEquals true": {
			op:       "equals",
			a:        "test",
			b:        "test",
			expected: true,
		},
		"OpEquals false": {
			op:       "equals",
			a:        "test",
			b:        "not test",
			expected: false,
		},
		"OpNotEquals true": {
			op:       "notEquals",
			a:        "test",
			b:        "not test",
			expected: true,
		},
		"OpNotEquals false": {
			op:       "notEquals",
			a:        "test",
			b:        "test",
			expected: false,
		},
		"OpOneOf true": {
			op:       "oneOf",
			a:        "a",
			b:        []any{"a", "b", "c"},
			expected: true,
		},
		"OpOneOf false": {
			op:       "oneOf",
			a:        "a",
			b:        []any{"d", "e", "f"},
			expected: false,
		},
		"OpAllOf true": {
			op:       "allOf",
			a:        "a",
			b:        []any{"a", "a", "a"},
			expected: true,
		},
		"OpAllOf false": {
			op:       "allOf",
			a:        "a",
			b:        []any{"a", "e", "f"},
			expected: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			actual := rules.Ops[tc.op](tc.a, tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
