package apirules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/donovandicks/rgo/internal/ai"
	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/internal/o11y"
	"github.com/donovandicks/rgo/internal/workers"
	apierr "github.com/donovandicks/rgo/pkg/api/errors"
	"github.com/donovandicks/rgo/pkg/rules"

	"github.com/danielgtaylor/huma/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

var (
	EvalResultCounter, _     = o11y.Meter.Int64Counter("rule_evaluation_results_total")
	EvalLatencyHist, _       = o11y.Meter.Float64Histogram("rule_eval_latency_ms", metric.WithDescription("Rule evaluation latency in milliseconds"))
	EvalErrorCounter, _      = o11y.Meter.Int64Counter("rule_evaluation_errors_total", metric.WithDescription("Total rule evaluation errors"))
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

func (r *RulesRoute) evaluate(ctx context.Context, data map[string]any, explain bool, rules <-chan *rules.Rule, results chan<- *EvaluateResult) {
	for rule := range rules {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Create span for this evaluation
		ctx, span := o11y.Tracer.Start(ctx, "evaluate_rule")
		
		start := time.Now()
		result := &EvaluateResult{}

		// Get rule ID for low-cardinality metrics
		ruleID := rule.ID
		if ruleID == "" {
			ruleID = rule.GenerateHash()[:12]
		}

		// Add span attributes
		span.SetAttributes(
			attribute.String("rule.id", ruleID),
			attribute.String("rule.name", rule.Name),
			attribute.Bool("explain.enabled", explain),
		)

		// Evaluate the rule
		passed, outcome := rule.Eval(data)
		result.Passed = passed
		if outcome != nil {
			result.Outcome = outcome
		}

		// Record span attributes for result
		span.SetAttributes(
			attribute.Bool("evaluation.passed", passed),
			attribute.Bool("outcome.present", outcome != nil),
		)

		// Record metrics with low-cardinality labels
		metricAttrs := metric.WithAttributes(
			attribute.String("rule_id", ruleID),
			attribute.Bool("explain_enabled", explain),
			attribute.Bool("passed", passed),
		)
		EvalResultCounter.Add(ctx, 1, metricAttrs)

		// Handle AI explanation if requested
		if r.explainer != nil && explain {
			explainStart := time.Now()
			explanation, err := r.ExplainRuleResult(ctx, rule, data, result.Passed)
			explainDuration := time.Since(explainStart).Milliseconds()
			
			if err != nil {
				slog.ErrorContext(ctx, "failed to explain eval result", "error", err)
				explanation = "Could not explain conclusion"
				
				// Record explanation error
				EvalErrorCounter.Add(ctx, 1, metric.WithAttributes(
					attribute.String("error_type", "ai_explanation_failed"),
				))
				span.RecordError(err)
			} else {
				// Record explanation latency
				ExplanationLatencyHist.Record(ctx, float64(explainDuration))
				span.SetAttributes(attribute.Float64("explain.latency_ms", float64(explainDuration)))
			}
			result.Explanation = &explanation
		}

		duration := time.Since(start).Microseconds()
		latencyMs := float64(duration) / float64(1000) // Convert to milliseconds
		result.Latency = latencyMs

		// Record evaluation latency histogram
		EvalLatencyHist.Record(ctx, latencyMs, metricAttrs)
		
		// Add latency to span
		span.SetAttributes(attribute.Float64("evaluation.latency_ms", latencyMs))

		r.events <- workers.EvalEvent{
			Rule:         rule,
			Result:       result.Passed,
			Explanation:  result.Explanation,
			LatencyMicro: duration,
		}
		
		span.End()
		results <- result
	}
}

// EvaluateRule evaluates one or more rules against a single input object.
func (r *RulesRoute) EvaluateRule(ctx context.Context, input *EvaluateRuleInput) (*EvaluateRuleOutput, error) {
	resp := &EvaluateRuleOutput{}

	rules := make(chan *rules.Rule, len(input.Body.Rules))
	results := make(chan *EvaluateResult, len(input.Body.Rules))

	for w := 1; w <= runtime.GOMAXPROCS(-1); w++ {
		go r.evaluate(ctx, input.Body.Data, input.Explain, rules, results)
	}

	for _, rule := range input.Body.Rules {
		rules <- &rule
	}
	close(rules)

	for i := 1; i <= len(input.Body.Rules); i++ {
		resp.Body.Results = append(resp.Body.Results, <-results)
	}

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

// SaveRule stores the given rule in the database.
func (r *RulesRoute) SaveRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
	orm, err := input.Body.Rule.ToORM()
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid Rule")
	}

	if err = gorm.G[db.Rule](r.db).Create(ctx, orm); err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &SaveRuleOutput{}
	resp.Body.ID = orm.ID
	return resp, nil
}

// ListRules returns rules currently stored in the database.
func (r *RulesRoute) ListRules(ctx context.Context, _ *ListRuleInput) (*ListRuleOutput, error) {
	var results []db.Rule
	err := r.db.Unscoped().WithContext(ctx).Model(&results).Find(&results).Error
	if err != nil {
		return nil, apierr.NewInternalServerError(ctx, err)
	}

	resp := &ListRuleOutput{}
	resp.Body.Rules = make([]*rules.Rule, len(results))
	for i, ruleORM := range results {
		ruleDTO, err := rules.FromORM(&ruleORM)
		if err != nil {
			return nil, apierr.NewInternalServerError(ctx, err)
		}

		resp.Body.Rules[i] = ruleDTO
	}

	return resp, nil
}

// GetRule retrieves a rule from the database by the given ID.
func (r *RulesRoute) GetRule(ctx context.Context, input *GetRuleInput) (*GetRuleOutput, error) {
	var ruleORM db.Rule
	err := r.db.Unscoped().WithContext(ctx).Where(&db.Rule{ID: input.ID}).First(&ruleORM).Error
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
	filter := db.Rule{ID: input.ID}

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
