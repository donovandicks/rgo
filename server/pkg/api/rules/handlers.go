package apirules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/donovandicks/rgo/server/internal/ai"
	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/internal/o11y"
	"github.com/donovandicks/rgo/server/internal/utils"
	"github.com/donovandicks/rgo/server/internal/workers"
	apierr "github.com/donovandicks/rgo/server/pkg/api/errors"
	"github.com/donovandicks/rgo/server/pkg/rules"

	"github.com/danielgtaylor/huma/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"gopkg.in/yaml.v3"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var (
	EvalResultCounter, _      = o11y.Meter.Int64Counter("rule_evaluation_results_total")
	EvalLatencyHist, _        = o11y.Meter.Float64Histogram("rule_eval_latency_ms", metric.WithDescription("Rule evaluation latency in milliseconds"))
	EvalErrorCounter, _       = o11y.Meter.Int64Counter("rule_evaluation_errors_total", metric.WithDescription("Total rule evaluation errors"))
	ExplanationLatencyHist, _ = o11y.Meter.Float64Histogram("rule_explanation_latency_ms", metric.WithDescription("AI explanation latency in milliseconds"))
)

var formatters = map[string]func(v any) ([]byte, error){
	"json": json.Marshal,
	"yaml": yaml.Marshal,
}

// FormatRule serializes a given rule graph in the desired format (JSON|YAML).
func FormatRule(ctx context.Context, input *FormatRuleInput) (*FormatRuleOutput, error) {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("format", input.Format))

	resp := &FormatRuleOutput{}

	marshaler, ok := formatters[input.Format]
	if !ok {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Invalid format: '%s'", input.Format))
	}

	data, err := marshaler(input.Body.Rule)
	if err != nil {
		return nil, err
	}
	resp.Body.Rule = string(data)
	return resp, nil
}

func (r *RulesRoute) evalRule(ctx context.Context, data map[string]any, explain bool, rule *rules.Rule) *EvaluateResult {
	span := trace.SpanFromContext(ctx)
	start := time.Now()
	result := &EvaluateResult{RuleName: rule.Name}

	ruleID := rule.ID
	if ruleID == nil || ruleID.String() == "" {
		ruleID = utils.NewUUIDPtr()
	}
	result.RuleID = *ruleID
	attrKey := func(name string) string { return fmt.Sprintf("results[%s].%s", ruleID, name) }

	evalResult := rule.Eval(ctx, data)
	result.Passed = evalResult.Passed
	result.Outcome = evalResult.Outcome
	result.Traces = evalResult.Traces

	metricAttrs := metric.WithAttributes(
		attribute.String("rule_id", ruleID.String()),
		attribute.Bool("explain_enabled", explain),
		attribute.Bool("passed", result.Passed),
	)
	EvalResultCounter.Add(ctx, 1, metricAttrs)

	if r.explainer != nil && explain {
		explainStart := time.Now()
		explanation, err := r.ExplainRuleResult(ctx, rule, data, result.Passed)
		explainDuration := time.Since(explainStart).Milliseconds()

		if err != nil {
			slog.ErrorContext(ctx, "failed to explain eval result", "error", err)
			explanation = "Could not explain conclusion"

			EvalErrorCounter.Add(ctx, 1, metric.WithAttributes(
				attribute.String("error_type", "ai_explanation_failed"),
			))
			span.RecordError(err)
		} else {
			ExplanationLatencyHist.Record(ctx, float64(explainDuration))
			span.SetAttributes(attribute.Float64(attrKey("explanations.latency_ms"), float64(explainDuration)))
		}
		result.Explanation = &explanation
	}

	duration := time.Since(start).Microseconds()
	latencyMs := float64(duration) / float64(1000) // Convert to milliseconds
	result.Latency = latencyMs

	EvalLatencyHist.Record(ctx, latencyMs, metricAttrs)

	slog.DebugContext(ctx, "evaluated rule", "ruleId", ruleID, "ruleName", rule.Name, "result", result.Passed, "latency", latencyMs)
	r.events <- workers.EvalEvent{
		Rule:         rule,
		Result:       result.Passed,
		Explanation:  result.Explanation,
		LatencyMicro: duration,
	}

	span.SetAttributes(
		attribute.Bool(attrKey("explain.enabled"), explain),
		attribute.String(attrKey("rule.id"), ruleID.String()),
		attribute.String(attrKey("rule.name"), rule.Name),
		attribute.Bool(attrKey("evaluation.passed"), result.Passed),
		attribute.Float64(attrKey("evluation.latency_ms"), result.Latency),
		attribute.Bool(attrKey("outcome.present"), result.Outcome != nil),
	)
	return result
}

func (r *RulesRoute) evaluate(ctx context.Context, data map[string]any, explain bool, rules <-chan *rules.Rule, results chan<- *EvaluateResult) {
	for rule := range rules {
		select {
		case <-ctx.Done():
			return
		default:
		}

		results <- r.evalRule(ctx, data, explain, rule)
	}
}

