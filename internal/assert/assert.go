package assert 

import (
	"testing"
)

func IsEqual[v comparable](t *testing.T, got, want v) {
	t.Helper()

	if got != want {
		t.Errorf("got %v: want %v", got, want)
	}
}
