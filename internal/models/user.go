package models

import (
	"encoding/json"
	"time"
)

// User represents the database model.
type User struct {
	ID   int64     `json:"id"`
	Name string    `json:"name" validate:"required,min=1"`
	DOB  time.Time `json:"dob" validate:"required"`
	Age  int       `json:"age,omitempty"`
}

// CreateUserRequest represents the request payload for creating a user.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	DOB  string `json:"dob" validate:"required"`
}

// UpdateUserRequest represents the request payload for updating a user.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	DOB  string `json:"dob" validate:"required"`
}

// UserResponse represents the response payload for user operations.
type UserResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  *int   `json:"age,omitempty"`
}

// UserListResponse represents the response for listing users.
type UserListResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ToResponse converts a User model to UserResponse with age calculation.
func (u *User) ToResponse(includeAge bool) UserResponse {
	dobStr := u.DOB.Format("2006-01-02")
	resp := UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  dobStr,
	}

	if includeAge {
		age := CalculateAge(u.DOB)
		resp.Age = &age
	}

	return resp
}

// CalculateAge calculates the age from a date of birth.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

// MarshalJSON custom marshaling for User to handle DOB as string.
func (u User) MarshalJSON() ([]byte, error) {
	type Alias User
	return json.Marshal(&struct {
		DOB string `json:"dob"`
		*Alias
	}{
		DOB:   u.DOB.Format("2006-01-02"),
		Alias: (*Alias)(&u),
	})
}
