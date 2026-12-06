package main

import (
	"bytes"
	"edge-manager/internal/controlplane"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func registerAgent(client *http.Client, address string, info *AgentInfo) error {
	nodeRequest := newNodeRequest(info)
	requestBody, err := json.Marshal(nodeRequest)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", address+"/nodes/register", bytes.NewReader(requestBody))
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
