package main

import (
	"ascii-art-web/backend/handlers"
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", handlers.HandleIndex) //registering routes
	http.HandleFunc("/ascii-art", handlers.HandlerSubmit)

	log.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil)) //starting server and checking for errors

}
