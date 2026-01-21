package repositories

import (
	"database/sql"
	"fmt"
	"mini-go-project/internal/models"
	"strings"
)

type EmployeeRepository interface {
	GetAll(filter EmployeeFilter) ([]models.Employee, error)
	Count(filter EmployeeFilter) (int, error)
	Create(params *models.Employee) error
	Update(params *models.Employee) error
	UpdateColumns(id int, columns map[string]interface{}) error
	Delete(id int) error
	GetByID(id int) (*models.Employee, error)
}

type employeeRepo struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepo{db: db}
}
func (r *employeeRepo) GetAll(filter EmployeeFilter) ([]models.Employee, error) {
	query := `
		SELECT id, name, email, department_id, age, position, salary
		FROM employees
		WHERE 1=1
	`

	var args []any

	if filter.DepartmentID != nil {
		query += " AND department_id = ?"
		args = append(args, *filter.DepartmentID)
	}

	query += " ORDER BY id DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}

	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(
			&e.ID,
			&e.Name,
			&e.Email,
			&e.DepartmentId,
			&e.Age,
			&e.Position,
			&e.Salary,
		); err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	return employees, nil
}

func (r *employeeRepo) Count(filter EmployeeFilter) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM employees
		WHERE 1=1
	`
	var args []any

	if filter.DepartmentID != nil {
		query += " AND department_id = ?"
		args = append(args, *filter.DepartmentID)
	}

	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *employeeRepo) Create(params *models.Employee) error {
	result, err := r.db.Exec(`
		INSERT INTO employees (name, email, department_id, age, position, salary)
		VALUES (?, ?, ?, ?, ?, ?)
	`, params.Name, params.Email, params.DepartmentId, params.Age, params.Position, params.Salary)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	params.ID = id
	return nil
}

func (r *employeeRepo) Update(params *models.Employee) error {
	_, err := r.db.Exec(`
		UPDATE employees
		SET name = ?, email = ?, department_id = ?, age = ?, position = ?, salary = ?
		WHERE id = ?
	`, params.Name, params.Email, params.DepartmentId, params.Age, params.Position, params.Salary, params.ID)
	return err
}

func (r *employeeRepo) UpdateColumns(id int, columns map[string]interface{}) error {
	if len(columns) == 0 {
		return nil
	}

	query := "UPDATE employees SET "
	var args []any
	var updates []string

	for col, val := range columns {
		updates = append(updates, fmt.Sprintf("%s = ?", col))
		args = append(args, val)
	}

	query += strings.Join(updates, ", ")
	query += " WHERE id = ?"
	args = append(args, id)

	_, err := r.db.Exec(query, args...)
	return err
}

func (r *employeeRepo) Delete(id int) error {
	_, err := r.db.Exec(`
		DELETE FROM employees
		WHERE id = ?
	`, id)
	return err
}

func (r *employeeRepo) GetByID(id int) (*models.Employee, error) {
	row := r.db.QueryRow(`
		SELECT id, name, email, department_id, age, position, salary
		FROM employees
		WHERE id = ?
	`, id)

	var e models.Employee
	if err := row.Scan(&e.ID, &e.Name, &e.Email, &e.DepartmentId, &e.Age, &e.Position, &e.Salary); err != nil {
		return nil, err
	}
	return &e, nil
}
