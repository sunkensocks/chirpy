package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	serverConfig := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Creating handler for root in current directory.")
	mux.Handle("/", http.FileServer(http.Dir(".")))

	log.Printf("Starting http server on port: %s", serverConfig.Addr)
	log.Fatal(serverConfig.ListenAndServe())
}
