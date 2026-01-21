package repositories

import (
	"database/sql"
	"mini-go-project/internal/models"
)

type DepartmentRepository interface {
	Create(dept *models.Department) error
	GetAll() ([]models.Department, error)
	GetEmployeesByID(id int) ([]models.Employee, error)
}

type departmentRepo struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Create(dept *models.Department) error {
	result, err := r.db.Exec("INSERT INTO departments (name) VALUES (?)", dept.Name)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	dept.ID = id
	return nil
}

func (r *departmentRepo) GetAll() ([]models.Department, error) {
	rows, err := r.db.Query("SELECT id, name FROM departments")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var departments []models.Department
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			return nil, err
		}
		departments = append(departments, d)
	}
	return departments, nil
}

func (r *departmentRepo) GetEmployeesByID(id int) ([]models.Employee, error) {
	// Satisfying "Join simple" requirement
	query := `
		SELECT e.id, e.name, e.email, e.department_id, e.age, e.position, e.salary
		FROM employees e
		JOIN departments d ON e.department_id = d.id
		WHERE d.id = ?
	`
	rows, err := r.db.Query(query, id)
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
