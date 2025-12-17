package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Person born in 1990, current year 2024",
			dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			expected: 34, // Approximate, will vary based on current date
		},
		{
			name:     "Person born today",
			dob:      time.Now(),
			expected: 0,
		},
		{
			name:     "Person born one year ago",
			dob:      time.Now().AddDate(-1, 0, 0),
			expected: 1,
		},
		{
			name:     "Person born 25 years ago",
			dob:      time.Now().AddDate(-25, 0, 0),
			expected: 25,
		},
		{
			name:     "Person born 50 years ago",
			dob:      time.Now().AddDate(-50, 0, 0),
			expected: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateAge(tt.dob)
			if result != tt.expected {
				t.Errorf("CalculateAge() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateAge_BirthdayNotYet(t *testing.T) {
	// Test case where birthday hasn't occurred this year
	now := time.Now()
	dob := time.Date(now.Year()-25, now.Month()+1, now.Day(), 0, 0, 0, 0, time.UTC)
	
	result := CalculateAge(dob)
	expected := 24 // Should be 24, not 25, since birthday hasn't occurred
	
	if result != expected {
		t.Errorf("CalculateAge() = %v, want %v (birthday not yet occurred)", result, expected)
	}
}

func TestUser_ToResponse(t *testing.T) {
	dob := time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)
	user := &User{
		ID:   1,
		Name: "Alice",
		DOB:  dob,
	}

	// Test with age
	response := user.ToResponse(true)
	if response.ID != 1 {
		t.Errorf("Expected ID 1, got %d", response.ID)
	}
	if response.Name != "Alice" {
		t.Errorf("Expected Name 'Alice', got '%s'", response.Name)
	}
	if response.DOB != "1990-05-10" {
		t.Errorf("Expected DOB '1990-05-10', got '%s'", response.DOB)
	}
	if response.Age == nil {
		t.Error("Expected age to be set, got nil")
	}

	// Test without age
	responseNoAge := user.ToResponse(false)
	if responseNoAge.Age != nil {
		t.Error("Expected age to be nil when includeAge is false")
	}
}

