package main

import (
	"log"
	"net/http"
)

// /healthz endpoint
func healthCheck(rw http.ResponseWriter, req *http.Request) {
	rw.WriteHeader(http.StatusOK)
	rw.Header().Set("Content-Type", "text/plain; charset=utf8")
	_, err := rw.Write([]byte("OK"))
	if err != nil {
		log.Printf("Could not write response text in health check page: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()
	log.Println("Creating handler for root in current directory.")
	mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))
	mux.HandleFunc("/healthz", healthCheck)

	serverConfig := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Printf("Starting http server on port: %s", serverConfig.Addr)
	log.Fatal(serverConfig.ListenAndServe())
}
