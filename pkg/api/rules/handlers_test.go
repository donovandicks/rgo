package apirules_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/donovandicks/rgo/internal/ai"
	"github.com/donovandicks/rgo/internal/workers"
	apirules "github.com/donovandicks/rgo/pkg/api/rules"
	"github.com/donovandicks/rgo/pkg/rules"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type mockExplainer struct {
	mock.Mock
}

func (m *mockExplainer) Run(ctx context.Context, prompt string) (string, error) {
	args := m.Called(ctx, prompt)
	return args.String(0), args.Error(1)
}

func (m *mockExplainer) Model() string {
	return "test-model"
}

func (m *mockExplainer) Name() string {
	return "test-explainer"
}

func (m *mockExplainer) Provider() ai.Provider {
	return "test-provider"
}

func TestEvaluate_MetricsRecording(t *testing.T) {
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	// Reinitialize metrics with test meter provider
	testMeter := provider.Meter("github.com/donovandicks/rgo")
	apirules.EvalResultCounter, _ = testMeter.Int64Counter("rule_evaluation_results_total")
	apirules.EvalLatencyHist, _ = testMeter.Float64Histogram("rule_eval_latency_ms")
	apirules.EvalErrorCounter, _ = testMeter.Int64Counter("rule_evaluation_errors_total")
	apirules.ExplanationLatencyHist, _ = testMeter.Float64Histogram("rule_explanation_latency_ms")

	cases := map[string]struct {
		rule            *rules.Rule
		data            map[string]any
		explain         bool
		expectedPass    bool
		setupMock       func(*mockExplainer)
		expectError     bool
		validateMetrics func(t *testing.T, rm *metricdata.ResourceMetrics)
	}{
		"successful evaluation without explanation": {
			rule: &rules.Rule{
				ID:   "test-rule-123",
				Name: "Test Rule",
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "status",
						Operation: "equals",
						TestValue: "active",
					},
				},
			},
			data:         map[string]any{"status": "active"},
			explain:      false,
			expectedPass: true,
			validateMetrics: func(t *testing.T, rm *metricdata.ResourceMetrics) {
				// Verify counter was incremented
				var counter *metricdata.Metrics
				for _, sm := range rm.ScopeMetrics {
					for i := range sm.Metrics {
						if sm.Metrics[i].Name == "rule_evaluation_results_total" {
							counter = &sm.Metrics[i]
							break
						}
					}
				}
				assert.NotNil(t, counter, "counter metric should exist")
				
				sum := counter.Data.(metricdata.Sum[int64])
				assert.Len(t, sum.DataPoints, 1)
				assert.Equal(t, int64(1), sum.DataPoints[0].Value)

				// Verify attributes
				attrs := sum.DataPoints[0].Attributes.ToSlice()
				attrMap := make(map[string]any)
				for _, attr := range attrs {
					attrMap[string(attr.Key)] = attr.Value.AsInterface()
				}
				assert.Equal(t, "test-rule-123", attrMap["rule_id"])
				assert.Equal(t, false, attrMap["explain_enabled"])
				assert.Equal(t, true, attrMap["passed"])
			},
		},
		"evaluation with explanation success": {
			rule: &rules.Rule{
				ID:   "test-rule-456",
				Name: "Test Rule With Explanation",
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "type",
						Operation: "equals",
						TestValue: "premium",
					},
				},
			},
			data:         map[string]any{"type": "premium"},
			explain:      true,
			expectedPass: true,
			setupMock: func(m *mockExplainer) {
				m.On("Run", mock.Anything, mock.Anything).Return("This rule checks if type is premium", nil)
			},
			validateMetrics: func(t *testing.T, rm *metricdata.ResourceMetrics) {
				// Find explanation histogram
				var explainHist *metricdata.Metrics
				for _, sm := range rm.ScopeMetrics {
					for i := range sm.Metrics {
						if sm.Metrics[i].Name == "rule_explanation_latency_ms" {
							explainHist = &sm.Metrics[i]
							break
						}
					}
				}
				assert.NotNil(t, explainHist, "explanation histogram should exist")
				
				hist := explainHist.Data.(metricdata.Histogram[float64])
				assert.Len(t, hist.DataPoints, 1)
				assert.Greater(t, hist.DataPoints[0].Count, uint64(0))
			},
		},
		"evaluation with explanation failure": {
			rule: &rules.Rule{
				ID:   "test-rule-789",
				Name: "Test Rule With Failed Explanation",
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "status",
						Operation: "equals",
						TestValue: "active",
					},
				},
			},
			data:         map[string]any{"status": "active"},
			explain:      true,
			expectedPass: true,
			setupMock: func(m *mockExplainer) {
				m.On("Run", mock.Anything, mock.Anything).Return("", errors.New("AI service unavailable"))
			},
			expectError: true,
			validateMetrics: func(t *testing.T, rm *metricdata.ResourceMetrics) {
				// Verify error counter was incremented
				var errorCounter *metricdata.Metrics
				for _, sm := range rm.ScopeMetrics {
					for i := range sm.Metrics {
						if sm.Metrics[i].Name == "rule_evaluation_errors_total" {
							errorCounter = &sm.Metrics[i]
							break
						}
					}
				}
				assert.NotNil(t, errorCounter, "error counter should exist")
				
				sum := errorCounter.Data.(metricdata.Sum[int64])
				assert.Len(t, sum.DataPoints, 1)
				assert.Equal(t, int64(1), sum.DataPoints[0].Value)

				// Verify error type attribute
				attrs := sum.DataPoints[0].Attributes.ToSlice()
				attrMap := make(map[string]any)
				for _, attr := range attrs {
					attrMap[string(attr.Key)] = attr.Value.AsInterface()
				}
				assert.Equal(t, "ai_explanation_failed", attrMap["error_type"])
			},
		},
		"rule without ID generates hash": {
			rule: &rules.Rule{
				Name: "Test Rule Without ID",
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "status",
						Operation: "equals",
						TestValue: "active",
					},
				},
			},
			data:         map[string]any{"status": "active"},
			explain:      false,
			expectedPass: true,
			validateMetrics: func(t *testing.T, rm *metricdata.ResourceMetrics) {
				// Verify counter uses generated hash as rule_id
				var counter *metricdata.Metrics
				for _, sm := range rm.ScopeMetrics {
					for i := range sm.Metrics {
						if sm.Metrics[i].Name == "rule_evaluation_results_total" {
							counter = &sm.Metrics[i]
							break
						}
					}
				}
				assert.NotNil(t, counter, "counter metric should exist")
				
				sum := counter.Data.(metricdata.Sum[int64])
				assert.Len(t, sum.DataPoints, 1)

				// Verify rule_id exists and is 12 characters (hash prefix)
				attrs := sum.DataPoints[0].Attributes.ToSlice()
				attrMap := make(map[string]any)
				for _, attr := range attrs {
					attrMap[string(attr.Key)] = attr.Value.AsInterface()
				}
				ruleID, ok := attrMap["rule_id"].(string)
				assert.True(t, ok)
				assert.Equal(t, 12, len(ruleID))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Reset metrics between tests
			reader = metric.NewManualReader()
			provider = metric.NewMeterProvider(metric.WithReader(reader))
			otel.SetMeterProvider(provider)
			testMeter := provider.Meter("github.com/donovandicks/rgo")
			apirules.EvalResultCounter, _ = testMeter.Int64Counter("rule_evaluation_results_total")
			apirules.EvalLatencyHist, _ = testMeter.Float64Histogram("rule_eval_latency_ms")
			apirules.EvalErrorCounter, _ = testMeter.Int64Counter("rule_evaluation_errors_total")
			apirules.ExplanationLatencyHist, _ = testMeter.Float64Histogram("rule_explanation_latency_ms")

			events := make(chan workers.EvalEvent, 10)
			route := &apirules.RulesRoute{}

			if tc.explain {
				mockExp := new(mockExplainer)
				if tc.setupMock != nil {
					tc.setupMock(mockExp)
				}
				route.SetExplainer(mockExp)
			}

			ctx := context.Background()
			rulesChan := make(chan *rules.Rule, 1)
			resultsChan := make(chan *apirules.EvaluateResult, 1)

			go route.Evaluate(ctx, tc.data, tc.explain, rulesChan, resultsChan, events)

			rulesChan <- tc.rule
			close(rulesChan)

			result := <-resultsChan
			assert.Equal(t, tc.expectedPass, result.Passed)

			if tc.explain && tc.expectError {
				assert.NotNil(t, result.Explanation)
				assert.Equal(t, "Could not explain conclusion", *result.Explanation)
			}

			// Collect metrics
			var rm metricdata.ResourceMetrics
			err := reader.Collect(ctx, &rm)
			assert.NoError(t, err)

			// Validate metrics
			if tc.validateMetrics != nil {
				tc.validateMetrics(t, &rm)
			}

			// Verify latency histogram exists
			var latencyHist *metricdata.Metrics
			for _, sm := range rm.ScopeMetrics {
				for i := range sm.Metrics {
					if sm.Metrics[i].Name == "rule_eval_latency_ms" {
						latencyHist = &sm.Metrics[i]
						break
					}
				}
			}
			assert.NotNil(t, latencyHist, "latency histogram should exist")

			close(events)
		})
	}
}

