package server

import (
	"fmt"
	"net/http"
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "issue_house server is running\n")
	})

	mux.HandleFunc("GET /projects", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "list of projects\n")
	})

	mux.HandleFunc("POST /projects", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "project created\n")
	})

	mux.HandleFunc("GET /projects/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		fmt.Fprintf(w, "project detail: %s\n", id)
	})

	return mux
}
