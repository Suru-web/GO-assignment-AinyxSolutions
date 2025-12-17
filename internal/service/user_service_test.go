package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		now      time.Time
		expected int
	}{
		{
			name:     "birthday already occurred this year",
			dob:      time.Date(2000, 1, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "birthday yet to occur this year",
			dob:      time.Date(2000, 12, 10, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			expected: 24,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(2000, 6, 1, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := calculateAge(tt.dob, tt.now)
			if age != tt.expected {
				t.Errorf("expected age %d, got %d", tt.expected, age)
			}
		})
	}
}
