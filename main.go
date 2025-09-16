package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/donovandicks/rgo/internal/o11y"
	"github.com/donovandicks/rgo/pkg/api"
)

// Options defines the available configuration options for the server.
type Options struct {
	Name    string `help:"Name of the API" short:"n" default:"rgo"`
	Version string `help:"API Version" short:"v" default:"1.0.0"`
	Port    int    `help:"Port to listen on" short:"p" default:"9000"`
}

func makeServer(opts *Options) *http.Server {
	mux := http.NewServeMux()
	hapi := humago.New(mux, huma.DefaultConfig(opts.Name, opts.Version))
	hapi.UseMiddleware(api.LoggingMiddleware)
	api.Register(hapi)

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", opts.Port),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
}

func main() {
	cli := humacli.New(func(hooks humacli.Hooks, opts *Options) {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		otelShutdown, err := o11y.SetupOTelSDK(ctx)
		if err != nil {
			slog.Error("setting up OTel SDK", "error", err)
			os.Exit(1)
		}

		srv := makeServer(opts)

		hooks.OnStart(func() {
			slog.Info("starting server", "port", opts.Port)

			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				slog.Error("could not start server", "error", err)
				os.Exit(1)
			}
		})

		hooks.OnStop(func() {
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			err := otelShutdown(ctx)
			err = errors.Join(err, srv.Shutdown(ctx))
			if err != nil {
				slog.Error("shutting down server", "error", err)
			}
		})
	})

	cli.Run()
}