func TestEvaluate_ContextCancellation(t *testing.T) {
	events := make(chan workers.EvalEvent, 10)
	route := &apirules.RulesRoute{}

	ctx, cancel := context.WithCancel(context.Background())
	
	rulesChan := make(chan *rules.Rule, 10)
	resultsChan := make(chan *apirules.EvaluateResult, 10)

	// Add multiple rules to the channel
	for i := 0; i < 5; i++ {
		rulesChan <- &rules.Rule{
			ID:   "test-rule",
			Name: "Test Rule",
			Graph: &rules.Node{
				Condition: rules.Condition{
					Attribute: "status",
					Operation: "equals",
					TestValue: "active",
				},
			},
		}
	}

	go route.Evaluate(ctx, map[string]any{"status": "active"}, false, rulesChan, resultsChan, events)

	// Cancel context immediately
	cancel()
	close(rulesChan)

	// Give a moment for goroutine to exit
	time.Sleep(50 * time.Millisecond)

	// Should have fewer than 5 results because context was cancelled
	resultsCount := 0
	for {
		select {
		case <-resultsChan:
			resultsCount++
		case <-time.After(100 * time.Millisecond):
			assert.Less(t, resultsCount, 5, "should have stopped processing after context cancellation")
			close(events)
			return
		}
	}
}