// EvaluateRules evaluates one or more rules against a single input object.
func (r *RulesRoute) EvaluateRules(ctx context.Context, input *EvaluateRuleInput) (*EvaluateRuleOutput, error) {
	resp := &EvaluateRuleOutput{}

	// TODO: Experiment with what's optimal here. The overhead for the WaitGroup and channels
	// is probably not worth it for small batches of rules.
	if len(input.Body.Rules) == 1 {
		result := r.evalRule(ctx, input.Body.Data, input.Explain, &input.Body.Rules[0])
		resp.Body.Results = append(resp.Body.Results, *result)
		return resp, nil
	}

	rules := make(chan *rules.Rule, len(input.Body.Rules))
	results := make(chan *EvaluateResult, len(input.Body.Rules))

	go func() {
		for _, rule := range input.Body.Rules {
			rules <- &rule
		}
		close(rules)
	}()

	var wg sync.WaitGroup
	for w := 1; w <= runtime.GOMAXPROCS(-1); w++ {
		wg.Go(func() {
			r.evaluate(ctx, input.Body.Data, input.Explain, rules, results)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		resp.Body.Results = append(resp.Body.Results, *result)
	}

	return resp, nil
}

// EvaluateRuleByID evaluates an individual rule retrieved from the database by its ID.
func (r *RulesRoute) EvaluateRuleByID(ctx context.Context, input *EvaluateRuleByIDInput) (*EvaluateRuleByIDOutput, error) {
	found, err := r.GetRule(ctx, &GetRuleInput{ID: input.RuleID})
	if err != nil {
		return nil, err
	}
	rule := found.Body.Rule

	resp := &EvaluateRuleByIDOutput{}

	resp.Body.Result = *r.evalRule(ctx, input.Body.Data, false, rule)
	return resp, nil
}

// ExplainRuleResult asks an LLM to explain why a given result was reached from
// applying the rule to the data.
func (r *RulesRoute) ExplainRuleResult(ctx context.Context, rule *rules.Rule, data map[string]any, conclusion bool) (string, error) {
	ruleJSON, _ := json.Marshal(rule)
	dataJSON, _ := json.Marshal(data)

	prompt := new(ai.PromptBuilder).
		WithSystemMessage("Explain how the result is dervied from the given rule and input data.").
		WithIntroducer("This is the rule").
		WithCode(string(ruleJSON), "json").
		WithIntroducer("This is the input data").
		WithCode(string(dataJSON), "json").
		WithParagraph(fmt.Sprintf("The result was `%t`", conclusion)).
		Build()

	return r.explainer.Run(ctx, prompt)
}

// ExplainRule asks an LLM to explain in plain language what the given rule is
// intended to capture.
//
// TODO: Including context when explaining the rule will help the resulting
// explanation be more approachable to users.
//
// Contrived Example:
// <rule>
// { "attribute": "team", "operation": "equals", "testValue": "Gold Team" }
// </rule>
//
// Current explanations read like "this rule returns true if team is exactly equal to 'Gold Team'",
// which is naturally obvious. Context around what the 'Gold Team' is in an organization, what it
// does, or who is in it may lead to a more useful explanation. With embeddings now implemented, this
// should be possible with r.embedder.FindInsights.
func (r *RulesRoute) ExplainRule(ctx context.Context, input *ExplainRuleInput) (*ExplainRuleOutput, error) {
	resp := &ExplainRuleOutput{}

	if r.explainer == nil {
		return nil, huma.Error403Forbidden("AI features not enabled")
	}

	ruleJSON, _ := json.Marshal(input.Body.Rule)
	prompt := new(ai.PromptBuilder).
		WithSystemMessage("Explain what logic the given rule represents.").
		WithIntroducer("This is the rule").
		WithCode(string(ruleJSON), "json").
		Build()

	reason, err := r.explainer.Run(ctx, prompt)
	if err != nil {
		slog.ErrorContext(ctx, "explaining the meaning of the rule", "error", err)
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp.Body.Explanation = reason
	return resp, nil
}

// GenerateRule accepts a prompt from the user and forwards it to the LLM
// to generate a rule satisfying the described requirements.
func (r *RulesRoute) GenerateRule(ctx context.Context, input *GenerateRuleInput) (*GenerateRuleOutput, error) {
	if r.generator == nil {
		return nil, huma.Error403Forbidden("AI features not enabled")
	}

	pb := new(ai.PromptBuilder).
		WithSystemMessage("The user has provided the following request to generate a rule.").
		WithUserMessage(input.Body.Prompt)

	insights, err := r.embedder.FindInsights(ctx, input.Body.Prompt)
	if err != nil {
		slog.Debug("failed to query for insights", "error", err)
	}

	if len(insights) > 0 {
		trace.SpanFromContext(ctx).SetAttributes(attribute.Bool("found_insights", true))

		insightContents := []string{}
		for _, insight := range insights {
			insightContents = append(insightContents, insight.Content)
		}
		pb.WithIntroducer("We found the following insights related to this query:")
		pb.WithItems(insightContents...)
	}

	// TODO: Parameterize timeouts for agents
	ctx, cancel := context.WithTimeout(ctx, 1*time.Minute)
	defer cancel()
	ruleJSON, err := r.generator.Run(ctx, pb.Build())
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	var rule rules.Rule
	if err := json.Unmarshal([]byte(ruleJSON), &rule); err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &GenerateRuleOutput{}
	resp.Body.Rule = rule
	return resp, nil
}

// ValidateRule performs validation checks on a given rule, returning any errors encountered.
func ValidateRule(ctx context.Context, input *ValidateRuleInput) (*ValidateRuleOutput, error) {
	if err := input.Body.Rule.Validate(); err != nil {
		var verrs rules.ValidationErrors
		if ok := errors.As(err, &verrs); ok {
			return nil, huma.Error422UnprocessableEntity("Rule validation failed", verrs)
		}

		return nil, huma.Error400BadRequest("Invalid rule structure")
	}

	out := &ValidateRuleOutput{}
	out.Body.Valid = true
	return out, nil
}

// SaveRule stores the given rule in the database.
func (r *RulesRoute) SaveRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
	if err := input.Body.Rule.Validate(); err != nil {
		var verrs rules.ValidationErrors
		if ok := errors.As(err, &verrs); ok {
			return nil, huma.Error422UnprocessableEntity("Rule validation failed", verrs)
		}

		return nil, huma.Error400BadRequest("Invalid rule structure")
	}

	orm, err := input.Body.Rule.ToORM()
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid Rule")
	}

	if err = gorm.G[db.Rule](r.db).Create(ctx, orm); err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &SaveRuleOutput{}
	resp.Body.ID = orm.ID.String()
	return resp, nil
}

func (r *RulesRoute) UpdateRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
	if err := input.Body.Rule.Validate(); err != nil {
		var verrs rules.ValidationErrors
		if ok := errors.As(err, &verrs); ok {
			return nil, huma.Error422UnprocessableEntity("Rule validation failed", verrs)
		}

		return nil, huma.Error400BadRequest("Invalid rule structure")
	}

	orm, err := input.Body.Rule.ToORM()
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid Rule")
	}

	// TODO: Increment version
	if _, err = gorm.G[db.Rule](r.db).Updates(ctx, *orm); err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &SaveRuleOutput{}
	resp.Body.ID = orm.ID.String()
	return resp, nil
}

