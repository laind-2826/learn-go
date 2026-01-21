package models

type Employee struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	DepartmentId int64   `json:"department_id"`
	Age          int     `json:"age"`
	Position     string  `json:"position"`
	Salary       float64 `json:"salary"`
}
