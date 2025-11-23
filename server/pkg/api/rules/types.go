package apirules

import (
	"time"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/pkg/rules"
)

type FormatRuleInput struct {
	Format string `query:"format" enum:"json,yaml"`
	Body   struct {
		Rule rules.Rule `json:"rule"`
	}
}

type FormatRuleOutput struct {
	Body struct {
		Rule string `json:"rule"`
	}
}

type EvaluateRuleInput struct {
	Explain bool `query:"explain"`
	Body    struct {
		Rules []rules.Rule   `json:"rules"`
		Data  map[string]any `json:"data"`
	}
}

type EvaluateResult struct {
	RuleID      string            `json:"ruleId"`                // The Rule ID that was evaluated
	RuleName    string            `json:"ruleName"`              // The Rule Name that was evaluated
	Passed      bool              `json:"passed"`                // Whether the rule matched on the input data.
	Outcome     *rules.Outcome    `json:"outcome,omitempty"`     // Outcomes of the evaluation, determined by the rule.
	Latency     float64           `json:"latency"`               // Operation latency in milliseconds.
	Explanation *string           `json:"explanation,omitempty"` // The generated result explanation, if present.
	Errors      *[]string         `json:"errors,omitempty"`      // Any errors that occurred during evaluation.
	Traces      []rules.EvalTrace `json:"traces,omitempty"`
}

type EvaluateRuleOutput struct {
	Body struct {
		Results []EvaluateResult `json:"results"`
	}
}

type EvaluateRuleByIDInput struct {
	RuleID string `path:"id" minLength:"12" maxLength:"12"`
	Body   struct {
		Data map[string]any `json:"data"`
	}
}

type EvaluateRuleByIDOutput struct {
	Body struct {
		Result EvaluateResult `json:"result"`
	}
}

type ExplainRuleInput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

type ExplainRuleOutput struct {
	Body struct {
		Explanation string `json:"explanation"`
	}
}

type GenerateRuleInput struct {
	Body struct {
		Prompt string `json:"prompt"`
	}
}

type GenerateRuleOutput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

type ValidateRuleInput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

type ValidateRuleOutput struct {
	Body struct {
		Valid bool `json:"valid"`
	}
}

type SaveRuleInput struct {
	Body struct {
		Rule rules.Rule `json:"rule"`
	}
}

type SaveRuleOutput struct {
	Body struct {
		ID string `json:"id" minLength:"12" maxLength:"12"`
	}
}

type ListRuleInput struct {
	// TODO: Add filters
}

type ListRuleOutput struct {
	Body struct {
		Rules []*rules.Rule `json:"rules"`
	}
}

type GetRuleInput struct {
	ID string `path:"id" minLength:"12" maxLength:"12"`
}

type GetRuleOutput struct {
	Body struct {
		Rule *rules.Rule `json:"rule"`
	}
}

type DisableRuleInput struct {
	ID        string `path:"id" minLength:"12" maxLength:"12"`
	Permanent bool   `query:"permanent" doc:"Permanently disabling a rule is a hard deletion from the database" required:"false"`
}

type DisableRuleOutput struct {
	Body struct {
		Disabled bool `json:"disabled"`
	}
}

type GetRuleStatsInput struct {
	ID string `path:"id" minLength:"12" maxLength:"12"`
	// TODO: Add time window filtering
}

// Stat holds a truncated set of data from an Aggregate.
// TODO: Move this type to a domain layer in between
type Stat struct {
	WindowStart    string  `json:"windowStart"`
	WindowEnd      string  `json:"windowEnd"`
	ExecCount      int     `json:"execCount"`
	PassCount      int     `json:"passCount"`
	FailCount      int     `json:"failCount"`
	AverageLatency float64 `json:"averageLatency"`
}

func (s *Stat) FromORM(orm db.Aggregate) *Stat {
	s.WindowStart = orm.WindowStart.Format(time.RFC3339)
	s.WindowEnd = orm.WindowEnd.Format(time.RFC3339)
	s.ExecCount = orm.ExecCount
	s.PassCount = orm.PassCount
	s.FailCount = orm.FailCount
	s.AverageLatency = orm.AverageLatency
	return s
}

type GetRuleStatsOutput struct {
	Body struct {
		Stats []Stat `json:"stats"`
	}
}
