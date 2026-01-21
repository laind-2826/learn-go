package services

import (
	"mini-go-project/internal/models"
	"mini-go-project/internal/repositories"
)

type DepartmentService interface {
	CreateDepartment(dept *models.Department) error
	ListDepartments() ([]models.Department, error)
	GetDepartmentEmployees(deptID int) ([]models.Employee, error)
}

type departmentService struct {
	repo repositories.DepartmentRepository
}

func NewDepartmentService(repo repositories.DepartmentRepository) DepartmentService {
	return &departmentService{repo: repo}
}

func (s *departmentService) CreateDepartment(dept *models.Department) error {
	return s.repo.Create(dept)
}

func (s *departmentService) ListDepartments() ([]models.Department, error) {
	return s.repo.GetAll()
}

func (s *departmentService) GetDepartmentEmployees(deptID int) ([]models.Employee, error) {
	return s.repo.GetEmployeesByID(deptID)
}
