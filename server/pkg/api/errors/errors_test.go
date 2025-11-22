//go:build unit

package errors_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/donovandicks/rgo/server/pkg/api/errors"
	"github.com/stretchr/testify/assert"
)

func TestNewInternalServerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	err := fmt.Errorf("Test error")
	serverErr := errors.NewInternalServerError(ctx, err)

	assert.Equal(t, serverErr.GetStatus(), 500)
	assert.EqualError(t, serverErr, "Internal Server Error")
}
