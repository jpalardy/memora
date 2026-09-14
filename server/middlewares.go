package server

import (
	"maps"
	"net/http"
	"net/http/httptest"
)

func overlay(primary, secondary http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := httptest.NewRecorder()
		primary.ServeHTTP(rec, r)

		if rec.Code == http.StatusNotFound {
			secondary.ServeHTTP(w, r)
			return
		}

		maps.Copy(w.Header(), rec.Header())
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	})
}
