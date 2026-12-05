package controlplane

import (
	"cmp"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestRegister(t *testing.T) {
	r := NewRegistry()
	hb := time.Now()
	node := Node{
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: hb,
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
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
		ID:            "",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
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
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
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
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: hb,
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
	}
	err = r.MarkUnreachable(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = r.UpdateHeartbeat(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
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
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
	}
	err = r.MarkUnreachable(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Status != NodeUnreachable {
		t.Errorf("Node not marked unreachable")
	}
}

func TestGetAll(t *testing.T) {
	r := NewRegistry()
	arr := make([]Node, 10)
	for i := range 10 {
		node := Node{
			ID:            "node-" + strconv.Itoa(i),
			Hostname:      "host",
			OS:            "OS",
			Architecture:  "Arch",
			CPUCores:      8,
			MemoryBytes:   1024,
			LastHeartbeat: time.Now(),
			Status:        NodeOnline,
		}
		err := r.Register(node)
		if err != nil {
			t.Fatal(err)
		}
		arr[i], err = r.Get(node.ID)
		if err != nil {
			t.Fatal(err)
		}
	}

	byID := func(x, y Node) int {
		return cmp.Compare(x.ID, y.ID)
	}
	slices.SortFunc(arr, byID)
	returnedArr := r.GetAll()
	slices.SortFunc(returnedArr, byID)
	if !slices.Equal(arr, returnedArr) {
		t.Errorf("Incorrect Node array returned")
	}
}

func TestGetAllEmpty(t *testing.T) {
	r := NewRegistry()
	nodes := r.GetAll()

	if len(nodes) != 0 {
		t.Errorf("expected empty slice, got %d nodes", len(nodes))
	}
}

func TestMarkUnreachableIfStale(t *testing.T) {
	r := NewRegistry()
	node := Node{
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().Add(time.Second)
	err = r.MarkUnreachableIfStale(node.ID, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Status != NodeUnreachable {
		t.Errorf("Node not marked unrechable when stale")
	}
}

func TestMarkUnreachableIfStaleNotStale(t *testing.T) {
	r := NewRegistry()
	cutoff := time.Now().Add(-time.Second)
	node := Node{
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := r.Register(node)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = r.MarkUnreachableIfStale(node.ID, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	node, err = r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if node.Status != NodeOnline {
		t.Errorf("Node incorrectly marked unreachable when not stale")
	}
}

func TestMarkUnreachableIfStaleUnknownID(t *testing.T) {
	r := NewRegistry()
	cutoff := time.Now().Add(-time.Second)
	err := r.MarkUnreachableIfStale("node-1", cutoff)
	if err != ErrUnknownID {
		t.Errorf("Unknown ID not handled correctly")
	}

}
