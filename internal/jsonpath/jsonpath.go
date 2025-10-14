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

func isSlice(value reflect.Value) bool {
	return value.Kind() == reflect.Slice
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
			slice := reflect.ValueOf(output)
			if !isSlice(slice) {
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
	out := []string{}

	for piece := range strings.SplitSeq(path, ".") {
		arrayAccessIndex := ArrayAccessPattern.FindStringIndex(piece)
		if arrayAccessIndex != nil {
			out = append(out, piece[0:arrayAccessIndex[0]])
			out = append(out, piece[arrayAccessIndex[0]:arrayAccessIndex[1]])
		} else {
			out = append(out, piece)
		}
	}

	return out
}
