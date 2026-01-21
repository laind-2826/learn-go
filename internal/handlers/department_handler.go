package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"mini-go-project/internal/models"
	"mini-go-project/internal/services"
	"mini-go-project/internal/utils"
)

type DepartmentHandler struct {
	service services.DepartmentService
}

func NewDepartmentHandler(s services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{service: s}
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.service.CreateDepartment(&dept); err != nil {
		utils.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSON(w, http.StatusCreated, dept)
}

func (h *DepartmentHandler) List(w http.ResponseWriter, r *http.Request) {
	departments, err := h.service.ListDepartments()
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSON(w, http.StatusOK, departments)
}

func (h *DepartmentHandler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid department ID")
		return
	}

	employees, err := h.service.GetDepartmentEmployees(id)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSON(w, http.StatusOK, employees)
}
