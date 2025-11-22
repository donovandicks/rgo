//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/pkg/rules"

	"github.com/stretchr/testify/assert"
)

func TestOperations_strings(t *testing.T) {
	t.Parallel()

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

func TestOperations_existsNotExists(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		op       rules.OpName
		a        any
		b        any
		expected bool
	}{
		"exists with non-nil value": {
			op:       rules.OpExists,
			a:        "value",
			b:        nil,
			expected: true,
		},
		"exists with nil value": {
			op:       rules.OpExists,
			a:        nil,
			b:        nil,
			expected: false,
		},
		"notExists with nil value": {
			op:       rules.OpNotExists,
			a:        nil,
			b:        nil,
			expected: true,
		},
		"notExists with non-nil value": {
			op:       rules.OpNotExists,
			a:        "value",
			b:        nil,
			expected: false,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := rules.Ops[tc.op](tc.a, tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestOperations_nilAndTypeMismatches(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		op       rules.OpName
		a        any
		b        any
		expected bool
	}{
		"equals nil nil": {
			op:       rules.OpEquals,
			a:        nil,
			b:        nil,
			expected: true,
		},
		"equals nil string": {
			op:       rules.OpEquals,
			a:        nil,
			b:        "x",
			expected: false,
		},
		"notEquals nil nil": {
			op:       rules.OpNotEquals,
			a:        nil,
			b:        nil,
			expected: false,
		},
		"notEquals nil string": {
			op:       rules.OpNotEquals,
			a:        nil,
			b:        "x",
			expected: true,
		},
		"equals string int": {
			op:       rules.OpEquals,
			a:        "1",
			b:        1,
			expected: false,
		},
		"notEquals string int": {
			op:       rules.OpNotEquals,
			a:        "1",
			b:        1,
			expected: true,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := rules.Ops[tc.op](tc.a, tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestOperations_arrayEdgeCases(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		op       rules.OpName
		a        any
		b        any
		expected bool
	}{
		"oneOf with non-slice": {
			op:       rules.OpOneOf,
			a:        "a",
			b:        "abc",
			expected: false,
		},
		"oneOf with empty slice": {
			op:       rules.OpOneOf,
			a:        "a",
			b:        []any{},
			expected: false,
		},
		"allOf with non-slice": {
			op:       rules.OpAllOf,
			a:        "a",
			b:        "abc",
			expected: false,
		},
		"allOf with empty slice": {
			op:       rules.OpAllOf,
			a:        "a",
			b:        []any{},
			expected: true,
		},
		"allOf with nil": {
			op:       rules.OpAllOf,
			a:        "a",
			b:        nil,
			expected: false,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := rules.Ops[tc.op](tc.a, tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestOperations_registryExists(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		op       rules.OpName
		expected bool
	}{
		"equals exists":    {rules.OpEquals, true},
		"notEquals exists": {rules.OpNotEquals, true},
		"oneOf exists":     {rules.OpOneOf, true},
		"allOf exists":     {rules.OpAllOf, true},
		"exists exists":    {rules.OpExists, true},
		"notExists exists": {rules.OpNotExists, true},
		"invalid op":       {"invalidOp", false},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := rules.Ops.Exists(tc.op)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestOperations_validation(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		op       rules.OpName
		a        any
		b        any
		expected bool
	}{
		"incomparable slice": {
			rules.OpEquals,
			[]string{"a", "b"},
			[]string{"a", "b"},
			false,
		},
		"incomparable map": {
			rules.OpEquals,
			map[string]int{"a": 1},
			map[string]int{"a": 1},
			false,
		},
		"incomparable func": {
			rules.OpEquals,
			func() bool { return true },
			func() bool { return true },
			false,
		},
		"comparable string": {
			rules.OpNotEquals,
			"a",
			"b",
			true,
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := rules.Ops[tc.op](tc.a, tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
