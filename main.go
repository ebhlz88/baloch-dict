package main

import (
	"log"
	"net/http"

	"github.com/ebhlz88/baloch-dict/handlers"
	"github.com/ebhlz88/baloch-dict/repository"
	"github.com/ebhlz88/baloch-dict/routes"
)

func main() {
	r, err := repository.InitDB("localhost", "5432", "postgres", "kordani", "baloch-dict")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	r.Ping()
	r.AutoMigrate()
	handler := handlers.NewHandler(r)
	router := routes.NewRouter(handler)
	router.InitRoutes()

	log.Fatal(http.ListenAndServe(":8080", router.GetRouter()))
	defer r.Close()

}
