package main

import (
	"fmt"
	"net/http"
)

func main() {
	port := "8080"

	// http.Server also needs a handler
	// need to use a router to route incoming request, will use http.ServeMux
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./")))
	srv.Handler = mux
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// start server by using ListenAndServe
	fmt.Printf("Listening at port %s\n", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
