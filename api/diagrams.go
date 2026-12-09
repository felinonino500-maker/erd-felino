package handler

import (
	"erdstudio/internal/erd"
	"net/http"
)

var h = erd.Handler{}

func Handler(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }
