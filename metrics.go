package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) FileserverHits() int32 {
	return cfg.fileserverHits.Load()
}

func (cfg *apiConfig) ResetFileserverHits() {
	cfg.fileserverHits.Store(0)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w,
		`<html>
				<body>
    				<h1>Welcome, Chirpy Admin</h1>
    				<p>Chirpy has been visited %d times!</p>
				</body>
			</html>`,
		cfg.FileserverHits())
}

func (cfg *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	cfg.ResetFileserverHits()
	w.WriteHeader(http.StatusOK)
}
