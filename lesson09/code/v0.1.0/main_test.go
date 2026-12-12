package main

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	r := routes()
	for path, status := range map[string]int{"/ping": 200, "/posts": 404} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status || (path == "/ping" && w.Body.String() != `{"message":"pong"}`) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
