// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	router := newRouter()
	tests := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", http.StatusOK},
		// Registered POST routes reject an empty body with 400.
		{"POST", "/commits", http.StatusBadRequest},
		{"POST", "/metadata", http.StatusBadRequest},
		{"POST", "/policy-query", http.StatusBadRequest},
		{"POST", "/commits-local", http.StatusBadRequest},
		{"POST", "/metadata-local", http.StatusBadRequest},
		{"POST", "/policy-query-local", http.StatusBadRequest},
	}

	for _, tt := range tests {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != tt.want {
			t.Errorf("%s %s: got %d, want %d", tt.method, tt.path, w.Code, tt.want)
		}
	}
}
