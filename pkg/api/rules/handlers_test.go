package apirules_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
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

func setupTestMetrics() *metric.ManualReader {
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	testMeter := provider.Meter("github.com/donovandicks/rgo")
	apirules.EvalResultCounter, _ = testMeter.Int64Counter("rule_evaluation_results_total")
	apirules.EvalLatencyHist, _ = testMeter.Float64Histogram("rule_eval_latency_ms")
	apirules.EvalErrorCounter, _ = testMeter.Int64Counter("rule_evaluation_errors_total")
	apirules.ExplanationLatencyHist, _ = testMeter.Float64Histogram("rule_explanation_latency_ms")

	return reader
}

func findMetric(rm *metricdata.ResourceMetrics, name string) *metricdata.Metrics {
	for _, sm := range rm.ScopeMetrics {
		for i := range sm.Metrics {
			if sm.Metrics[i].Name == name {
				return &sm.Metrics[i]
			}
		}
	}
	return nil
}

func getMetricAttributes(dp metricdata.DataPoint[int64]) map[string]any {
	attrs := dp.Attributes.ToSlice()
	attrMap := make(map[string]any)
	for _, attr := range attrs {
		attrMap[string(attr.Key)] = attr.Value.AsInterface()
	}
	return attrMap
}

func TestEvaluate_MetricsRecording(t *testing.T) {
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
				counter := findMetric(rm, "rule_evaluation_results_total")
				assert.NotNil(t, counter, "counter metric should exist")

				sum := counter.Data.(metricdata.Sum[int64])
				assert.Len(t, sum.DataPoints, 1)
				assert.Equal(t, int64(1), sum.DataPoints[0].Value)

				attrs := getMetricAttributes(sum.DataPoints[0])
				assert.Equal(t, "test-rule-123", attrs["rule_id"])
				assert.Equal(t, false, attrs["explain_enabled"])
				assert.Equal(t, true, attrs["passed"])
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
				explainHist := findMetric(rm, "rule_explanation_latency_ms")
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
				errorCounter := findMetric(rm, "rule_evaluation_errors_total")
				assert.NotNil(t, errorCounter, "error counter should exist")

				sum := errorCounter.Data.(metricdata.Sum[int64])
				assert.Len(t, sum.DataPoints, 1)
				assert.Equal(t, int64(1), sum.DataPoints[0].Value)

				attrs := getMetricAttributes(sum.DataPoints[0])
				assert.Equal(t, "ai_explanation_failed", attrs["error_type"])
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
				counter := findMetric(rm, "rule_evaluation_results_total")
				assert.NotNil(t, counter, "counter metric should exist")

				sum := counter.Data.(metricdata.Sum[int64])
				attrs := getMetricAttributes(sum.DataPoints[0])
				ruleID, ok := attrs["rule_id"].(string)
				assert.True(t, ok)
				assert.Equal(t, 12, len(ruleID), "rule_id should be 12 char hash prefix")
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			reader := setupTestMetrics()
			events := make(chan workers.EvalEvent, 10)
			defer close(events)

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
			assert.Greater(t, result.Latency, float64(0), "latency should be recorded")

			if tc.explain && tc.expectError {
				assert.NotNil(t, result.Explanation)
				assert.Equal(t, "Could not explain conclusion", *result.Explanation)
			}

			var rm metricdata.ResourceMetrics
			err := reader.Collect(ctx, &rm)
			assert.NoError(t, err)

			if tc.validateMetrics != nil {
				tc.validateMetrics(t, &rm)
			}

			latencyHist := findMetric(&rm, "rule_eval_latency_ms")
			assert.NotNil(t, latencyHist, "latency histogram should exist")
		})
	}
}

func TestEvaluate_ContextCancellation(t *testing.T) {
	events := make(chan workers.EvalEvent, 10)
	defer close(events)

	route := &apirules.RulesRoute{}
	ctx, cancel := context.WithCancel(context.Background())

	rulesChan := make(chan *rules.Rule, 10)
	resultsChan := make(chan *apirules.EvaluateResult, 10)

	for range 5 {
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

	cancel()
	close(rulesChan)

	time.Sleep(50 * time.Millisecond)

	resultsCount := 0
	timeout := time.After(100 * time.Millisecond)
	for {
		select {
		case <-resultsChan:
			resultsCount++
		case <-timeout:
			assert.Less(t, resultsCount, 5, "should have stopped processing after context cancellation")
			return
		}
	}
}

func TestEvaluate_Integration(t *testing.T) {
	if os.Getenv("TEST_INTEGRATION") != "true" {
		t.Skip("skipping integration test")
	}

	active := true
	payload, _ := json.Marshal(struct {
		Rules []rules.Rule   `json:"rules"`
		Data  map[string]any `json:"data"`
	}{
		Rules: []rules.Rule{
			{
				Name:   "Gold Team Rule",
				Active: &active,
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "team",
						Operation: rules.OpEquals,
						TestValue: "Gold Team",
					},
				},
			},
		},
		Data: map[string]any{"team": "Gold Team"},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"http://localhost:9000/rules/evaluate",
		bytes.NewReader(payload),
	)
	req.Header.Add("Content-Type", "application/json")
	assert.NoError(t, err, "error building request")

	res, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	defer res.Body.Close() //nolint:errcheck

	var out apirules.EvaluateRuleOutput
	err = json.NewDecoder(res.Body).Decode(&out.Body)
	assert.NoError(t, err)

	assert.Equal(t, 1, len(out.Body.Results))
	assert.True(t, out.Body.Results[0].Passed)
}
