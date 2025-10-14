// Package jsonpath implements a subset of JSONPath expressions.
package jsonpath

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

var ArrayAccessPattern = regexp.MustCompile(`\[\d+\]`)

func extractArrayIndex(accessor string) int {
	idx, _ := strconv.ParseInt(accessor[1:len(accessor)-1], 0, 64)
	return int(idx)
}

func isSlice(value any) bool {
	return reflect.ValueOf(value).Kind() == reflect.Slice
}

// Resolve parses a given JSONPath expression and attempts to follow
// that path to a value in the given data.
func Resolve(path string, data map[string]any) (any, bool) {
	parsedPath := Parse(path)

	var output any = data
	for i := range len(parsedPath) {
		piece := parsedPath[i]
		if strings.HasPrefix(piece, "[") {
			index := extractArrayIndex(piece)
			if !isSlice(output) {
				return nil, false
			}
			slice := reflect.ValueOf(output)
			if index < 0 || index >= slice.Len() {
				return nil, false
			}
			output = slice.Index(index).Interface()
		} else {
			m, ok := output.(map[string]any)
			if !ok {
				return nil, false
			}
			value, found := m[piece]
			if !found {
				return nil, false
			}
			output = value
		}
	}

	return output, true
}

// Parse parses a given JSONPath expression.
func Parse(path string) []string {
	var result []string

	for segment := range strings.SplitSeq(path, ".") {
		result = append(result, parseSegment(segment)...)
	}

	return result
}

func parseSegment(segment string) []string {
	var parts []string

	for segment != "" {
		indices := ArrayAccessPattern.FindStringIndex(segment)
		if indices == nil {
			parts = append(parts, segment)
			break
		}

		if indices[0] > 0 {
			parts = append(parts, segment[:indices[0]])
		}
		parts = append(parts, segment[indices[0]:indices[1]])
		segment = segment[indices[1]:]
	}

	return parts
}
