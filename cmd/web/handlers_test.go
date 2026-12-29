package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/Pradhyumna789/snippetBox/internal/assert"
)

func TestPing(t *testing.T) {
	recorder := httptest.NewRecorder()

	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	Ping(recorder, req)

	res := recorder.Result()
	defer res.Body.Close()

	assert.IsEqual(t, res.StatusCode, http.StatusOK)

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	trimmedBody := bytes.TrimSpace(body)	

	assert.IsEqual(t, string(trimmedBody), "OK")
}

