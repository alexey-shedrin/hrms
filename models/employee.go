package models

import "time"

// Employee represents an employee in the system
type Employee struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	BirthDate       *time.Time `json:"birth_date"`
	Position        string     `json:"position"`
	PasswordHash    string     `json:"-"` // Never expose password hash
	ManagerID       *int       `json:"manager_id"`
	Department      string     `json:"department"`
	City            string     `json:"city"`
	Salary          float64    `json:"salary"`
	Performance     float64    `json:"performance"` // 0.0 - 5.0
	KPI             float64    `json:"kpi"`         // 0.0 - 1.0
	EfficiencyScore float64    `json:"efficiency_score"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// LoginRequest represents the login request
type LoginRequest struct {
	EmployeeID int    `json:"employee_id"`
	Password   string `json:"password"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	Status       string `json:"status"`
	SessionToken string `json:"session_token,omitempty"`
	EmployeeID   int    `json:"employee_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Message      string `json:"message,omitempty"`
}

// EfficiencyReport represents the efficiency report for an employee
type EfficiencyReport struct {
	Status          string             `json:"status"`
	Employee        *Employee          `json:"employee"`
	EfficiencyScore float64            `json:"efficiency_score"`
	Calculation     map[string]float64 `json:"calculation"`
}

// SubordinatesResponse represents the list of subordinates
type SubordinatesResponse struct {
	Status  string     `json:"status"`
	Data    []Employee `json:"data"`
	Message string     `json:"message,omitempty"`
}

// EmployeeResponse represents a single employee response
type EmployeeResponse struct {
	Status  string    `json:"status"`
	Data    *Employee `json:"data,omitempty"`
	Message string    `json:"message,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
