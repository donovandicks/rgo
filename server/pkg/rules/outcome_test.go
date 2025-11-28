//go:build unit

package rules_test

import (
	"context"
	"testing"

	"github.com/donovandicks/rgo/server/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func TestOutcome_Templatize(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		outcome  rules.Outcome
		data     map[string]any
		expected map[string][]string
	}{
		"single template": {
			outcome: rules.Outcome{
				Dynamic: map[string][]string{
					"groups": {"team-{{.team}}"},
				},
			},
			data: map[string]any{"team": "Gold"},
			expected: map[string][]string{
				"groups": {"team-Gold"},
			},
		},
		"multiple values": {
			outcome: rules.Outcome{
				Dynamic: map[string][]string{
					"groups": {"team-{{.team}}", "dept-{{.department}}"},
				},
			},
			data: map[string]any{"team": "Gold", "department": "Engineering"},
			expected: map[string][]string{
				"groups": {"team-Gold", "dept-Engineering"},
			},
		},
		"multiple keys": {
			outcome: rules.Outcome{
				Dynamic: map[string][]string{
					"groups": {"team-{{.team}}"},
					"roles":  {"role-{{.role}}"},
				},
			},
			data: map[string]any{"team": "Gold", "role": "Engineer"},
			expected: map[string][]string{
				"groups": {"team-Gold"},
				"roles":  {"role-Engineer"},
			},
		},
		"missing template key": {
			outcome: rules.Outcome{
				Dynamic: map[string][]string{
					"groups": {"team-{{.team}}"},
				},
			},
			data: map[string]any{},
			expected: map[string][]string{
				"groups": {"team-<no value>"},
			},
		},
		"kebabify template fn": {
			outcome: rules.Outcome{
				Dynamic: map[string][]string{
					"groups": {"team-{{ kebabify .team }}"},
				},
			},
			data: map[string]any{"team": "Gold Team"},
			expected: map[string][]string{
				"groups": {"team-gold-team"},
			},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			actual := tc.outcome.Templatize(context.Background(), tc.data)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestOutcome_validate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		outcome  rules.Outcome
		expected rules.ValidationErrors
	}{
		"valid outcome": {
			rules.Outcome{
				Static: map[string][]string{
					"groups": {"Engineering"},
				},
				Dynamic: map[string][]string{
					"groups": {"team-{{.team}}"},
				},
			},
			nil,
		},
		"invalid - empty key": {
			rules.Outcome{
				Static: map[string][]string{
					"": {"Engineering"},
				},
			},
			rules.ValidationErrors{{
				"$.outcome.static.<empty>",
				rules.CodeEmptyKey,
				"outcome map keys cannot be empty",
			}},
		},
		"invalid - empty values": {
			rules.Outcome{
				Static: map[string][]string{"groups": {}},
			},
			rules.ValidationErrors{{"$.outcome.static.groups", rules.CodeEmptyValues, "outcome values array cannot be empty"}},
		},
		"invalid - empty value": {
			rules.Outcome{
				Static: map[string][]string{"groups": {"group-A", ""}},
			},
			rules.ValidationErrors{{"$.outcome.static.groups[1]", rules.CodeEmptyValue, "outcome values cannot be empty"}},
		},
		"invalid - bad template": {
			rules.Outcome{
				Dynamic: map[string][]string{"groups": {"team-{{.team}"}},
			},
			rules.ValidationErrors{{"$.outcome.dynamic.groups[0]", rules.CodeInvalidTemplate, "invalid template: template: groups-0:1: bad character U+007D '}'"}},
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			var errors rules.ValidationErrors
			tc.outcome.Validate("$.outcome", &errors)

			if tc.expected == nil {
				assert.Nil(t, errors)
			} else {
				compareErrors(t, errors, tc.expected)
			}
		})
	}
}
