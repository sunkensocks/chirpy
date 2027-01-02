package main

import (
	"encoding/json"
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
	mux.HandleFunc("GET /api/healthz", healthCheck)
	mux.HandleFunc("GET /admin/metrics", apiCfg.middlewareMetricsOut)
	mux.Handle("POST /admin/reset", apiCfg.middlewareMetricsReset())
	mux.HandleFunc("POST /api/validate_chirp", validateChirp)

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
func (cfg *apiConfig) middlewareMetricsOut(w http.ResponseWriter, r *http.Request) {
	page := `
	<html>
		<body>
			<h1>Welcome, Chirpy Admin</h1>
			<p>Chirpy has been visited %d times!</p>
		</body>
	</html>
	`
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(fmt.Sprintf(page, cfg.fileserverHits.Load())))
}

// reset metrics
func (cfg *apiConfig) middlewareMetricsReset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		cfg.fileserverHits.Store(0)
	})
}

// create chirp
func validateChirp(w http.ResponseWriter, r *http.Request) {
	// process client data
	var chrip Chrip
	if err := json.NewDecoder(r.Body).Decode(&chrip); err != nil {
		log.Printf("Decoding json failed with: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	// check length
	if len(chrip.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chrip too long")
		return
	}

	// valid request
	respondWithJSON(w, http.StatusOK, ValidResponse{Valid: true})
}
