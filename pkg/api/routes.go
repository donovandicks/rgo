// Package api defines all of the HTTP API routes and handlers.
package api

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/donovandicks/rgo/internal/db"
)

// Route defines a logical grouping of HTTP endpoints.
type Route interface {
	// Register accepts a huma.API and registers HTTP endpoints on the API.
	Register(api huma.API)
}

var routes []Route = []Route{
	NewHealthRoute(db.Client()),
	NewRulesRoute(db.Client()),
}

func Register(api huma.API) {
	for _, r := range routes {
		r.Register(api)
	}
}
