package ai

import (
	"context"

	"github.com/donovandicks/rgo/server/internal/o11y"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func startAgentTrace(ctx context.Context, a Agent, input string) (context.Context, trace.Span) {
	return o11y.Tracer.Start(
		ctx,
		"run agent",
		trace.WithAttributes(
			attribute.String("provider", string(a.Provider())),
			attribute.String("model", a.Model()),
			attribute.String("input", input),
			attribute.String("agent", a.Name()),
		),
	)
}
