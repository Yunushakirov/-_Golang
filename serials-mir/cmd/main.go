package main

import (
	"fmt"
	"log"
	"net/http"
	"serials-mir/internal/handlers"
	"serials-mir/internal/repository"
)

func main() {
	repo := repository.NewStorage()
	handler := &handlers.Handler{Repo: repo}

	// Эндпоинт для получения данных
	http.HandleFunc("/api/v1/content", handler.GetContentHandler)

	// Раздача нашего сайта index.html
	http.Handle("/", http.FileServer(http.Dir(".")))

	fmt.Println("🚀 SERIALS MIR запущен!")
	fmt.Println("👉 Открой сайт: http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
