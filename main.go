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

func main() {
	// create counter
	apiCfg := apiConfig{}
	// create server multiplexer
	mux := http.NewServeMux()
	log.Println("Creating handler for root in current directory.")
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /healthz", healthCheck)
	mux.Handle("GET /metrics", apiCfg.middlewareMetricsOut())
	mux.Handle("POST /reset", apiCfg.middlewareMetricsReset())

	serverConfig := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Printf("Starting http server on port: %s", serverConfig.Addr)
	log.Fatal(serverConfig.ListenAndServe())
}

// /healthz endpoint
func healthCheck(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain; charset=utf8")
	_, err := w.Write([]byte("OK"))
	if err != nil {
		log.Printf("Could not write response text in health check page: %v", err)
	}
}

// update metrics on page hits
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

// output metrics
func (cfg *apiConfig) middlewareMetricsOut() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "text/plain; charset=utf8")
		w.Write([]byte(fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())))
	})
}

// reset metrics
func (cfg *apiConfig) middlewareMetricsReset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		cfg.fileserverHits.Store(0)
	})
}
