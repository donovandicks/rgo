//go:build unit

package rules_test

import (
	"testing"

	"github.com/donovandicks/rgo/pkg/rules"
	"github.com/stretchr/testify/assert"
)

func BenchmarkRuleEval(b *testing.B) {
	rule := rules.Rule{
		Graph: &rules.Node{
			Condition: rules.NewCondition("team", rules.OpEquals, "Gold Team"),
		},
	}

	data := map[string]any{"team": "Gold Team", "jobTitle": "Software Engineer"}

	var result bool
	for b.Loop() {
		result, _ = rule.Eval(data)
	}

	assert.True(b, result)
}
