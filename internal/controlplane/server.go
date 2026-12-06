package controlplane

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Server struct {
	registry *Registry
	mux      *http.ServeMux
}

type RegisterNodeRequest struct {
	ID           string `json:"id"`
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	CPUCores     int    `json:"cpu_cores"`
	MemoryBytes  uint64 `json:"memory_bytes"`
}

func NewServer(registry *Registry) *Server {
	s := &Server{
		registry: registry,
		mux:      http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) registerNode(w http.ResponseWriter, r *http.Request) {
	var nodeRequest RegisterNodeRequest
	err := json.NewDecoder(r.Body).Decode(&nodeRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	node := Node{
		ID:           nodeRequest.ID,
		Hostname:     nodeRequest.Hostname,
		OS:           nodeRequest.OS,
		Architecture: nodeRequest.Architecture,
		CPUCores:     nodeRequest.CPUCores,
		MemoryBytes:  nodeRequest.MemoryBytes,
	}
	err = s.registry.Register(node)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	node, err := s.registry.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(node)
}

func (s *Server) updateHeartbeat(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.registry.UpdateHeartbeat(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) markDisconnected(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.registry.MarkDisconnected(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getAll(w http.ResponseWriter, r *http.Request) {
	nodes := s.registry.GetAll()
	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(nodes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(buf.Bytes())
	if err != nil {
		fmt.Printf("Header write error in Server.getAll %v", err)
	}
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /nodes/register", s.registerNode)
	s.mux.HandleFunc("GET /nodes/{id}", s.getNode)
	s.mux.HandleFunc("POST /nodes/{id}/heartbeat", s.updateHeartbeat)
	s.mux.HandleFunc("POST /nodes/{id}/disconnect", s.markDisconnected)
	s.mux.HandleFunc("GET /nodes", s.getAll)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
