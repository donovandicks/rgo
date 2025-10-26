//go:build unit

package apirules_test

import (
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/donovandicks/rgo/internal/db"
	"github.com/donovandicks/rgo/internal/workers"
	apirules "github.com/donovandicks/rgo/pkg/api/rules"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
)

func TestNewRoute(t *testing.T) {
	_, gdb, mock := db.NewMockDB(t)
	_, api := humatest.New(t)

	mock.
		ExpectQuery("SELECT \\* FROM \"tbl_rules\"").
		WithoutArgs().
		WillReturnRows(sqlmock.NewRows([]string{}))

	events := make(chan workers.EvalEvent)
	r := apirules.NewRoute(gdb, events)

	err := r.Register(api)
	assert.NoError(t, err)

	resp := api.Get("/rules/")
	assert.Equal(t, 200, resp.Result().StatusCode)

	result := &apirules.ListRuleOutput{}
	err = json.Unmarshal(resp.Body.Bytes(), &result.Body)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(result.Body.Rules))
}