// ListRules returns rules currently stored in the database.
func (r *RulesRoute) ListRules(ctx context.Context, _ *ListRuleInput) (*ListRuleOutput, error) {
	var results []db.Rule
	err := r.db.Unscoped().WithContext(ctx).Model(&results).Find(&results).Error
	if err != nil {
		slog.ErrorContext(ctx, "failed to list database rules", "error", err)
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &ListRuleOutput{}
	resp.Body.Rules = make([]*rules.Rule, len(results))
	for i, ruleORM := range results {
		ruleDTO, err := rules.FromORM(&ruleORM)
		if err != nil {
			slog.ErrorContext(ctx, "failed to convert ORM rule to DTO", "error", err)
			return nil, apierr.NewInternalServerError(ctx, err)
		}

		resp.Body.Rules[i] = ruleDTO
	}

	return resp, nil
}

// GetRule retrieves a rule from the database by the given ID.
func (r *RulesRoute) GetRule(ctx context.Context, input *GetRuleInput) (*GetRuleOutput, error) {
	var ruleORM db.Rule
	err := r.db.Unscoped().
		WithContext(ctx).
		Where(&db.Rule{ID: datatypes.UUID(input.ID)}).
		First(&ruleORM).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Rule not found")
		}
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &GetRuleOutput{}
	ruleDTO, err := rules.FromORM(&ruleORM)
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}
	resp.Body.Rule = ruleDTO
	return resp, nil
}

// DisableRule soft-deletes a rule from the database, or removes it entirely if
// the permanent flag is set.
func (r *RulesRoute) DisableRule(ctx context.Context, input *DisableRuleInput) (*DisableRuleOutput, error) {
	filter := db.Rule{ID: datatypes.UUID(input.ID)}

	var err error
	if input.Permanent {
		err = r.db.Unscoped().WithContext(ctx).Where(&filter).Delete(&filter).Error
	} else {
		_, err = gorm.G[db.Rule](r.db).Where(&filter).Delete(ctx)
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Rule not found")
		}
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &DisableRuleOutput{}
	resp.Body.Disabled = true
	return resp, nil
}

func (r *RulesRoute) GetRuleStats(ctx context.Context, input *GetRuleStatsInput) (*GetRuleStatsOutput, error) {
	resp := &GetRuleStatsOutput{}

	filter := &db.Aggregate{RuleID: datatypes.UUID(input.ID)}
	results, err := gorm.G[db.Aggregate](r.db).Where(&filter).Find(ctx)
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	stats := make([]Stat, 0, len(results))
	for _, r := range results {
		stat := new(Stat)
		stats = append(stats, *stat.FromORM(r))
	}

	resp.Body.Stats = stats
	return resp, nil
}
