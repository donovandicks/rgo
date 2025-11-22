//go:build unit

package env_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/internal/env"
	"github.com/stretchr/testify/assert"
)

func TestGetEnvOr(t *testing.T) {
	cases := map[string]struct {
		varName  string
		varValue string
		fallback string
		expected string
	}{
		"gets value from env var": {
			varName:  "TEST_ENV_VAR",
			varValue: "TEST_ENV_VALUE",
			fallback: "FALLBACK_ENV_VALUE",
			expected: "TEST_ENV_VALUE",
		},
		"uses fallback for empty var": {
			varName:  "TEST_ENV_VAR",
			varValue: "",
			fallback: "FALLBACK_ENV_VALUE",
			expected: "FALLBACK_ENV_VALUE",
		},
		"uses fallback for missing key": {
			fallback: "FALLBACK_ENV_VALUE",
			expected: "FALLBACK_ENV_VALUE",
		},
	}

	for tname, tc := range cases {
		t.Run(tname, func(t *testing.T) {
			if tc.varName != "" {
				t.Setenv(tc.varName, tc.varValue)
			}

			actual := env.GetEnvOr(tc.varName, tc.fallback)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
