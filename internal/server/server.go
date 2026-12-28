package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/balnuroraztai/assignment2/internal/model"
	"github.com/balnuroraztai/assignment2/internal/store"
)

type Server struct {
	data     *store.Store[string, string]
	requests atomic.Int64
	started  time.Time
}

func NewServer(data *store.Store[string, string]) *Server {
	return &Server{
		data:    data,
		started: time.Now(),
	}
}

func (s *Server) Stats() model.Stats {
	return model.Stats{
		Requests:      s.requests.Load(),
		Keys:          len(s.data.Snapshot()),
		UptimeSeconds: int64(time.Since(s.started).Seconds()),
	}
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("JSON encoding error:", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, model.ErrorResponse{
		Error: message,
	})
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}

func (s *Server) getAll(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.data.Snapshot())
}
func (s *Server) postData(w http.ResponseWriter, r *http.Request) {
	var pair model.Pair

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&pair); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if pair.Key == "" || pair.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}

	s.data.Set(pair.Key, pair.Value)
	writeJSON(w, http.StatusCreated, pair)
}

func (s *Server) getData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	value, ok := s.data.Get(key)

	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	writeJSON(w, http.StatusOK, model.Pair{
		Key:   key,
		Value: value,
	})
}

func (s *Server) deleteData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if !s.data.Delete(key) {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"deleted": key,
	})
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /data", s.postData)
	mux.HandleFunc("GET /data", s.getAll)
	mux.HandleFunc("GET /data/{key}", s.getData)
	mux.HandleFunc("DELETE /data/{key}", s.deleteData)
	mux.HandleFunc("GET /stats", s.getStats)

	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/data/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "path not found")
	})

	return s.countRequests(mux)
}
