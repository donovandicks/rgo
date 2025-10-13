# Implementation Plan: Enhanced Metrics with Latency Histograms

## Current State Analysis

**What exists:**
- Single counter metric: `EvalResultCounter` tracks total evaluations with `rule` (name) as label
- OpenTelemetry infrastructure is fully set up (meter, tracer, exporter)
- Latency is calculated in microseconds and converted to milliseconds for API response
- Traces exist via `TraceRoute` wrapper for all API endpoints
- Evaluation events are sent to worker for DB persistence

**Current problems:**
1. No latency distribution visibility (only counts, no percentiles/histograms)
2. High cardinality risk using rule names as labels
3. No error tracking in metrics
4. No per-evaluation span attributes for deeper analysis

---

## Implementation Steps

### **Step 1: Add New Metrics** 
*Location: [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L27)*

Add three new metrics alongside existing `EvalResultCounter`:

1. **Latency Histogram** - Track evaluation latency distribution
   - Metric: `Float64Histogram` 
   - Name: `rule_eval_latency_ms`
   - Unit: milliseconds
   - Buckets: Default OTel buckets are fine (or customize: 1, 5, 10, 25, 50, 100, 250, 500, 1000, 5000)

2. **Error Counter** - Track evaluation errors
   - Metric: `Int64Counter`
   - Name: `rule_evaluation_errors_total`
   - Labels: `error_type` (parsing, execution, ai_explanation, etc.)

3. **Explanation Duration** (optional bonus) - Track AI explanation latency separately
   - Metric: `Float64Histogram`
   - Name: `rule_explanation_latency_ms`

### **Step 2: Update `evaluate()` Function**
*Location: [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L53-L86)*

Modify the evaluation worker to:

1. **Use low-cardinality attributes:**
   - Replace `rule.Name` with `rule.ID` or hash-based identifier
   - Add `explain_enabled` boolean attribute
   - Consider adding `passed` boolean for filtering

2. **Record histogram metrics:**
   - Record latency in histogram after evaluation completes
   - Use same timestamp/duration calculation already in place

3. **Add error tracking:**
   - Wrap evaluation in error handling
   - Record errors to error counter with appropriate labels
   - Still pass results to channel even on errors

4. **Separate AI explanation metrics:**
   - Track explanation latency independently
   - Record explanation errors separately

### **Step 3: Add Trace Span Attributes**
*Location: Same `evaluate()` function*

Enhance observability by adding span attributes:

1. **Create span per evaluation** (not just per API call)
   - Span name: `evaluate_rule`
   - Parent: existing request span from `TraceRoute`

2. **Add span attributes:**
   - `rule.id` - Rule identifier
   - `rule.name` - Rule name (for human readability in traces)
   - `evaluation.passed` - Boolean result
   - `evaluation.latency_ms` - Latency value
   - `explain.enabled` - Whether explanation was requested
   - `explain.latency_ms` - Explanation duration (if applicable)
   - `outcome.present` - Whether rule produced outcome

3. **Record errors in spans:**
   - Use `span.RecordError(err)` for any failures
   - Set `span.SetStatus(codes.Error, msg)` on failures

### **Step 4: Update Metric Recording Strategy**

**Low-cardinality approach:**
- Use `rule.ID` (hash) instead of `rule.Name` for labels
- If rule has no ID, generate hash via `rule.GenerateHash()[:12]` (already done in workers)
- Keep attributes minimal: `rule_id`, `explain_enabled`, `passed` only

**Alternative approach** (if cardinality is still a concern):
- Remove rule identifier entirely from metrics
- Use only `explain_enabled` and `passed` as labels  
- Rely on traces for per-rule debugging (traces can handle high cardinality)

### **Step 5: Consider Context Cancellation**
*Related to item #3 in plan but relevant here*

While implementing metrics, prepare for context cancellation:
- Check `ctx.Done()` in evaluation loop
- Record cancellation as a specific error type
- This prevents metric leaks from abandoned goroutines

---

## Files to Modify

1. **[pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go)**
   - Add new metric declarations (lines 27-28 area)
   - Modify `evaluate()` function (lines 53-86)
   - Add error handling and span creation

2. **[internal/o11y/otel.go](file:///Users/donovandicks/Projects/rules/rgo/internal/o11y/otel.go)** (possibly)
   - Only if we want to configure custom histogram buckets
   - Could add a helper for creating metrics with standard configs

---

## Metrics Design Specification

```
# Counter - existing, needs label update
rule_evaluation_results_total{rule_id="abc123", explain_enabled="false", passed="true"} 145

# NEW Histogram - latency distribution
rule_eval_latency_ms{rule_id="abc123", explain_enabled="false"} 
  bucket{le="1"} 10
  bucket{le="5"} 45
  bucket{le="10"} 120
  bucket{le="+Inf"} 145
  sum 1234.5
  count 145

# NEW Counter - errors
rule_evaluation_errors_total{error_type="ai_explanation_failed"} 3
rule_evaluation_errors_total{error_type="evaluation_panic"} 1

# NEW Histogram (optional) - AI explanation latency
rule_explanation_latency_ms{} 
  bucket{le="100"} 5
  bucket{le="500"} 45
  ...
```

---

## Testing Strategy

1. **Unit tests:**
   - Mock meter and verify metric recording calls
   - Test error paths trigger error counter
   - Verify low-cardinality label usage

2. **Integration tests:**
   - Evaluate rules and verify metrics are emitted
   - Check histogram buckets contain expected values
   - Verify traces have correct span attributes

3. **Load testing:**
   - Evaluate 1000+ rules with different names
   - Verify cardinality remains bounded
   - Check metric export doesn't impact latency

---

## Risks & Mitigations

| Risk | Mitigation |
|------|------------|
| High cardinality with rule IDs | Use hash prefix (12 chars), or remove rule_id entirely and rely on traces |
| Histogram memory overhead | Use default OTel buckets, consider sampling for high-volume |
| Span creation overhead | Benchmark; spans are cheap but validate with profiling |
| Breaking existing dashboards | Keep existing `EvalResultCounter`, add new metrics alongside |

---

## Success Criteria

✅ Latency histogram shows p50, p95, p99 percentiles  
✅ Error rate trackable via error counter  
✅ Cardinality remains < 1000 unique label combinations  
✅ Traces include per-evaluation spans with rich attributes  
✅ Existing counter still works (backward compatible)  
✅ No performance regression (< 5% overhead)

---

## Future Enhancements (out of scope)

- Dashboard templates for Grafana
- Alerting rules for SLO violations (p95 > 100ms, error rate > 1%)
- Sampled detailed tracing for slow evaluations (> 1s)
- Worker pool metrics (queue depth, goroutine count)
