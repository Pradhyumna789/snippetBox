package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/Pradhyumna789/snippetBox/internal/assert"
)

func TestCommonHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()

	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	commonHeaders(next).ServeHTTP(recorder, req)

	res := recorder.Result()
	defer res.Body.Close()

	expectedValue := "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com"
	assert.IsEqual(t, res.Header.Get("Content-Security-Policy"), expectedValue)

	expectedValue = "origin-when-cross-origin"
	assert.IsEqual(t, res.Header.Get("Referrer-Policy"), expectedValue)

	expectedValue = "nosniff"
	assert.IsEqual(t, res.Header.Get("X-Content-Type-Options"), expectedValue)

	expectedValue = "deny"
	assert.IsEqual(t, res.Header.Get("X-Frame-Options"), expectedValue)

	expectedValue = "0"
	assert.IsEqual(t, res.Header.Get("X-XSS-Protection"), expectedValue)

	expectedValue = "Go"
	assert.IsEqual(t, res.Header.Get("Server"), expectedValue)

	assert.IsEqual(t, res.StatusCode, http.StatusOK)

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	assert.IsEqual(t, string(body), "OK")
}
