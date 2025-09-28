package main

import (
	"log"
	"net/http"

	"github.com/ebhlz88/baloch-dict/config"
	"github.com/ebhlz88/baloch-dict/handlers"
	"github.com/ebhlz88/baloch-dict/repository"
	"github.com/ebhlz88/baloch-dict/routes"
)

func main() {
	err := config.InitEnv()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	r, err := repository.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	if err := r.Ping(); err == nil {
		log.Println("Database connected successfully")
	}
	r.AutoMigrate()
	userRepository := repository.NewUserRepository(r.GETDB())
	userHandler := handlers.NewUserHandler(userRepository)
	router := routes.NewRouter(userHandler)
	router.InitRoutes()

	log.Fatal(http.ListenAndServe(":8080", router.GetRouter()))
	defer r.Close()

}
