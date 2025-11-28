package rules

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"text/template"

	"go.opentelemetry.io/otel/trace"
)

var (
	templateFuncMap = template.FuncMap{
		"kebabify": Kebabify,
	}
)

// Outcome defines business outcomes for a set of data that passes a
// given rule. Static outcomes are static values for all data, and
// dynamic outcomes are templated dynamically per set of data.
//
// TODO: Revisit the typing here
type Outcome struct {
	Static  map[string][]string `json:"static,omitempty" yaml:"static,omitempty"`   // Defines constant properties that require no evaluation.
	Dynamic map[string][]string `json:"dynamic,omitempty" yaml:"dynamic,omitempty"` // Defines variable properties that do require evaluation.

	dynamicTemplate map[string][]*template.Template
}

// Templatize executes the given template strings from the dynamic section of
// the outcomes, using the input data as the source for the template data.
func (o *Outcome) Templatize(ctx context.Context, data map[string]any) map[string][]string {
	// TODO: Surface templating in the eval traces

	span := trace.SpanFromContext(ctx)
	results := make(map[string][]string, len(o.Dynamic))

	if len(o.dynamicTemplate) != 0 {
		for key, values := range o.dynamicTemplate {
			results[key] = make([]string, 0, len(values))
			for _, t := range values {
				var str strings.Builder
				if err := t.Execute(&str, data); err != nil {
					slog.ErrorContext(ctx, "failed to execute outcome template", "error", err)
					span.RecordError(err)
					continue
				}

				results[key] = append(results[key], str.String())
			}
		}
	} else {
		for key, values := range o.Dynamic {
			results[key] = make([]string, 0, len(values))
			for idx, value := range values {
				t, _ := template.New(fmt.Sprintf("%s-%d", key, idx)).Funcs(templateFuncMap).Parse(value)
				// TODO: Error handling

				var str strings.Builder
				if err := t.Execute(&str, data); err != nil {
					slog.ErrorContext(ctx, "failed to execute outcome template", "error", err)
					span.RecordError(err)
					continue
				}

				results[key] = append(results[key], str.String())
			}
		}
	}

	return results
}

func (o *Outcome) Validate(path string, errors *ValidationErrors) {
	o.validate(path+".static", o.Static, errors, false)
	o.validate(path+".dynamic", o.Dynamic, errors, true)
}

func (o *Outcome) validate(path string, mapping map[string][]string, errors *ValidationErrors, checkTmpl bool) {
	if o.dynamicTemplate == nil {
		o.dynamicTemplate = make(map[string][]*template.Template)
	}

	for k, vs := range mapping {
		kPath := fmt.Sprintf("%s.%s", path, k)

		if strings.TrimSpace(k) == "" {
			*errors = append(*errors, ValidationError{path + ".<empty>", CodeEmptyKey, "outcome map keys cannot be empty"})
			continue
		}

		if (len(vs)) == 0 {
			*errors = append(*errors, ValidationError{kPath, CodeEmptyValues, "outcome values array cannot be empty"})
			continue
		}

		for idx, v := range vs {
			vPath := fmt.Sprintf("%s[%d]", kPath, idx)

			if strings.TrimSpace(v) == "" {
				*errors = append(*errors, ValidationError{vPath, CodeEmptyValue, "outcome values cannot be empty"})
				continue
			}

			if checkTmpl {
				tmpl := template.New(fmt.Sprintf("%s-%d", k, idx)).Funcs(templateFuncMap)
				if parsed, err := tmpl.Parse(v); err != nil {
					*errors = append(*errors, ValidationError{vPath, CodeInvalidTemplate, fmt.Sprintf("invalid template: %v", err)})
				} else {
					o.dynamicTemplate[k] = append(o.dynamicTemplate[k], parsed)
				}
			}
		}
	}
}

func Kebabify(input string) string {
	return strings.ReplaceAll(strings.ToLower(input), " ", "-")
}
