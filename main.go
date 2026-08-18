package main

import (
	"fmt"
	"log"
	"net/http"
)

func healthHandler(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(`OK`))
}

func main() {
	port := "8080"

	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("./"))))
	mux.Handle("/assets", http.FileServer(http.Dir("./assets")))
	mux.HandleFunc("/healthz", healthHandler)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	fmt.Printf("Listening at port %s\n", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
