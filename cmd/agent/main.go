package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 60*time.Second}
	agentInfo, err := collectInformation()
	if err != nil {
		log.Fatal(err)
	}
	err = registerAgent(client, "http://localhost:8080", agentInfo)
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Println("Registration successful")
	}
}
