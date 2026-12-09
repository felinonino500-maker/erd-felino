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
	handler := erd.Handler{}
	mux.Handle("/api/schema", handler)
	mux.Handle("/_app/health", handler)
	mux.Handle("/", http.FileServer(http.Dir("public")))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "3000"
	}
	log.Printf("ERD Studio listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
