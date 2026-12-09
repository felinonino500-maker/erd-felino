package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"erdstudio/internal/erd"
)

func main() {
	mux := http.NewServeMux()
	api := erd.Handler{}
	mux.Handle("/api/diagrams", api)
	mux.Handle("/_app/health", api)
	mux.Handle("/", http.FileServer(http.Dir("public")))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "3000"
	}
	log.Printf("ERD Studio listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
