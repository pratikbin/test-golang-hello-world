package main

import (
	"net/http"

	"example.com/hello-world/internal/handlers"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	handlers.HelloAPI(w, r)
}
