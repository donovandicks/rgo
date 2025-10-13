# rgo Rule Engine - Feature & Improvement Plan

This document outlines potential features and improvements for the rgo rule engine, based on comprehensive codebase analysis. Features are prioritized by impact and organized by category.

## Executive Summary

The analysis identified 9 concrete improvements across correctness, safety, operability, and feature enrichment. The recommendations follow a **fix-first, enhance-second** approach:

1. **Critical fixes** (pointer bugs, validation)
2. **Operational improvements** (metrics, deterministic evaluation)
3. **Feature enrichment** (nested paths, richer operations, API ergonomics)

---

## Priority 1: Critical Correctness & Safety

### 2. Rule Validation + Canonical Hashing + Schema Versioning

**Complexity:** Medium (1-3 hours)

**Problem:**  

- No validation of rule graphs before persistence
- Hash generation is non-canonical (order-dependent)
- No versioning strategy for future operation changes
- Several TODOs in codebase around type safety

**Value:**  

- Prevents invalid rules from being stored
- Ensures stable, reproducible rule IDs
- Future-proofs schema evolution
- Addresses existing TODOs in [operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go#L14)

**Implementation:**

1. Add `Rule.Validate()` method that checks:
   - Graph is non-nil and acyclic
   - All conditions have valid attributes, operations, and compatible test values
   - Outcome templates compile successfully (addresses TODO in [outcome.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/outcome.go#L28))
   - No cycles in node graph

2. Add version constant and canonical serialization:

   ```go
   const RuleSchemaVersion = "v1"
   
   func (r *Rule) CanonicalBytes() []byte {
       // Marshal: {version, name, graph with stable ordering}
       // Sort nodes deterministically, normalize operations
       // Return stable byte representation
   }
   
   func (r *Rule) GenerateHash() string {
       hash := sha256.Sum256(r.CanonicalBytes())
       return hex.EncodeToString(hash[:])
   }
   ```

3. Call `Validate()` in `SaveRule` before persistence

**Files to modify:**

- [pkg/rules/rule.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/rule.go)
- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L211-L224)

---

## Priority 2: Operational Excellence

### 3. Deterministic Evaluation Ordering & Context-Aware Cancellation

**Complexity:** Medium (2-4 hours)

**Problem:**  

- Results are returned in non-deterministic order from concurrent evaluations
- No cancellation support for long-running evaluations
- Goroutines may leak if context is cancelled

**Value:**  

- Predictable, testable evaluation results
- Proper resource cleanup
- Better user experience (consistent ordering)

**Implementation:**

1. Add work/result types with indices:

   ```go
   type work struct {
       idx  int
       rule *rules.Rule
   }
   
   type result struct {
       idx int
       res *EvaluateResult
   }
   ```

2. Modify worker pool to check `ctx.Done()`:

   ```go
   func (r *RulesRoute) evaluate(ctx context.Context, ...) {
       for work := range rules {
           select {
           case <-ctx.Done():
               return
           default:
               // evaluate and send result with index
           }
       }
   }
   ```

3. Collect results in order:

   ```go
   out := make([]*EvaluateResult, len(input.Body.Rules))
   for i := 0; i < len(input.Body.Rules); i++ {
       res := <-results
       out[res.idx] = res.res
   }
   ```

**Files to modify:**

- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L53-L108)

---

### 4. Enhanced Metrics with Latency Histograms

**Complexity:** Small (< 1 hour)

**Problem:**  

- Only counter metrics exist (no latency distribution)
- Potential high cardinality using rule names as labels
- Missing error tracking

**Value:**  

- Better performance observability
- SLO monitoring capability
- Reduced cardinality explosion

**Implementation:**

1. Add histogram metric:

   ```go
   var EvalLatencyHist, _ = o11y.Meter.Float64Histogram(
       "rule_eval_latency_ms",
       metric.WithDescription("Rule evaluation latency in milliseconds"),
   )
   ```

2. Record with low-cardinality attributes:

   ```go
   EvalLatencyHist.Record(ctx, result.Latency, 
       metric.WithAttributes(
           attribute.String("rule_id", rule.ID),  // Use ID/hash, not name
           attribute.Bool("explain_enabled", explain),
       ))
   ```

3. Add error counter:

   ```go
   var EvalErrorCounter, _ = o11y.Meter.Int64Counter("rule_evaluation_errors_total")
   ```

4. Add trace spans per evaluation with attributes

**Files to modify:**

- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L27)

