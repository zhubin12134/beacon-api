package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitorhub/backend/internal/config"
	"monitorhub/backend/internal/httpapi"
	"monitorhub/backend/internal/promclient"
	"monitorhub/backend/internal/store"
)

func main() {
	cfg := config.Load()

	pool, err := store.OpenPool(context.Background(), cfg)
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	if pool != nil {
		defer pool.Close()
	}

	repo := store.NewRepository(pool)
	prom := promclient.New(cfg)
	server := httpapi.NewServer(cfg, repo, prom)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.Engine(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("backend listening on %s", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
