package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"vod-lab/internal/config"
	"vod-lab/internal/httpx"
	logpkg "vod-lab/internal/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	lg := logpkg.Setup(string(cfg.Service))
	ctx, cancel := httpx.SignalContext(context.Background())
	defer cancel()

	mux := http.NewServeMux() // routes will be added later

	srv := &http.Server{
		Addr:              httpx.AddrFromPort(cfg.HTTP.Port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	lg.Info("starting api http server",
		slog.Int("port", cfg.HTTP.Port),
	)

	if err := httpx.RunServer(ctx, lg, srv, cfg.ShutdownTimeout); err != nil {
		lg.Error("http server exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	lg.Info("api shutdown complete")
}


