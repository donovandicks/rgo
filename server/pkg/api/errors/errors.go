// Package errors defines reusable API errors.
package errors

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func NewInternalServerError(ctx context.Context, err error) huma.StatusError {
	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	return huma.Error500InternalServerError("Internal Server Error")
}
