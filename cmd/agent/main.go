package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	interval := flag.Duration("interval", 5*time.Second, "heartbeat interval")
	address := flag.String("server", "http://localhost:8080", "server address")
	flag.Parse()
	client := &http.Client{Timeout: 60 * time.Second}
	agentInfo, err := collectInformation()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	err = registerAgentWithRetry(ctx, client, *address, agentInfo)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			log.Println("Shutdown signal received during registration")
			return
		}
		log.Fatal(err)
	}
	fmt.Println("Registration successful")
	fmt.Printf("ID: %s\n", agentInfo.ID)

	appCtx, cancelApp := context.WithCancel(ctx)
	defer cancelApp()

	var wg sync.WaitGroup
	wg.Go(func() {
		ticker := time.NewTicker(*interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				err := updateHeartbeat(appCtx, client, *address, agentInfo.ID.String())
				if err != nil {
					log.Print(err)
				} else {
					fmt.Println("Beat")
				}
			case <-appCtx.Done():
				return
			}
		}
	})

	<-ctx.Done()
	log.Println("Shutdown Signal Received")
	cancelApp()
	wg.Wait()
	disconnectContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = disconnectNode(disconnectContext, client, *address, agentInfo.ID.String())
	if err != nil {
		log.Println("Graceful disconnection failed:", err)
	}
}
