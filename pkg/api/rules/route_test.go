//go:build unit

package apirules_test

import (
	"testing"

	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/internal/workers"
	apirules "github.com/donovandicks/rgo/pkg/api/rules"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
)

func TestNewRoute(t *testing.T) {
	t.Parallel()

	_, gdb, _ := db.NewMockDB(t)
	_, api := humatest.New(t)

	events := make(chan workers.EvalEvent)
	r := apirules.NewRoute(gdb, events)

	err := r.Register(api)
	assert.NoError(t, err)
}
