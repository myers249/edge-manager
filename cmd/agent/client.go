package main

import (
	"bytes"
	"context"
	"edge-manager/internal/controlplane"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

func newNodeRequest(info *AgentInfo) *controlplane.RegisterNodeRequest {
	return &controlplane.RegisterNodeRequest{
		ID:           info.ID.String(),
		Hostname:     info.Hostname,
		OS:           info.OS,
		Architecture: info.Architecture,
		CPUCores:     info.CPUCores,
		MemoryBytes:  info.TotalMemory,
	}
}

func registerAgentWithRetry(ctx context.Context, client *http.Client, address string, info *AgentInfo) error {
	err := registerAgent(ctx, client, address, info)
	if err != nil {
		fmt.Println(err)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				err := registerAgent(ctx, client, address, info)
				if err != nil {
					fmt.Println(err)
				} else {
					return nil
				}
			case <-ctx.Done():
				return ctx.Error()
			}
		}
	} else {
		return nil
	}
}

func registerAgent(ctx context.Context, client *http.Client, address string, info *AgentInfo) error {
	nodeRequest := newNodeRequest(info)
	requestBody, err := json.Marshal(nodeRequest)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", address+"/nodes/register", bytes.NewReader(requestBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("Registration failed Error: %w", err)
		}
		return fmt.Errorf("Registration failed Response: %s", responseBody)
	}
	return nil
}

func updateHeartbeat(ctx context.Context, client *http.Client, address string, id string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", address+"/nodes/"+id+"/heartbeat", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("Heartbeat failed Error: %w", err)
		}
		return fmt.Errorf("Heartbeat failed Response: %s", responseBody)
	}
	return nil
}

func disconnectNode(ctx context.Context, client *http.Client, address string, id string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", address+"/nodes/"+id+"/disconnect", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("Disconnection failed Error: %w", err)
		}
		return fmt.Errorf("Disconnect failed Response: %s", responseBody)
	}
	return nil
}
