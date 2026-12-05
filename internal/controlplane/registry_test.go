package controlplane

import (
	"time"
	"testing"
)

func TestRegister(t *testing.T) {
	r := NewRegistry()
	hb := time.Now()
	node := Node{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: hb,
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err.Error())
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	if node.Status != NodeOnline {
		t.Errorf("Node not marked online")
	}
	if node.LastHeartbeat.Equal(hb) {
		t.Errorf("LastHeartbeat not updated")
	}
}

func TestRegisterEmptyID(t *testing.T) {
	r := NewRegistry()
	node := Node{
		ID:           "",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != ErrMissingID {
		t.Errorf("Missing ID not handled correctly")
	}
}

func TestGetUnknowable(t *testing.T) {
	r := NewRegistry()
	node := Node{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err.Error())
	}
	_, err = r.Get("node-2")
	if err != ErrUnknownID {
		t.Errorf("Unknown ID not handled correctly")
	}
}

func TestUpdateHeartBeat(t *testing.T) {
	r := NewRegistry()
	hb := time.Now()
	node := Node{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: hb,
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err.Error())
	}
	err = r.MarkUnreachable(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	err = r.UpdateHeartbeat(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	if node.Status != NodeOnline {
		t.Errorf("Status not set to online")
	}
	if node.LastHeartbeat.Equal(hb) {
		t.Errorf("LastHeartbeat not updated")
	}
}

func TestMarkUnreachable(t *testing.T) {
	r := NewRegistry()
	node := Node{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err.Error())
	}
	err = r.MarkUnreachable(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err.Error())
	}
	if node.Status != NodeUnreachable {
		t.Errorf("Node not marked unreachable")
	}
}
