package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	client := &http.Client{Timeout: 60 * time.Second}
	agentInfo, err := collectInformation()
	if err != nil {
		log.Fatal(err)
	}
	address := "http://localhost:8080"
	err = registerAgent(client, address, agentInfo)
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Println("Registration successful")
		fmt.Printf("ID: %s\n", agentInfo.ID)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	appCtx, cancelApp := context.WithCancel(ctx)
	defer cancelApp()

	var wg sync.WaitGroup
	wg.Go(func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				err := updateHeartbeat(appCtx, client, address, agentInfo.ID.String())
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
	err = disconnectNode(disconnectContext, client, address, agentInfo.ID.String())
	if err != nil {
		log.Println("Graceful disconnection failed:", err)
	}
}
