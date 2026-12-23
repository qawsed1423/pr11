package main

import (
	"log"
	"net/http"

	httpx "example.com/pr11/internal/http"
	"example.com/pr11/internal/http/handlers"
	"example.com/pr11/internal/repo"
)

func main() {
	repo := repo.NewNoteRepoMem()
	h := &handlers.Handler{Repo: repo}
	r := httpx.NewRouter(h)
	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