---

## Priority 3: Feature Enrichment

### 5. Nested Attribute Path Resolution

**Complexity:** Medium (3-5 hours)

**Problem:**  

- Rules can only access top-level attributes
- Cannot evaluate nested JSON structures like `user.team.name` or `items[0].status`

**Value:**  

- Enables rules over realistic, nested data structures
- Common requirement for production rule engines
- Improves expressiveness without changing core architecture

**Implementation:**

1. Add path resolver function:

   ```go
   // Resolve retrieves a value from nested data using dot/bracket notation
   // Examples: "user.name", "user.teams[0]", "config.settings.enabled"
   func Resolve(data any, path string) (any, bool) {
       // Parse path (split on . and [])
       // Walk data structure
       // Return (value, true) or (nil, false) if missing
   }
   ```

2. Modify `Condition.Eval()`:

   ```go
   func (c *Condition) Eval(data map[string]any) bool {
       actual, found := Resolve(data, c.Attribute)
       if !found {
           return false  // Or use OpExists to check presence
       }
       fn := Ops[c.Operation]
       return fn(actual, c.TestValue)
   }
   ```

3. Add `OpExists` operation to check field presence

**Files to modify:**

- [pkg/rules/condition.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/condition.go)
- [pkg/rules/operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go)

---

### 6. Richer, Type-Safe Operations

**Complexity:** Large (1-2 days)

**Problem:**  

