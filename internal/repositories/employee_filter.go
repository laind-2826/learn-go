package repositories

type EmployeeFilter struct {
	Limit        int
	Offset       int
	DepartmentID *int64
	Name         *string
	Age          *int
	Position     *string
	Salary       *float64
}
