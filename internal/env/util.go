// Package env defines utilities for working with the environment.
package env

import "os"

// GetEnvOr attempts to retrieve the given environment variable.
//
// If the variable is not present or empty, the fallback value is returned.
func GetEnvOr(name, fallback string) string {
	value, exists := os.LookupEnv(name)
	if !exists || value == "" {
		return fallback
	}
	return value
}
