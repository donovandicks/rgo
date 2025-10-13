package rules

import (
	"fmt"
	"log/slog"
	"strings"
	"text/template"
)

// Outcome defines business outcomes for a set of data that passes a
// given rule. Static outcomes are static values for all data, and
// dynamic outcomes are templated dynamically per set of data.
//
// TODO: Revisit the typing here
type Outcome struct {
	Static  map[string][]string `json:"static,omitempty" yaml:"static,omitempty"`   // Defines constant properties that require no evaluation.
	Dynamic map[string][]string `json:"dynamic,omitempty" yaml:"dynamic,omitempty"` // Defines variable properties that do require evaluation.
}

// Templatize executes the given template strings from the dynamic section of
// the outcomes, using the input data as the source for the template data.
func (o *Outcome) Templatize(data map[string]any) map[string][]string {
	results := make(map[string][]string, len(o.Dynamic))

	for key, values := range o.Dynamic {
		results[key] = make([]string, 0, len(values))
		for idx, value := range values {
			t, _ := template.New(fmt.Sprintf("%s-%d", key, idx)).Parse(value)
			// TODO: Error handling

			var str strings.Builder
			if err := t.Execute(&str, data); err != nil {
				slog.Error("failed to execute outcome template", "error", err)
				// TODO: Better error handling
			}

			results[key] = append(results[key], str.String())
		}
	}

	return results
}
