//go:build unit

package health_test

import (
	"context"
	"testing"

	"github.com/donovandicks/rgo/server/internal/db"
	"github.com/donovandicks/rgo/server/pkg/api/health"
	"github.com/stretchr/testify/assert"
)

func TestHealthRoute_Liveness(t *testing.T) {
	t.Parallel()

	db, gdb, _ := db.NewMockDB(t)
	defer db.Close()
	route := health.NewRoute(gdb)

	result, err := route.CheckLiveness(context.Background(), &health.LivenessInput{})

	assert.NoError(t, err)
	assert.Equal(t, result.Body.Status, "ok")
}

func TestHealthRoute_Readiness(t *testing.T) {
	t.Parallel()

	db, gdb, mock := db.NewMockDB(t)
	defer db.Close()
	route := health.NewRoute(gdb)

	result, err := route.CheckReadiness(context.Background(), &health.ReadinessInput{})

	mock.ExpectPing()
	assert.NoError(t, err)
	assert.Equal(t, result.Body.Status, "ok")
}

func TestHealthRoute_Readiness_db_closed(t *testing.T) {
	t.Parallel()

	db, gdb, _ := db.NewMockDB(t)
	db.Close()
	route := health.NewRoute(gdb)

	_, err := route.CheckReadiness(context.Background(), &health.ReadinessInput{})

	assert.EqualError(t, err, "Internal Server Error")
}
