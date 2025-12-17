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

	// Calculate efficiency components per new formula
	kpiPercent := employee.KPI * 100
	ratingPercent := (employee.Performance / 5.0) * 100
	salaryDenominator := 2 * employee.Salary

	index := 0.0
	if salaryDenominator > 0 {
		index = ((kpiPercent + ratingPercent) / salaryDenominator) * 100000
	}

	calculation := map[string]float64{
		"kpi_percent":        kpiPercent,
		"rating_percent":     ratingPercent,
		"salary_denominator": salaryDenominator,
		"index_raw":          index,
	}

	report := models.EfficiencyReport{
		Status:          "success",
		Employee:        employee,
		EfficiencyScore: employee.EfficiencyScore,
		Calculation:     calculation,
	}

	respondJSON(w, http.StatusOK, report)
}
