package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"tv-search/internal/config"
	"tv-search/internal/search"
	"tv-search/internal/tvh"
	"tv-search/internal/web"
	"tv-search/internal/web/components"
)

func main() {
	fx.New(
		fx.Provide(
			config.Load,
			newLogger,
			newHTTPClient,
			newTVHClient,
			search.New,
			web.NewHandlers,
			newMux,
		),
		fx.Invoke(registerServer),
	).Run()
}

func newLogger() (*zap.Logger, error) {
	cfg := zap.NewDevelopmentConfig()
	cfg.OutputPaths = []string{"stdout"}
	return cfg.Build()
}

func newHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func newTVHClient(cfg *config.Config, client *http.Client) *tvh.Client {
	return tvh.New(cfg.TVHURL, client)
}

func newMux(h *web.Handlers) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(components.Page()))
	mux.HandleFunc("GET /search", h.Search)
	mux.HandleFunc("POST /record/{eventID}", h.Record)
	return mux
}

func registerServer(lc fx.Lifecycle, cfg *config.Config, mux *http.ServeMux, log *zap.Logger) {
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			ln, err := net.Listen("tcp", cfg.Listen)
			if err != nil {
				return err
			}
			log.Info("Starting HTTP server", zap.String("addr", ln.Addr().String()), zap.String("tvh", cfg.TVHURL))
			go func() {
				if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("http serve", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
}
