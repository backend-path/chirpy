package main

import (
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux() // route request

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	mux.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir("."))))
	mux.Handle("/assets", http.FileServer(http.Dir("/assets/logo.png")))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, req *http.Request) {

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(http.StatusText(http.StatusOK)))
	})

	log.Printf("Serving on port 8080")
	log.Fatal(server.ListenAndServe())
}
