package api

import (
	"context"

	"github.com/donovandicks/rgo/internal/o11y"
)

type handler[I, O any] func(context.Context, *I) (*O, error)

func TraceRoute[I, O any](spanName string, handler handler[I, O]) handler[I, O] {
	return func(ctx context.Context, input *I) (*O, error) {
		ctx, span := o11y.Tracer.Start(ctx, spanName)
		defer span.End()

		return handler(ctx, input)
	}
}
