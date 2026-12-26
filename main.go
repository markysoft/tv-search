package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/a-h/templ"
	"go.uber.org/fx"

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
			newTVHClient,
			search.New,
			web.NewHandlers,
			newMux,
		),
		fx.Invoke(registerServer),
	).Run()
}

func newLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func newTVHClient(cfg *config.Config) *tvh.Client {
	return tvh.New(cfg.TVHURL)
}

func newMux(h *web.Handlers) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(components.Page()))
	mux.HandleFunc("GET /search", h.Search)
	mux.HandleFunc("POST /record/{eventID}", h.Record)
	return mux
}

func registerServer(lc fx.Lifecycle, cfg *config.Config, mux *http.ServeMux, log *slog.Logger) {
	// WriteTimeout is deliberately left at 0: SSE streams must not be cut off.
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
			log.Info("listening", "addr", ln.Addr().String(), "tvh", cfg.TVHURL)
			go func() {
				if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("http serve", "err", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
}
