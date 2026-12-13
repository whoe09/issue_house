package main

import (
	"log"
	"net/http"

	"github.com/chojo5195/issue_house/internal/server"
)

func main() {
	handler := server.NewHandler()
	log.Println("starting server on :8081")
	err := http.ListenAndServe(":8081", handler)
	if err != nil {
		log.Fatal(err)
	}
}
