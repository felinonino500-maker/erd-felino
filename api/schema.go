package handler

import (
	"net/http"

	"erdstudio/internal/erd"
)

var schemaHandler = erd.Handler{}

func Handler(w http.ResponseWriter, r *http.Request) {
	schemaHandler.ServeHTTP(w, r)
}
