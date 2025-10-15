# Rule Validation + Canonical Hashing + Schema Versioning

**Priority:** 1 - Critical Correctness & Safety  
**Complexity:** Medium  
**Estimated Effort:** 1-3 hours  
**Status:** Planning

---

## Problem Statement

The rgo rule engine currently has three critical correctness and safety issues:

1. **No Validation**: Rules are persisted without validation, allowing invalid graphs, unsupported operations, incompatible test values, and malformed outcome templates to be stored
2. **Non-Canonical Hashing**: The current `node.hash()` implementation is order-dependent for children, leading to unstable rule IDs across semantically equivalent rules
3. **No Schema Versioning**: No versioning strategy exists for future operation or structure changes, making forward evolution risky

These gaps can lead to runtime panics, data corruption, and unpredictable behavior.

---

## Goals

1. **Prevent invalid rules** from being persisted or evaluated
2. **Ensure stable, reproducible rule IDs** via canonical hashing
3. **Enable safe schema evolution** with backward-compatible versioning
4. **Provide actionable validation errors** to API consumers

---

## Technical Approach

### 1. Validation Framework

#### 1.1 Error Types

Create path-aware validation errors in `pkg/rules/validation.go`:

```go
// ValidationError represents a single validation failure with path context
type ValidationError struct {
    Path    string // JSONPath-like location (e.g., "$.graph.edges.nodes[2].condition.testValue")
    Code    string // Machine-readable error code (e.g., "INVALID_OPERATION", "CYCLE_DETECTED")
    Message string // Human-readable error message
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
    // Format all errors as a multi-line string
}
```

#### 1.2 Rule.Validate() Method

Add to `pkg/rules/rule.go`:

```go
const (
    MaxGraphNodes = 10000 // Prevent pathological graphs
)

// Validate checks the rule for structural and semantic correctness
func (r *Rule) Validate() error {
    var errors ValidationErrors

    // 1. Top-level validation
    if strings.TrimSpace(r.Name) == "" {
        errors = append(errors, ValidationError{
            Path:    "$.name",
            Code:    "REQUIRED_FIELD",
            Message: "rule name is required and cannot be empty",
        })
    }

    if r.Graph == nil {
        errors = append(errors, ValidationError{
            Path:    "$.graph",
            Code:    "REQUIRED_FIELD",
            Message: "rule graph is required",
        })
        return errors // Cannot proceed without graph
    }

    // 2. Graph structure validation
    visited := make(map[*Node]bool)
    stack := make(map[*Node]bool)
    nodeCount := 0
    
    if err := r.validateNode(r.Graph, "$.graph", visited, stack, &nodeCount, &errors); err != nil {
        return err
    }

    if nodeCount > MaxGraphNodes {
        errors = append(errors, ValidationError{
            Path:    "$.graph",
            Code:    "GRAPH_TOO_LARGE",
            Message: fmt.Sprintf("graph exceeds maximum node count (%d > %d)", nodeCount, MaxGraphNodes),
        })
    }

    // 3. Outcome validation (if present)
    if r.Outcome != nil {
        r.validateOutcome("$.outcome", &errors)
    }

    if len(errors) > 0 {
        return errors
    }
    return nil
}
```

#### 1.3 Node Validation (Recursive)

```go
// validateNode performs DFS validation of the node graph
func (r *Rule) validateNode(n *Node, path string, visited, stack map[*Node]bool, count *int, errors *ValidationErrors) error {
    if n == nil {
        return nil
    }

    *count++

    // Cycle detection
    if stack[n] {
        *errors = append(*errors, ValidationError{
            Path:    path,
            Code:    "CYCLE_DETECTED",
            Message: "graph contains a cycle",
        })
        return nil // Continue validation to find other errors
    }

    if visited[n] {
        return nil // Already validated
    }

    visited[n] = true
    stack[n] = true
    defer delete(stack, n)

    // Validate condition
    n.Condition.validate(path+".condition", errors)

    // Validate edges
    if n.Edges != nil {
        edgesPath := path + ".edges"
        
        // Validate edge kind
        if n.Edges.Kind != EdgeAnd && n.Edges.Kind != EdgeOr {
            *errors = append(*errors, ValidationError{
                Path:    edgesPath + ".kind",
                Code:    "INVALID_EDGE_KIND",
                Message: fmt.Sprintf("edge kind must be 'and' or 'or', got '%s'", n.Edges.Kind),
            })
        }

        // Validate child nodes
        if len(n.Edges.Nodes) == 0 {
            *errors = append(*errors, ValidationError{
                Path:    edgesPath + ".nodes",
                Code:    "EMPTY_EDGES",
                Message: "edges must contain at least one node",
            })
        }

        for i, child := range n.Edges.Nodes {
            childPath := fmt.Sprintf("%s.nodes[%d]", edgesPath, i)
            if child == nil {
                *errors = append(*errors, ValidationError{
                    Path:    childPath,
                    Code:    "NULL_NODE",
                    Message: "edge node cannot be nil",
                })
                continue
            }
            r.validateNode(child, childPath, visited, stack, count, errors)
        }
    }

    return nil
}
```