func TestEvaluate_LatencyRecording(t *testing.T) {
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	testMeter := provider.Meter("github.com/donovandicks/rgo")
	apirules.EvalResultCounter, _ = testMeter.Int64Counter("rule_evaluation_results_total")
	apirules.EvalLatencyHist, _ = testMeter.Float64Histogram("rule_eval_latency_ms")
	apirules.EvalErrorCounter, _ = testMeter.Int64Counter("rule_evaluation_errors_total")

	events := make(chan workers.EvalEvent, 10)
	route := &apirules.RulesRoute{}

	rule := &rules.Rule{
		ID:   "latency-test",
		Name: "Latency Test Rule",
		Graph: &rules.Node{
			Condition: rules.Condition{
				Attribute: "status",
				Operation: "equals",
				TestValue: "active",
			},
		},
	}

	ctx := context.Background()
	rulesChan := make(chan *rules.Rule, 1)
	resultsChan := make(chan *apirules.EvaluateResult, 1)

	go route.Evaluate(ctx, map[string]any{"status": "active"}, false, rulesChan, resultsChan, events)

	rulesChan <- rule
	close(rulesChan)

	result := <-resultsChan
	
	// Verify latency was recorded in result
	assert.Greater(t, result.Latency, float64(0))

	// Collect metrics
	var rm metricdata.ResourceMetrics
	err := reader.Collect(ctx, &rm)
	assert.NoError(t, err)

	// Find and validate latency histogram
	var latencyHist *metricdata.Metrics
	for _, sm := range rm.ScopeMetrics {
		for i := range sm.Metrics {
			if sm.Metrics[i].Name == "rule_eval_latency_ms" {
				latencyHist = &sm.Metrics[i]
				break
			}
		}
	}
	
	assert.NotNil(t, latencyHist, "latency histogram should exist")
	hist := latencyHist.Data.(metricdata.Histogram[float64])
	assert.Len(t, hist.DataPoints, 1)
	assert.Equal(t, uint64(1), hist.DataPoints[0].Count)
	assert.Greater(t, hist.DataPoints[0].Sum, float64(0))

	close(events)
}
