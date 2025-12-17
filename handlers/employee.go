package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/user/hrms/database"
	"github.com/user/hrms/models"
)

// GetSubordinatesHandler returns list of subordinates for the authenticated user
func GetSubordinatesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get authenticated employee
	employeeID, err := getAuthenticatedEmployeeID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get subordinates
	subordinates, err := database.GetAllSubordinates(employeeID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching subordinates")
		return
	}

	response := models.SubordinatesResponse{
		Status: "success",
		Data:   subordinates,
	}

	respondJSON(w, http.StatusOK, response)
}

// GetEmployeeHandler returns details for a specific employee
func GetEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get authenticated employee
	_, err := getAuthenticatedEmployeeID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Extract employee ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		respondError(w, http.StatusBadRequest, "Invalid employee ID")
		return
	}

	employeeID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid employee ID")
		return
	}

	// Get employee
	employee, err := database.GetEmployeeByID(employeeID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Employee not found")
		return
	}

	response := models.EmployeeResponse{
		Status: "success",
		Data:   employee,
	}

	respondJSON(w, http.StatusOK, response)
}