#### 1.4 Condition Validation

Add to `pkg/rules/condition.go`:

```go
// validate checks condition correctness
func (c *Condition) validate(path string, errors *ValidationErrors) {
    // 1. Attribute validation
    if strings.TrimSpace(c.Attribute) == "" {
        *errors = append(*errors, ValidationError{
            Path:    path + ".attribute",
            Code:    "REQUIRED_FIELD",
            Message: "attribute is required and cannot be empty",
        })
    }
    // Note: Full JSONPath validation deferred to Phase 2; jsonpath.Resolve handles runtime errors

    // 2. Operation validation
    if _, exists := Ops[c.Operation]; !exists {
        *errors = append(*errors, ValidationError{
            Path:    path + ".operation",
            Code:    "INVALID_OPERATION",
            Message: fmt.Sprintf("operation '%s' is not supported", c.Operation),
        })
        return // Cannot validate test value without operation
    }

    // 3. TestValue validation by operation type
    c.validateTestValue(path, errors)
}

// validateTestValue checks test value compatibility with operation
func (c *Condition) validateTestValue(path string, errors *ValidationErrors) {
    tvPath := path + ".testValue"

    switch c.Operation {
    case OpExists, OpNotExists:
        // These operations should not have a test value
        if c.TestValue != nil {
            *errors = append(*errors, ValidationError{
                Path:    tvPath,
                Code:    "UNEXPECTED_TEST_VALUE",
                Message: fmt.Sprintf("operation '%s' should not have a test value", c.Operation),
            })
        }

    case OpEquals, OpNotEquals:
        // Must be comparable (string, bool, number)
        if !isComparable(c.TestValue) {
            *errors = append(*errors, ValidationError{
                Path:    tvPath,
                Code:    "INVALID_TEST_VALUE",
                Message: fmt.Sprintf("test value for '%s' must be a string, bool, or number", c.Operation),
            })
        }

    case OpOneOf, OpAllOf:
        // Must be a non-empty slice of comparables
        arr, ok := c.TestValue.([]any)
        if !ok {
            *errors = append(*errors, ValidationError{
                Path:    tvPath,
                Code:    "INVALID_TEST_VALUE",
                Message: fmt.Sprintf("test value for '%s' must be an array", c.Operation),
            })
            return
        }

        if len(arr) == 0 {
            *errors = append(*errors, ValidationError{
                Path:    tvPath,
                Code:    "EMPTY_ARRAY",
                Message: fmt.Sprintf("test value array for '%s' cannot be empty", c.Operation),
            })
            return
        }

        for i, elem := range arr {
            if !isComparable(elem) {
                *errors = append(*errors, ValidationError{
                    Path:    fmt.Sprintf("%s[%d]", tvPath, i),
                    Code:    "INVALID_ARRAY_ELEMENT",
                    Message: "array elements must be strings, bools, or numbers",
                })
            }
        }
    }
}

// isComparable checks if a value is a comparable type
func isComparable(v any) bool {
    if v == nil {
        return false
    }

    switch v.(type) {
    case string, bool, int, int8, int16, int32, int64,
         uint, uint8, uint16, uint32, uint64,
         float32, float64:
        return true
    default:
        return false
    }
}
```

#### 1.5 Outcome Validation

Add to `pkg/rules/outcome.go`:

```go
// validate checks outcome correctness
func (o *Outcome) validate(path string, errors *ValidationErrors) {
    o.validateMap(path+".static", o.Static, false, errors)
    o.validateMap(path+".dynamic", o.Dynamic, true, errors)
}

// validateMap checks map structure and optionally validates templates
func (o *Outcome) validateMap(path string, m map[string][]string, checkTemplates bool, errors *ValidationErrors) {
    for key, values := range m {
        keyPath := fmt.Sprintf("%s.%s", path, key)
        
        if strings.TrimSpace(key) == "" {
            *errors = append(*errors, ValidationError{
                Path:    keyPath,
                Code:    "EMPTY_KEY",
                Message: "outcome map keys cannot be empty",
            })
        }

        if len(values) == 0 {
            *errors = append(*errors, ValidationError{
                Path:    keyPath,
                Code:    "EMPTY_VALUES",
                Message: "outcome values array cannot be empty",
            })
        }

        for i, value := range values {
            valuePath := fmt.Sprintf("%s[%d]", keyPath, i)
            
            if strings.TrimSpace(value) == "" {
                *errors = append(*errors, ValidationError{
                    Path:    valuePath,
                    Code:    "EMPTY_VALUE",
                    Message: "outcome values cannot be empty",
                })
            }

            if checkTemplates {
                if _, err := template.New(fmt.Sprintf("%s-%d", key, i)).Parse(value); err != nil {
                    *errors = append(*errors, ValidationError{
                        Path:    valuePath,
                        Code:    "INVALID_TEMPLATE",
                        Message: fmt.Sprintf("template parse failed: %v", err),
                    })
                }
            }
        }
    }
}
```

#### 1.6 Defensive Runtime Guards

Update `pkg/rules/operation.go` to prevent panics:

```go
var Ops OpRegistry = OpRegistry{
    OpExists:    func(a, b any) bool { return a != nil },
    OpNotExists: func(a, b any) bool { return a == nil },
    
    OpEquals: func(a, b any) bool {
        // Defensive check for non-comparable types
        if !isComparableRuntime(a) || !isComparableRuntime(b) {
            return false
        }
        return a == b
    },
    
    OpNotEquals: func(a, b any) bool {
        if !isComparableRuntime(a) || !isComparableRuntime(b) {
            return false
        }
        return a != b
    },
    
    // ... rest unchanged
}

// isComparableRuntime performs runtime type checking
func isComparableRuntime(v any) bool {
    if v == nil {
        return true
    }
    
    rv := reflect.ValueOf(v)
    switch rv.Kind() {
    case reflect.Slice, reflect.Map, reflect.Func:
        return false
    default:
        return true
    }
}
```

---

### 2. Canonical Hashing

#### 2.1 Goals

- **Deterministic**: Same logical rule produces same hash across runs
- **Order-independent**: Child order in AND/OR edges doesn't affect hash
- **Commutative-aware**: OneOf/AllOf test values are sorted before hashing
- **Semantic**: Hash covers graph logic only, not Name or Outcome

#### 2.2 Implementation

Add to `pkg/rules/rule.go`:

```go
const RuleSchemaVersion = 1

// CanonicalHash generates a stable, order-independent hash of the rule graph
func (r *Rule) CanonicalHash() string {
    if r.Graph == nil {
        return ""
    }
    
    digest := r.Graph.canonicalHash()
    return hex.EncodeToString(digest[:])
}

// GenerateHash now delegates to CanonicalHash (preserves existing API)
func (r *Rule) GenerateHash() string {
    return r.CanonicalHash()
}
```

Add to `pkg/rules/node.go`:

```go
// canonicalHash computes order-independent hash of node subtree
func (n *Node) canonicalHash() [32]byte {
    hasher := sha256.New()
    
    // Write canonical condition representation
    hasher.Write([]byte(n.Condition.canonicalKey()))
    
    if n.HasEdges() {
        // Write edge kind
        hasher.Write([]byte("|"))
        hasher.Write([]byte(n.Edges.Kind))
        hasher.Write([]byte("|"))
        
        // Compute child hashes and sort for order independence
        childHashes := make([]string, len(n.Edges.Nodes))
        for i, child := range n.Edges.Nodes {
            if child != nil {
                childHash := child.canonicalHash()
                childHashes[i] = hex.EncodeToString(childHash[:])
            }
        }
        
        // Sort child hashes lexicographically
        slices.Sort(childHashes)
        
        // Write sorted child hashes
        for _, h := range childHashes {
            hasher.Write([]byte(h))
            hasher.Write([]byte("|"))
        }
    }
    
    return sha256.Sum256(hasher.Sum(nil))
}
```

Add to `pkg/rules/condition.go`:

```go
// canonicalKey generates a stable string representation for hashing
func (c *Condition) canonicalKey() string {
    // Format: "attribute|operation|normalizedTestValue"
    return fmt.Sprintf("%s|%s|%s",
        strings.TrimSpace(c.Attribute),
        c.Operation,
        c.normalizeTestValue(),
    )
}

// normalizeTestValue creates a stable string representation with type tags
func (c *Condition) normalizeTestValue() string {
    if c.TestValue == nil {
        return "null"
    }

    switch v := c.TestValue.(type) {
    case bool:
        if v {
            return "b:true"
        }
        return "b:false"
    
    case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
        return fmt.Sprintf("n:%v", v)
    
    case float32, float64:
        return fmt.Sprintf("n:%s", strconv.FormatFloat(float64(v), 'g', -1, 64))
    
    case string:
        return fmt.Sprintf("s:%s", v)
    
    case []any:
        // Normalize each element and sort for order independence
        normalized := make([]string, len(v))
        for i, elem := range v {
            c.TestValue = elem // Temporarily set for recursion
            normalized[i] = c.normalizeTestValue()
        }
        c.TestValue = v // Restore
        
        slices.Sort(normalized)
        return fmt.Sprintf("a:[%s]", strings.Join(normalized, ","))
    
    default:
        // Fallback for unexpected types (should be caught by validation)
        return fmt.Sprintf("unknown:%v", v)
    }
}
```

#### 2.3 Remove Old Hash Method

The existing `node.hash()` method can be removed once `CanonicalHash()` is implemented, as `Rule.GenerateHash()` is the only public API.

---

### 3. Schema Versioning

#### 3.1 Storage Envelope

Add to `pkg/rules/rule.go`:

```go
// storedRuleV1 is the persisted envelope with schema version
type storedRuleV1 struct {
    SchemaVersion int      `json:"schemaVersion"`
    Graph         *Node    `json:"graph"`
    Outcome       *Outcome `json:"outcome,omitempty"`
}

// ToORM converts Rule to database model with versioned envelope
func (r *Rule) ToORM() (*db.Rule, error) {
    envelope := storedRuleV1{
        SchemaVersion: RuleSchemaVersion,
        Graph:         r.Graph,
        Outcome:       r.Outcome,
    }

    graphJSON, err := json.Marshal(envelope)
    if err != nil {
        return nil, err
    }

    hash := r.CanonicalHash()
    id := hash[:12]

    return &db.Rule{
        ID:   id,
        Name: r.Name,
        Rule: datatypes.JSON(graphJSON),
        Hash: hash,
    }, nil
}

// FromORM converts database model to Rule with backward compatibility
func (r *Rule) FromORM(rule *db.Rule) (*Rule, error) {
    r.ID = rule.ID
    isActive := !rule.DeletedAt.Valid
    r.Active = &isActive
    r.Name = rule.Name
    r.Hash = rule.Hash

    // Try to unmarshal as versioned envelope
    var envelope storedRuleV1
    if err := json.Unmarshal(rule.Rule, &envelope); err == nil && envelope.SchemaVersion >= 1 {
        // V1+ format
        r.Graph = envelope.Graph
        r.Outcome = envelope.Outcome
        return r, nil
    }

    // Legacy format (graph-only JSON)
    if err := json.Unmarshal(rule.Rule, &r.Graph); err != nil {
        return nil, err
    }
    
    // Legacy rules have no outcome
    r.Outcome = nil
    
    return r, nil
}
```

#### 3.2 Forward Compatibility

Future schema versions can:

1. Increment `RuleSchemaVersion` constant
2. Create `storedRuleV2` struct with new fields
3. Update `FromORM` to handle multiple versions
4. Optionally provide migration utilities

---

### 4. Integration Points

#### 4.1 API Handler Changes

Update `pkg/api/rules/handlers.go`:

```go
// SaveRule - Add validation before persistence
func (r *RulesRoute) SaveRule(ctx context.Context, input *SaveRuleInput) (*SaveRuleOutput, error) {
    // Validate rule before saving
    if err := input.Body.Rule.Validate(); err != nil {
        // Return 422 with detailed validation errors
        if verrs, ok := err.(rules.ValidationErrors); ok {
            return nil, huma.Error422UnprocessableEntity(
                "Rule validation failed",
                verrs.Error(),
            )
        }
        return nil, huma.Error400BadRequest("Invalid rule structure")
    }

    orm, err := input.Body.Rule.ToORM()
    if err != nil {
        return nil, huma.Error400BadRequest("Failed to convert rule")
    }

    if err = gorm.G[db.Rule](r.db).Create(ctx, orm); err != nil {
        return nil, apierr.NewInternalServerError(ctx, err)
    }

    resp := &SaveRuleOutput{}
    resp.Body.ID = orm.ID
    return resp, nil
}

// GenerateRule - Add validation for AI-generated rules
func (r *RulesRoute) GenerateRule(ctx context.Context, input *GenerateRuleInput) (*GenerateRuleOutput, error) {
    // ... existing prompt building and generation ...

    var rule rules.Rule
    if err := json.Unmarshal([]byte(ruleJSON), &rule); err != nil {
        return nil, apierr.NewInternalServerError(ctx, err)
    }

    // Validate AI-generated rule
    if err := rule.Validate(); err != nil {
        if verrs, ok := err.(rules.ValidationErrors); ok {
            slog.WarnContext(ctx, "AI generated invalid rule",
                "errors", verrs.Error(),
                "prompt_hash", hashPrompt(input.Body.Prompt))
            
            return nil, huma.Error422UnprocessableEntity(
                "Generated rule is invalid",
                verrs.Error(),
            )
        }
        return nil, huma.Error422UnprocessableEntity("Generated rule failed validation")
    }

    resp := &GenerateRuleOutput{}
    resp.Body.Rule = rule
    return resp, nil
}

// EvaluateRule - Optional: validate ad-hoc rules
func (r *RulesRoute) EvaluateRule(ctx context.Context, input *EvaluateRuleInput) (*EvaluateRuleOutput, error) {
    // Validate each rule before evaluation to prevent panics
    for i, rule := range input.Body.Rules {
        if err := rule.Validate(); err != nil {
            if verrs, ok := err.(rules.ValidationErrors); ok {
                return nil, huma.Error422UnprocessableEntity(
                    fmt.Sprintf("Rule %d validation failed", i),
                    verrs.Error(),
                )
            }
        }
    }

    // ... existing evaluation logic ...
}
```

---

## Implementation Checklist

### Phase 1: Validation (2-3 hours)

- [ ] Create `pkg/rules/validation.go` with error types
- [ ] Implement `Rule.Validate()` in `rule.go`
- [ ] Implement `validateNode()` recursive validation
- [ ] Add `Condition.validate()` in `condition.go`
- [ ] Add `Outcome.validate()` in `outcome.go`
- [ ] Add defensive runtime guards in `operation.go`
- [ ] Write unit tests for validation:
  - [ ] Valid rules pass validation
  - [ ] Missing required fields detected
  - [ ] Cycle detection works
  - [ ] Invalid operations rejected
  - [ ] Type mismatches caught
  - [ ] Empty arrays/maps rejected
  - [ ] Template parse errors caught
  - [ ] Path strings are accurate

### Phase 2: Canonical Hashing (1-2 hours)

- [ ] Implement `Rule.CanonicalHash()` in `rule.go`
- [ ] Implement `Node.canonicalHash()` in `node.go`
- [ ] Implement `Condition.canonicalKey()` in `condition.go`
- [ ] Implement `Condition.normalizeTestValue()` in `condition.go`
- [ ] Update `Rule.GenerateHash()` to use canonical implementation
- [ ] Remove old `node.hash()` method
- [ ] Write unit tests for canonical hashing:
  - [ ] Same rule produces same hash
  - [ ] Child order independence (AND/OR)
  - [ ] OneOf/AllOf value order independence
  - [ ] Different rules produce different hashes
  - [ ] Hash stability across runs

### Phase 3: Schema Versioning (1 hour)

- [ ] Add `RuleSchemaVersion` constant to `rule.go`
- [ ] Create `storedRuleV1` envelope struct
- [ ] Update `Rule.ToORM()` to use versioned envelope
- [ ] Update `Rule.FromORM()` with backward compatibility
- [ ] Write unit tests for versioning:
  - [ ] V1 envelope serializes correctly
  - [ ] V1 envelope deserializes correctly
  - [ ] Legacy format still deserializes
  - [ ] Round-trip preserves data

### Phase 4: Integration (30 min - 1 hour)

- [ ] Update `SaveRule` handler to validate before persistence
- [ ] Update `GenerateRule` handler to validate AI output
- [ ] Update `EvaluateRule` handler to validate ad-hoc rules (optional)
- [ ] Test end-to-end validation error responses
- [ ] Update API documentation with error codes

### Phase 5: Testing & Documentation

- [ ] Run full test suite: `mise run test`
- [ ] Run linter: `mise run lint`
- [ ] Run formatter check: `mise run check`
- [ ] Update CHANGELOG.md
- [ ] Add validation examples to documentation

---

## Testing Strategy

