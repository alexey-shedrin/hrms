package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/user/hrms/database"
	"github.com/user/hrms/models"
)

// GetReportHandler generates efficiency report for an employee
func GetReportHandler(w http.ResponseWriter, r *http.Request) {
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

	// Calculate efficiency components
	performanceWeighted := employee.Performance * 0.4
	kpiWeighted := (employee.KPI * 100) * 0.4
	salaryWeighted := calculateNormalizedSalary(employee.Salary) * 0.2

	calculation := map[string]float64{
		"performance_weighted": performanceWeighted,
		"kpi_weighted":         kpiWeighted,
		"salary_weighted":      salaryWeighted,
	}

	report := models.EfficiencyReport{
		Status:          "success",
		Employee:        employee,
		EfficiencyScore: employee.EfficiencyScore,
		Calculation:     calculation,
	}

	respondJSON(w, http.StatusOK, report)
}

// calculateNormalizedSalary normalizes salary to 0-100 scale
func calculateNormalizedSalary(salary float64) float64 {
	maxSalary := 200000.0
	normalized := (salary / maxSalary) * 100
	if normalized > 100 {
		normalized = 100
	}
	return normalized
}
