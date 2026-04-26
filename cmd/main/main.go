package main

import (
	"bookstore/pkg/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()
	routes.RegisterBookstoreRoutes(router)
	log.Fatal(http.ListenAndServe(":8080", router))
}
