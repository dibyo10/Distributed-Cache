package node

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request){

	key:=r.URL.Query().Get("key")

	if key==""{
		http.Error(w, "Missing key", http.StatusBadRequest)
		return
	}

	n,ok:= s.cache.Get(key)

	if !ok{
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(getResponse{Value: n})

 
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request){

   var req setRequest
   if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
       http.Error(w, "invalid JSON", http.StatusBadRequest)
       return
    }

	if req.Key==""{
		http.Error(w, "Cache key not passed", http.StatusBadRequest)
        return
	}
	s.cache.Put(req.Key, req.Value)
	json.NewEncoder(w).Encode(statusResponse{Status: "ok"})
}
