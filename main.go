package main

import (
	"fmt"
	"net/http"
)

func main() {
	// need a server, http offers one in http.Server and provide .Addr
	var srv http.Server
	srv.Addr = ":8080"

	// http.Server also needs a handler
	// need to use a router to route incoming request, will use http.ServeMux
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./")))
	srv.Handler = mux

	// start server by using ListenAndServe
	fmt.Printf("Listening at port %s\n", srv.Addr)
	srv.ListenAndServe()
}
