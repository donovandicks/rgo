//go:build unit

package api_test

import (
	"testing"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/internal/workers"
	"github.com/donovandicks/rgo/server/pkg/api"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
)

func TestRouteRegistration(t *testing.T) {
	t.Parallel()

	_, gdb, _ := db.NewMockDB(t)
	_, hapi := humatest.New(t)

	events := make(chan workers.EvalEvent)
	err := api.Register(hapi, gdb, events)
	assert.NoError(t, err)
}
