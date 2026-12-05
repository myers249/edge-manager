package controlplane

import (
	"context"
	"fmt"
	"time"
)

type HeartbeatMonitor struct {
	registry      *Registry
	checkInterval time.Duration
	timeout       time.Duration
}

func NewHeartbeatMonitor(registry *Registry,
	checkInterval time.Duration,
	timeout time.Duration) *HeartbeatMonitor {
	return &HeartbeatMonitor{
		registry:      registry,
		checkInterval: checkInterval,
		timeout:       timeout,
	}
}

func (m *HeartbeatMonitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			cutoff := time.Now().Add(-m.timeout)
			for _, node := range m.registry.GetAll() {
				err := m.registry.MarkUnreachableIfStale(node.ID, cutoff)
				if err != nil {
					fmt.Printf("Error marking node %s unreachable: %v\n", node.ID, err)
				}
			}
		case <-ctx.Done():
			return
		}
	}
}
