package main

import (
	"context"
	"edge-manager/internal/controlplane"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	registry := controlplane.NewRegistry()
	monitor := controlplane.NewHeartbeatMonitor(registry, 5*time.Second, 30*time.Second)
	handler := controlplane.NewServer(registry)
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	appCtx, cancelApp := context.WithCancel(ctx)
	defer cancelApp()

	var wg sync.WaitGroup

	wg.Go(func() {
		monitor.Run(appCtx)
	})

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		log.Println("Shutdown Signal Received")
	}
	cancelApp()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("Graceful shutdown failed:", err)
	}
	wg.Wait()
}
