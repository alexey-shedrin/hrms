package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/user/hrms/database"
	"github.com/user/hrms/models"
)

var ErrUnauthorized = errors.New("unauthorized")

// LoginHandler handles user login
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get employee from database
	employee, err := database.GetEmployeeByID(req.EmployeeID)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Verify password
	if !database.VerifyPassword(employee.PasswordHash, req.Password) {
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate session token (simple token for now, use JWT in production)
	sessionToken := generateSessionToken(req.EmployeeID)

	// Store session in memory (in production use Redis or database)
	storeSession(req.EmployeeID, sessionToken)

	response := models.LoginResponse{
		Status:       "success",
		SessionToken: sessionToken,
		EmployeeID:   employee.ID,
		Name:         employee.Name,
	}

	respondJSON(w, http.StatusOK, response)
}

// LogoutHandler handles user logout
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	sessionToken := r.Header.Get("Authorization")
	if sessionToken != "" {
		// Remove "Bearer " prefix if present
		if len(sessionToken) > 7 && sessionToken[:7] == "Bearer " {
			sessionToken = sessionToken[7:]
		}
		removeSession(sessionToken)
	}

	response := map[string]string{"status": "success", "message": "Logged out"}
	respondJSON(w, http.StatusOK, response)
}

func respondJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, code int, message string) {
	response := models.ErrorResponse{
		Status:  "error",
		Message: message,
	}
	respondJSON(w, code, response)
}

// Session storage (in-memory for simplicity)
var sessions = make(map[string]int) // token -> employeeID

func storeSession(employeeID int, token string) {
	sessions[token] = employeeID
}

func getSessionEmployeeID(token string) (int, bool) {
	employeeID, exists := sessions[token]
	return employeeID, exists
}

func removeSession(token string) {
	delete(sessions, token)
}

// getAuthenticatedEmployeeID extracts employee ID from Authorization header
func getAuthenticatedEmployeeID(r *http.Request) (int, error) {
	sessionToken := r.Header.Get("Authorization")
	if sessionToken == "" {
		return 0, ErrUnauthorized
	}

	// Remove "Bearer " prefix if present
	if len(sessionToken) > 7 && sessionToken[:7] == "Bearer " {
		sessionToken = sessionToken[7:]
	}

	employeeID, exists := getSessionEmployeeID(sessionToken)
	if !exists {
		return 0, ErrUnauthorized
	}

	return employeeID, nil
}

// generateSessionToken generates a simple session token
func generateSessionToken(employeeID int) string {
	// In production, use JWT or a more secure method
	return "token_" + strconv.Itoa(employeeID) + "_" + strconv.FormatInt(int64(getRandomInt()), 10)
}

// getRandomInt returns a random integer
func getRandomInt() int {
	return 123456 // Placeholder, use rand in production
}
