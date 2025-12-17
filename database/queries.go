package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/user/hrms/models"
)

// GetEmployeeByID retrieves an employee by ID
func GetEmployeeByID(id int) (*models.Employee, error) {
	query := `
		SELECT id, name, birth_date, position, password_hash, manager_id,
		       department, city, salary, performance, kpi, created_at, updated_at
		FROM employees
		WHERE id = $1
	`

	employee := &models.Employee{}
	err := db.QueryRowContext(context.Background(), query, id).Scan(
		&employee.ID,
		&employee.Name,
		&employee.BirthDate,
		&employee.Position,
		&employee.PasswordHash,
		&employee.ManagerID,
		&employee.Department,
		&employee.City,
		&employee.Salary,
		&employee.Performance,
		&employee.KPI,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("employee not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error querying employee: %w", err)
	}

	// Calculate efficiency score
	employee.EfficiencyScore = CalculateEfficiency(employee)

	return employee, nil
}

// GetAllSubordinates retrieves all subordinates of a manager
func GetAllSubordinates(managerID int) ([]models.Employee, error) {
	query := `
		SELECT id, name, birth_date, position, password_hash, manager_id,
		       department, city, salary, performance, kpi, created_at, updated_at
		FROM employees
		WHERE manager_id = $1
		ORDER BY name ASC
	`

	rows, err := db.QueryContext(context.Background(), query, managerID)
	if err != nil {
		return nil, fmt.Errorf("error querying subordinates: %w", err)
	}
	defer rows.Close()

	var subordinates []models.Employee

	for rows.Next() {
		employee := models.Employee{}
		err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.BirthDate,
			&employee.Position,
			&employee.PasswordHash,
			&employee.ManagerID,
			&employee.Department,
			&employee.City,
			&employee.Salary,
			&employee.Performance,
			&employee.KPI,
			&employee.CreatedAt,
			&employee.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning subordinate: %w", err)
		}

		employee.EfficiencyScore = CalculateEfficiency(&employee)
		subordinates = append(subordinates, employee)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating subordinates: %w", err)
	}

	return subordinates, nil
}

// VerifyPassword checks if the given password matches the stored hash
func VerifyPassword(storedHash, password string) bool {
	// In production, use bcrypt
	// For now, this is a placeholder
	return storedHash == password
}

// UpdateEmployee updates employee information
func UpdateEmployee(employee *models.Employee) error {
	query := `
		UPDATE employees
		SET name = $1, position = $2, department = $3, city = $4, salary = $5, 
		    performance = $6, kpi = $7, updated_at = $8
		WHERE id = $9
	`

	_, err := db.ExecContext(context.Background(), query,
		employee.Name,
		employee.Position,
		employee.Department,
		employee.City,
		employee.Salary,
		employee.Performance,
		employee.KPI,
		time.Now(),
		employee.ID,
	)

	if err != nil {
		return fmt.Errorf("error updating employee: %w", err)
	}

	return nil
}

// CalculateEfficiency calculates the efficiency score
// Formula: (performance * 0.4) + (kpi * 0.4) + (normalized_salary * 0.2)
func CalculateEfficiency(employee *models.Employee) float64 {
	// Normalize KPI (if it's 0-1 scale)
	kpiNormalized := employee.KPI * 100 // Convert to percentage if needed

	// Normalize salary (assuming max salary is around 200000)
	maxSalary := 200000.0
	salaryNormalized := (employee.Salary / maxSalary) * 100
	if salaryNormalized > 100 {
		salaryNormalized = 100
	}

	// Calculate weighted score
	score := (employee.Performance * 0.4) + (kpiNormalized * 0.4) + (salaryNormalized * 0.2)

	// Return with 2 decimal places precision
	return float64(int(score*100)) / 100
}

// CreateEmployee creates a new employee record
func CreateEmployee(employee *models.Employee) error {
	query := `
		INSERT INTO employees (name, birth_date, position, password_hash, manager_id, 
		                       department, city, salary, performance, kpi, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id
	`

	now := time.Now()
	err := db.QueryRowContext(context.Background(), query,
		employee.Name,
		employee.BirthDate,
		employee.Position,
		employee.PasswordHash,
		employee.ManagerID,
		employee.Department,
		employee.City,
		employee.Salary,
		employee.Performance,
		employee.KPI,
		now,
		now,
	).Scan(&employee.ID)

	if err != nil {
		return fmt.Errorf("error creating employee: %w", err)
	}

	return nil
}
