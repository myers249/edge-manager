package controlplane

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRegisterNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	node := RegisterNodeRequest{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:     8,
		MemoryBytes:  1024,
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
	IDx          string
	Hostname     string
	OS           string
	Architecture string
	CPUCores     int
	MemoryBytes  uint64
}

func TestInvalidJSON(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	node := fakeNode{
		IDx:          "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:     8,
		MemoryBytes:  1024,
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
	node := RegisterNodeRequest{
		ID:           "",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:     8,
		MemoryBytes:  1024,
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
		t.Errorf("Empty node id not properly accounted for")
	}
}

func TestWrongHTTPMethod(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	node := RegisterNodeRequest{
		ID:           "node-1",
		Hostname:     "host",
		OS:           "OS",
		Architecture: "Arch",
		CPUCores:     8,
		MemoryBytes:  1024,
	}
	body, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("PUT", "/nodes/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Incorrect method not properly accounted for")
	}
}

func TestGetNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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

	err := s.registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/nodes/node-1", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)
	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected application/json, got %q", resp.Header.Get("Content-Type"))
	}

	var returnedNode Node
	err = json.NewDecoder(resp.Body).Decode(&returnedNode)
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

func TestGetUnkownNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)

	req := httptest.NewRequest("GET", "/nodes/node-1", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)
	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestUpdateHeartbeat(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	err := s.registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	registered_node, err := s.registry.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	hb := registered_node.LastHeartbeat

	req := httptest.NewRequest("POST", "/nodes/node-1/heartbeat", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	updated_node, err := s.registry.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated_node.LastHeartbeat.Before(hb) {
		t.Errorf("Heartbeat not updated")
	}
}

func TestUpdateHeartbeatUnknownNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)

	req := httptest.NewRequest("POST", "/nodes/node-1/heartbeat", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestMarkDisconnected(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	err := s.registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/nodes/node-1/disconnect", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	updated_node, err := s.registry.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated_node.Status != NodeDisconnected {
		t.Errorf("Node not disconnected")
	}
}
func TestMarkDisconnectedUnknownNode(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)

	req := httptest.NewRequest("POST", "/nodes/node-1/disconnect", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}
func TestHeartbeatAfterDisconnect(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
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
	err := s.registry.Register(node)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/nodes/node-1/disconnect", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	updated_node, err := s.registry.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated_node.Status != NodeDisconnected {
		t.Errorf("Node not disconnected")
	}
	req = httptest.NewRequest("POST", "/nodes/node-1/heartbeat", nil)
	rec = httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp = rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	updated_node, err = s.registry.Get(node.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated_node.Status != NodeDisconnected {
		t.Errorf("Node not disconnected")
	}
}

func TestGetAllServerRequest(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	node1 := Node{
		ID:            "node-1",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	node2 := Node{
		ID:            "node-2",
		Hostname:      "host",
		OS:            "OS",
		Architecture:  "Arch",
		CPUCores:      8,
		MemoryBytes:   1024,
		LastHeartbeat: time.Now(),
		Status:        NodeDisconnected,
	}
	err := s.registry.Register(node1)
	if err != nil {
		t.Fatal(err)
	}
	err = s.registry.Register(node2)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/nodes", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	nodes := []Node{}
	err = json.NewDecoder(resp.Body).Decode(&nodes)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) > 2 ||
		(node1.ID != nodes[0].ID && node1.ID != nodes[1].ID) ||
		(node2.ID != nodes[0].ID && node2.ID != nodes[1].ID) {
		t.Errorf("Both nodes not present")
	}
}

func TestGetAllEmptyServer(t *testing.T) {
	r := NewRegistry()
	s := NewServer(r)
	req := httptest.NewRequest("GET", "/nodes", nil)
	rec := httptest.NewRecorder()

	s.ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	nodes := []Node{}
	err := json.NewDecoder(resp.Body).Decode(&nodes)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 0 {
		t.Errorf("Expected empty json array")
	}
}
