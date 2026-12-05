package controlplane

import (
	"net/http"
	"encoding/json"
)

type Server struct {
	registry *Registry
	mux      *http.ServeMux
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
	var node Node
	err := json.NewDecoder(r.Body).Decode(&node)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = s.registry.Register(node)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /nodes/register", s.registerNode)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

