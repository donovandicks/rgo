// Package api defines all of the HTTP API routes and handlers.
package api

import (
	"github.com/donovandicks/rgo/internal/workers"
	"github.com/donovandicks/rgo/pkg/api/health"
	"github.com/donovandicks/rgo/pkg/api/insights"
	rules "github.com/donovandicks/rgo/pkg/api/rules"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

// Route defines a logical grouping of HTTP endpoints.
type Route interface {
	// Register accepts a huma.API and registers HTTP endpoints on the API.
	Register(api huma.API)
}

// Register creates the API routes and registers them on the given huma.API object.
func Register(api huma.API, db *gorm.DB, events chan<- workers.EvalEvent) {
	var routes []Route = []Route{
		health.NewRoute(db),
		rules.NewRoute(db, events),
		insights.NewRoute(db),
	}

	for _, r := range routes {
		r.Register(api)
	}
}
