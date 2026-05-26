package main

import (
	"golang_project/handlers"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/top", handlers.GetTopHandler)
	http.HandleFunc("/api/search", handlers.SearchHandler)

	log.Println("Сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
