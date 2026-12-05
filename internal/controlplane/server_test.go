package controlplane

import (
	"time"
	"bytes"
	"strings"
	"net/http"
	"net/http/httptest"
	"encoding/json"
	"testing"
)

func TestRegisterNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	json, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/nodes/register", bytes.NewReader(json))
	rec := httptest.NewRecorder()
	
	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatal(resp.StatusCode)
	}
	returnedNode, err := r.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if returnedNode.ID != node.ID ||
		returnedNode.Hostname != node.Hostname ||
		returnedNode.OS != node.OS ||
		returnedNode.Architecture != node.Architecture ||
		returnedNode.CPUCores != node.CPUCores ||
		returnedNode.MemoryBytes != node.MemoryBytes {
			t.Errorf("Returned node not the same node")
		}
	if returnedNode.Status != NodeOnline {
		t.Errorf("Node status not properly set to online")
	}
	
}

type fakeNode struct {
    IDx           string
    Hostname      string
    OS            string
    Architecture  string
    CPUCores      int
    MemoryBytes   uint64
    LastHeartbeat time.Time
	Status  NodeStatus 
}


func TestInvalidJSON(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	node := fakeNode{
		IDx:          "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	body, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/nodes/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Invalid json not properly accounted for")
	}
	invalidJson := "{invalid json"	
	req = httptest.NewRequest("POST", "/nodes/register", strings.NewReader(invalidJson))
	rec = httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp = rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Invalid json not properly accounted for")
	}
}

func TestEmptyNodeID(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	json, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/nodes/register", bytes.NewReader(json))
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Empty node id not properly accounted for")
	}
}

func TestWrongHTTPMethod(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	json, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/nodes/register", bytes.NewReader(json))
	rec := httptest.NewRecorder()
	
	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Incorrect method not properly accounted for")
	}
}
