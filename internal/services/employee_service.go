package services

import (
	"mini-go-project/internal/models"
	"mini-go-project/internal/repositories"
)

type EmployeeService interface {
	ListEmployees(filter repositories.EmployeeFilter) ([]models.Employee, int, error)
	CreateEmployee(params *models.Employee) error
	GetEmployee(id int) (*models.Employee, error)
	UpdateEmployee(id int, updates map[string]interface{}) error
	DeleteEmployee(id int) error
}

type employeeService struct {
	repo repositories.EmployeeRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository) EmployeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) ListEmployees(filter repositories.EmployeeFilter) ([]models.Employee, int, error) {
	employees, err := s.repo.GetAll(filter)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.repo.Count(filter)
	if err != nil {
		return nil, 0, err
	}
	return employees, count, nil
}

func (s *employeeService) CreateEmployee(params *models.Employee) error {
	return s.repo.Create(params)
}

func (s *employeeService) GetEmployee(id int) (*models.Employee, error) {
	return s.repo.GetByID(id)
}

func (s *employeeService) UpdateEmployee(id int, updates map[string]interface{}) error {
	return s.repo.UpdateColumns(id, updates)
}

func (s *employeeService) DeleteEmployee(id int) error {
	return s.repo.Delete(id)
}