- Limited operations (equals, notEquals, oneOf, allOf)
- No numeric comparisons (>, <, >=, <=)
- No string operations (regex, contains)
- Type coercion issues with `any == any`
- Unclear semantics for `OpAllOf` (see [operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go#L30-L42))

**Value:**  

- Expands rule expressiveness significantly
- Reduces correctness bugs from type mismatches
- Common requirement for production use cases
- Addresses TODO in [operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go#L14)

**Implementation:**

1. Define typed comparator:

   ```go
   type Comparator func(a, b any) (bool, error)
   ```

2. Add numeric operations with type coercion:

   ```go
   OpGreaterThan: func(a, b any) bool {
       aNum, aOk := toFloat64(a)
       bNum, bOk := toFloat64(b)
       if !aOk || !bOk {
           return false
       }
       return aNum > bNum
   }
   
   // toFloat64 handles: int, int64, float32, float64, json.Number
   ```

3. Add string operations:

   ```go
   OpContains: func(a, b any) bool {
       aStr, aOk := a.(string)
       bStr, bOk := b.(string)
       return aOk && bOk && strings.Contains(aStr, bStr)
   }
   
   OpRegexMatch: func(a, b any) bool {
       // Precompile regex in Condition.Validate()
       // Cache in condition struct
   }
   ```

4. Add existence check:

   ```go
   OpExists: func(a, b any) bool {
       return a != nil
   }
   ```

5. Clarify `OpAllOf` semantics (rename or fix behavior)

6. Comprehensive unit tests for type coercion edge cases

**New operations:**

- `greaterThan`, `lessThan`, `greaterThanOrEqual`, `lessThanOrEqual`
- `contains`, `startsWith`, `endsWith`
- `regexMatch`
- `exists`

**Files to modify:**

- [pkg/rules/operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go)
- [pkg/rules/condition.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/condition.go)

---

### 7. Idempotent Save with Conflict Resolution

**Complexity:** Small (< 1 hour)

**Problem:**  

- Duplicate rule saves fail with 500 error
- No idempotent upsert semantics
- Poor UX when posting same rule twice

**Value:**  

- Better API ergonomics
- Idempotent operations
- Prevents accidental duplicates

**Implementation:**

1. Check for existing rule by hash before create:

   ```go
   func (r *RulesRoute) SaveRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
       orm, err := input.Body.Rule.ToORM()
       if err != nil {
           return nil, huma.Error400BadRequest("Invalid Rule")
       }
       
       // Check if rule with same hash exists
       var existing db.Rule
       err = r.db.WithContext(ctx).Where("hash = ?", orm.Hash).First(&existing).Error
       if err == nil {
           // Rule already exists, return existing ID
           return &SaveRuleOutput{Body: struct{ ID string }{ID: existing.ID}}, nil
       }
       
       if !errors.Is(err, gorm.ErrRecordNotFound) {
           return nil, apierr.NewInternalServerError(ctx, err)
       }
       
       // Create new rule
       if err = gorm.G[db.Rule](r.db).Create(ctx, orm); err != nil {
           return nil, apierr.NewInternalServerError(ctx, err)
       }
       
       return &SaveRuleOutput{Body: struct{ ID string }{ID: orm.ID}}, nil
   }
   ```

2. Alternative: Use PostgreSQL `ON CONFLICT` clause

**Files to modify:**

- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L211-L224)

---

### 8. Evaluation Metrics API & Aggregation

**Complexity:** Large (1-2 days)

**Problem:**  

- Aggregates are computed but not exposed via API
- No way to query rule performance metrics
- Event worker inserts one-by-one (no batching)

**Value:**  

- Operational dashboards showing rule performance
- SLO tracking and trend analysis
- Better understanding of rule effectiveness

**Implementation:**

1. Batch event inserts in worker:

   ```go
   func (e *EventWorker) Start() {
       batch := make([]*db.EvaluationEvent, 0, 100)
       ticker := time.NewTicker(5 * time.Second)
       
       for {
           select {
           case event := <-e.events:
               batch = append(batch, eventToORM(event))
               if len(batch) >= 100 {
                   e.flushBatch(batch)
                   batch = batch[:0]
               }
           case <-ticker.C:
               if len(batch) > 0 {
                   e.flushBatch(batch)
                   batch = batch[:0]
               }
           }
       }
   }
   ```

2. Add metrics API endpoint:

   ```go
   // GET /rules/{id}/metrics?window=1h
   type GetRuleMetricsInput struct {
       ID     string `path:"id"`
       Window string `query:"window" enum:"1h,24h,7d,30d"`
   }
   
   type GetRuleMetricsOutput struct {
       Body struct {
           RuleID         string  `json:"rule_id"`
           WindowStart    string  `json:"window_start"`
           WindowEnd      string  `json:"window_end"`
           ExecCount      int     `json:"exec_count"`
           PassCount      int     `json:"pass_count"`
           FailCount      int     `json:"fail_count"`
           PassRate       float64 `json:"pass_rate"`
           AverageLatency float64 `json:"average_latency_ms"`
       }
   }
   ```

3. Query aggregates from database:

   ```sql
   SELECT 
       rule_id,
       SUM(exec_count) as total_execs,
       SUM(pass_count) as total_passes,
       SUM(fail_count) as total_fails,
       AVG(average_latency) as avg_latency
   FROM tbl_aggregates
   WHERE rule_id = ? 
       AND window_start >= ?
   GROUP BY rule_id
   ```

**Files to modify:**

- [internal/workers/event_worker.go](file:///Users/donovandicks/Projects/rules/rgo/internal/workers/event_worker.go)
- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go)
- [pkg/api/rules/types.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/types.go)
- [pkg/api/rules/route.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/route.go)

---

### 9. AI Guardrails & Safety Improvements

**Complexity:** Medium (3-5 hours)

**Problem:**  

- No validation of AI-generated rules
- No retry/repair logic for invalid outputs
- Missing logging/audit trail for AI operations
- No timeout enforcement
- Potential PII exposure in logs

**Value:**  

- Higher reliability of AI features
- Better debugging and audit trail
- Cost control (token limits)
- Security and compliance
- Addresses comment in [handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L131-L143)

**Implementation:**

1. **For Rule Generation:**

   ```go
   func (r *RulesRoute) GenerateRule(ctx context.Context, input *GenerateRuleInput) (*GenerateRuleOutput, error) {
       // Add timeout
       ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
       defer cancel()
       
       // Generate with schema constraint
       ruleJSON, err := r.generator.Run(ctx, pb.Build())
       if err != nil {
           return nil, apierr.NewInternalServerError(ctx, err)
       }
       
       // Parse and validate
       var rule rules.Rule
       if err := json.Unmarshal([]byte(ruleJSON), &rule); err != nil {
           // Self-repair attempt
           repairPrompt := fmt.Sprintf("The following JSON is invalid: %s\nError: %v\nPlease fix it.", ruleJSON, err)
           ruleJSON, err = r.generator.Run(ctx, repairPrompt)
           if err != nil {
               return nil, apierr.NewInternalServerError(ctx, err)
           }
           json.Unmarshal([]byte(ruleJSON), &rule)
       }
       
       // Validate the rule
       if err := rule.Validate(); err != nil {
           return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Generated rule is invalid: %v", err))
       }
       
       // Log metadata (no PII)
       slog.InfoContext(ctx, "rule generated",
           "model", r.generator.Model(),
           "latency_ms", duration,
           "prompt_hash", hash(input.Body.Prompt),
       )
       
       resp := &GenerateRuleOutput{}
       resp.Body.Rule = rule
       return resp, nil
   }
   ```

2. **For Explanations:**
   - Add context from insights with attribution
   - Limit explanation length
   - Add prompt constraints to prevent hallucination
   - Log model/latency metadata

3. **General:**
   - Rate limiting per user/session
   - Max token limits
   - Redact sensitive fields before logging
   - Store generation metadata in database for audit

**Files to modify:**

- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L169-L208)
- [pkg/agents/rule_generator.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/agents/rule_generator.go)
- [pkg/agents/rule_explainer.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/agents/rule_explainer.go)

---

## Priority 4: API Ergonomics

### 10. API Enhancements

**Complexity:** Small (1-2 hours)

**Problem:**  

- No way to toggle rule active state without soft-delete
- No pagination on list endpoints
- No evaluate-by-ID endpoint (must send full rule)

**Value:**  

- Better API usability
- Clearer lifecycle management
- Performance for large rule sets

**Implementation:**

1. **Toggle Active State:**

   ```go
   // PATCH /rules/{id}
   type UpdateRuleInput struct {
       ID   string `path:"id"`
       Body struct {
           Active *bool   `json:"active,omitempty"`
           Name   *string `json:"name,omitempty"`
       }
   }
   
   func (r *RulesRoute) UpdateRule(ctx context.Context, input *UpdateRuleInput) (*UpdateRuleOutput, error) {
       updates := map[string]any{}
       if input.Body.Active != nil {
           if *input.Body.Active {
               updates["deleted_at"] = nil
           } else {
               updates["deleted_at"] = time.Now()
           }
       }
       if input.Body.Name != nil {
           updates["name"] = *input.Body.Name
       }
       
       err := r.db.WithContext(ctx).Model(&db.Rule{}).Where("id = ?", input.ID).Updates(updates).Error
       // ...
   }
   ```

2. **Pagination:**

   ```go
   type ListRuleInput struct {
       Limit  int    `query:"limit" default:"50" maximum:"500"`
       Offset int    `query:"offset" default:"0"`
       Active *bool  `query:"active"`
       Search string `query:"search"`  // Name contains
   }
   ```

3. **Evaluate by ID:**

   ```go
   // POST /rules/{id}/evaluate
   type EvaluateByIDInput struct {
       ID      string         `path:"id"`
       Explain bool           `query:"explain" default:"false"`
       Body    struct {
           Data map[string]any `json:"data"`
       }
   }
   ```

**Files to modify:**

- [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go)
- [pkg/api/rules/types.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/types.go)
- [pkg/api/rules/route.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/route.go)

---

## Future Considerations (Advanced Path)

These features are valuable for scale but not immediately necessary:

### Compiled Rule Runtime

- Pre-compile rules to Go closures or bytecode
- Cache by rule hash
- Enables 10x+ performance for high-volume evaluation

### Versioned Rule Store

- Immutable rule history
- Point-in-time evaluation
- Audit trail for compliance

### Multi-tenancy

- Add tenant_id to all tables
- Row-level security
- Per-tenant metrics and limits

### Policy-as-Code

- Import/export rules as files
- CLI for local evaluation
- Conformance test framework

### Advanced Path Resolution

- JSONPath or JMESPath support
- Array filtering and projections

---

## Implementation Roadmap

### Phase 1: Critical Fixes (1-2 days)

- ✓ Add rule validation (#2)
- ✓ Deterministic evaluation (#3)
- ✓ Enhanced metrics (#4)

### Phase 2: Core Features (3-5 days)

- ✓ Nested path resolution (#5)
- ✓ Idempotent save (#7)
- ✓ API enhancements (#10)

### Phase 3: Advanced Features (5-7 days)

- ✓ Richer operations (#6)
- ✓ Metrics API (#8)
- ✓ AI guardrails (#9)

---

## Effort Summary

| Feature | Complexity | Estimated Time |
|---------|-----------|----------------|
| 1. Fix pointer bug | Small | < 1 hour |
| 2. Validation & hashing | Medium | 1-3 hours |
| 3. Deterministic evaluation | Medium | 2-4 hours |
| 4. Enhanced metrics | Small | < 1 hour |
| 5. Nested paths | Medium | 3-5 hours |
| 6. Richer operations | Large | 1-2 days |
| 7. Idempotent save | Small | < 1 hour |
| 8. Metrics API | Large | 1-2 days |
| 9. AI guardrails | Medium | 3-5 hours |
| 10. API enhancements | Small | 1-2 hours |

**Total estimated effort:** 4-7 days for all features

---

## Risks & Mitigations

### Hashing Changes

- **Risk:** Canonical hashing changes IDs for existing rules
- **Mitigation:** Include version in hash; grandfather old IDs; provide migration script

### Metrics Cardinality

- **Risk:** High-cardinality labels cause storage/query issues
- **Mitigation:** Use rule_id/hash instead of names; consider sampling; rely on traces for high-cardinality analysis

### Operation Semantics

- **Risk:** Changing operation behavior breaks existing rules
- **Mitigation:** Document current behavior; add unit tests; version schema; consider new operation names

### Worker Backpressure

- **Risk:** Event queue overflow under high load
- **Mitigation:** Use bounded channels; batch inserts; add backpressure metrics

### AI Safety

- **Risk:** AI generates invalid rules or exposes PII
- **Mitigation:** Validation + repair; timeouts; redaction; audit logging; rate limits

---

## References

- Current TODOs in codebase:
  - [pkg/rules/operation.go#L14](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go#L14) - Enhance type safety
  - [pkg/rules/outcome.go#L28](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/outcome.go#L28) - Error handling
  - [pkg/api/rules/handlers.go#L131-L143](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go#L131-L143) - Context for explanations

- Key files for implementation:
  - Core engine: [pkg/rules/](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/)
  - API handlers: [pkg/api/rules/](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/)
  - Database: [internal/db/](file:///Users/donovandicks/Projects/rules/rgo/internal/db/)
  - Workers: [internal/workers/](file:///Users/donovandicks/Projects/rules/rgo/internal/workers/)
  - AI: [internal/ai/](file:///Users/donovandicks/Projects/rules/rgo/internal/ai/)
