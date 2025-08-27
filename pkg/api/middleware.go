package api

import (
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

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
