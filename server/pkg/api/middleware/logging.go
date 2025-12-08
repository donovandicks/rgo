// Package middleware defines all API middleware.
package middleware

import (
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// LoggingMiddleware logs a debug message when receiving requests and after completing them.
//
// Requests to paths beginning with `/healthz` are excluded to reduce noise.
func LoggingMiddleware(ctx huma.Context, next func(huma.Context)) {
	path := ctx.Operation().Path
	if strings.HasPrefix(path, "/healthz") {
		next(ctx)
		return
	}

	logger := slog.With(slog.Group("http", "method", ctx.Method(), "path", path))
	logger.Debug("<- receiving request")
	next(ctx)
	logger.Debug("-> completed request")
}
