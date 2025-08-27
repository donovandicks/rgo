// Package api defines all of the HTTP API routes and handlers.
package api

import "github.com/danielgtaylor/huma/v2"

type Route interface {
	Register(api huma.API)
}

var routes []Route = []Route{
	new(RulesRoute),
	new(HealthRoute),
}

func Register(api huma.API) {
	for _, r := range routes {
		r.Register(api)
	}
}
