package node

import (
	"net/http"
	"distributed-cache/internal/cache"
)

type Server struct{
	cache *cache.SafeCache[string]
}


func NewServer(c *cache.SafeCache[string]) *Server {
	return &Server{
		cache: c,
	}
}


func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /get", s.handleGet)
	mux.HandleFunc("POST /set", s.handleSet)
	return mux
}