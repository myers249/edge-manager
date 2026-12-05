package controlplane

import (
	"context"
	"testing"
	"time"
)

func TestHeartbeatMonitorMarksStaleNode(t *testing.T) {
	registry := NewRegistry()

	node := Node{ID: "node-1"}
	err := registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	monitor := NewHeartbeatMonitor(registry, 10*time.Millisecond, 0)

	ctx := t.Context()

	go monitor.Run(ctx)

	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) {
		node, err := registry.Get("node-1")
		if err != nil {
			t.Fatal(err)
		}

		if node.Status == NodeUnreachable {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("node never became unreachable")
}

func TestHeartbeatMonitorKeepsFreshNodesOnline(t *testing.T) {
	registry := NewRegistry()
	node := Node{ID: "node-1"}
	err := registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	monitor := NewHeartbeatMonitor(registry, 10*time.Millisecond, time.Minute)

	ctx := t.Context()

	go monitor.Run(ctx)

	deadline := time.Now().Add(30 * time.Millisecond)

	for time.Now().Before(deadline) {
		node, err := registry.Get("node-1")
		if err != nil {
			t.Fatal(err)
		}

		if node.Status == NodeUnreachable {
			t.Fatal("node became unreachable")
		}

		time.Sleep(5 * time.Millisecond)
	}
	node, err = registry.Get("node-1")
	if err != nil {
		t.Fatal(err)
	}

	if node.Status != NodeOnline {
		t.Errorf("expected status %q, got %q", NodeOnline, node.Status)
	}
}

func TestHeartbeatMonitorKeepsDisconnectedNodesDisconnected(t *testing.T) {
	registry := NewRegistry()
	node := Node{ID: "node-1"}
	err := registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	monitor := NewHeartbeatMonitor(registry, 10*time.Millisecond, time.Minute)

	ctx := t.Context()

	err = registry.MarkDisconnected("node-1")
	if err != nil {
		t.Fatal(err)
	}

	go monitor.Run(ctx)

	deadline := time.Now().Add(30 * time.Millisecond)

	for time.Now().Before(deadline) {
		node, err := registry.Get("node-1")
		if err != nil {
			t.Fatal(err)
		}
		if node.Status != NodeDisconnected {
			t.Fatalf("expected status %q, got %q", NodeDisconnected, node.Status)
		}
		time.Sleep(5 * time.Millisecond)
	}
	node, err = registry.Get("node-1")
	if err != nil {
		t.Fatal(err)
	}

	if node.Status != NodeDisconnected {
		t.Errorf("expected status %q, got %q", NodeDisconnected, node.Status)
	}
}

func TestHeartbeatMonitorStopsOnCancellation(t *testing.T) {
	registry := NewRegistry()

	node := Node{ID: "node-1"}
	err := registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	monitor := NewHeartbeatMonitor(registry, 10*time.Millisecond, 0)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan struct{})

	go func() {
		monitor.Run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
		return
	case <-time.After(time.Second):
		t.Fatal("monitor did not stop after cancellation")
	}
}