### Unit Tests

Each component should have comprehensive tests:

**Validation (`pkg/rules/validation_test.go`):**

- Valid rules of various structures
- Missing required fields (name, graph, attribute, operation)
- Invalid operations
- Type mismatches (equals with array, oneOf with string)
- Empty arrays and maps
- Cycle detection
- Template parse failures
- Path accuracy in errors

**Canonical Hashing (`pkg/rules/hash_test.go`):**

- Hash stability
- Child order permutations (same hash)
- OneOf value order permutations (same hash)
- Different rules produce different hashes
- Edge cases (nil nodes, empty graphs)

**Schema Versioning (`pkg/rules/schema_test.go`):**

- V1 round-trip
- Legacy format deserialization
- Mixed format handling

**Integration (`pkg/api/rules/handlers_test.go`):**

- SaveRule rejects invalid rules with 422
- GenerateRule rejects invalid AI output
- EvaluateRule rejects invalid ad-hoc rules
- Error response format

### Manual Testing

Test via API:

```bash
# Valid rule should succeed
curl -X POST http://localhost:8080/api/rules \
  -d '{"rule": {"name": "Test", "graph": {...}}}'

# Invalid rule should return 422 with error details
curl -X POST http://localhost:8080/api/rules \
  -d '{"rule": {"name": "", "graph": null}}'

# Invalid operation should be rejected
curl -X POST http://localhost:8080/api/rules \
  -d '{"rule": {"name": "Test", "graph": {"condition": {"attribute": "x", "operation": "invalid", "testValue": 1}}}}'
```

---

## Migration Considerations

### Hash Stability

Changing hash implementation may affect existing rules:

**Risk:** Existing rule IDs (derived from hash) may change  
**Mitigation:**

- Phase 1: Allow coexistence of old and new hashes
- Do NOT add unique constraint on hash yet
- Monitor for duplicates in logs

### Backward Compatibility

**Envelope Format:**

- New writes use V1 envelope
- Old reads support both legacy and V1
- No breaking changes to API contracts

**Validation:**

- Applies to new rules and AI-generated rules
- Does not retroactively invalidate existing rules
- Can add optional migration script to validate + fix existing rules

---

## Success Criteria

1. **Validation**
   - All invalid rules are rejected with actionable errors
   - No runtime panics from bad rule data
   - Error messages include path context

2. **Hashing**
   - Same logical rule produces same hash across runs
   - Child order changes don't affect hash
   - OneOf/AllOf value order doesn't affect hash

3. **Versioning**
   - New rules use V1 envelope
   - Legacy rules still load correctly
   - Schema version present in database

4. **Integration**
   - API returns 422 for validation failures
   - AI-generated invalid rules are caught
   - Tests pass: `mise run test`
   - Linter passes: `mise run lint`
   - Format check passes: `mise run check`

---

## Future Enhancements

### Phase 2 Improvements

1. **JSONPath Validation**: Add full JSONPath syntax validation using parser
2. **Regex Caching**: Pre-compile regex patterns in conditions and cache
3. **Template Caching**: Pre-compile outcome templates for performance
4. **Hash Migration**: Optional script to backfill canonical hashes for existing rules
5. **Unique Constraint**: Add unique index on hash after migration

### Advanced Features

- Schema validation against expected data shape
- Rule complexity metrics (depth, node count, cyclomatic complexity)
- Validation profiles (strict vs. permissive)
- Linting rules for best practices

---

## References

- **TODOs Addressed:**
  - [pkg/rules/operation.go#L14](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go#L14) - Type safety enhanced
  - [pkg/rules/outcome.go#L28](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/outcome.go#L28) - Error handling added

- **Key Files Modified:**
  - [pkg/rules/rule.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/rule.go) - Validate(), CanonicalHash(), versioning
  - [pkg/rules/node.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/node.go) - canonicalHash()
  - [pkg/rules/condition.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/condition.go) - validate(), canonicalKey()
  - [pkg/rules/outcome.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/outcome.go) - validate()
  - [pkg/rules/operation.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/rules/operation.go) - defensive guards
  - [pkg/api/rules/handlers.go](file:///Users/donovandicks/Projects/rules/rgo/pkg/api/rules/handlers.go) - validation integration

- **New Files Created:**
  - `pkg/rules/validation.go` - Error types
  - `pkg/rules/validation_test.go` - Validation tests
  - `pkg/rules/hash_test.go` - Canonical hashing tests
  - `pkg/rules/schema_test.go` - Versioning tests
