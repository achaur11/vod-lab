package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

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

	lg.Info("starting worker (no queue yet)",
		slog.String("redis_addr", cfg.Redis.Addr),
	)

	<-ctx.Done()
	lg.Info("worker shutdown complete")
}


