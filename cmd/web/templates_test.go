package main

import (
	"testing"
	"time"

	"github.com/Pradhyumna789/snippetBox/internal/assert"
)

func TestHumanDate(t *testing.T) {
	tests := []struct{
		name string
		tm time.Time
		want string
	}{
		{
			name: "UTC",
			tm: time.Date(2026, time.December, 28, 7, 13, 0, 0, time.UTC),
			want: "28 Dec 2026 at 07:13",
		},

		{
			name: "CET",
			tm: time.Date(2026, time.December, 28, 7, 13, 0, 0, time.FixedZone("CET", 60*60)),
			want: "28 Dec 2026 at 06:13",
		},

		{
			name: "Empty",
			tm: time.Time{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hd := humanDate(tt.tm)

			assert.IsEqual(t, hd, tt.want)	
		}) 
	}
}
