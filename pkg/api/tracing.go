package api

import (
	"context"
	"encoding/json"

	"github.com/donovandicks/rgo/internal/o11y"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type handler[I, O any] func(context.Context, *I) (*O, error)

type TraceRouteOption[I, O any] func(trace.Span, *I, *O)

func WithInput[I, O any]() TraceRouteOption[I, O] {
	return func(span trace.Span, input *I, _ *O) {
		bs, _ := json.Marshal(input)
		span.SetAttributes(attribute.String("input", string(bs)))
	}
}

func WithOutput[I, O any]() TraceRouteOption[I, O] {
	return func(span trace.Span, _ *I, output *O) {
		bs, _ := json.Marshal(output)
		span.SetAttributes(attribute.String("output", string(bs)))
	}
}

// TraceRoute wraps the given API handler function in a span for tracing.
func TraceRoute[I, O any](spanName string, handler handler[I, O], opts ...TraceRouteOption[I, O]) handler[I, O] {
	return func(ctx context.Context, input *I) (*O, error) {
		ctx, span := o11y.Tracer.Start(ctx, spanName)
		defer span.End()

		output, err := handler(ctx, input)
		for _, opt := range opts {
			opt(span, input, output)
		}
		return output, err
	}
}
