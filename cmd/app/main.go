package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"

	"mini-go-project/internal/handlers"
	"mini-go-project/internal/repositories"
	"mini-go-project/internal/services"
	"mini-go-project/internal/utils"
)

func main() {
	dbConfig, err := utils.LoadDBConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("mysql", dbConfig.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(dbConfig.MaxOpenConns)
	db.SetMaxIdleConns(dbConfig.MaxIdleConns)
	db.SetConnMaxLifetime(dbConfig.MaxLifetime)
	db.SetConnMaxIdleTime(dbConfig.MaxIdleTime)

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect DB:", err)
	}

	// Dependency injection
	employeeRepo := repositories.NewEmployeeRepository(db)
	employeeService := services.NewEmployeeService(employeeRepo)
	employeeHandler := handlers.NewEmployeeHandler(employeeService)

	departmentRepo := repositories.NewDepartmentRepository(db)
	departmentService := services.NewDepartmentService(departmentRepo)
	departmentHandler := handlers.NewDepartmentHandler(departmentService)

	mux := http.NewServeMux()
	// Use Go 1.22+ routing patterns
	mux.HandleFunc("GET /employees", employeeHandler.List)
	mux.HandleFunc("POST /employees", employeeHandler.Create)
	mux.HandleFunc("GET /employees/{id}", employeeHandler.Get)
	mux.HandleFunc("PUT /employees/{id}", employeeHandler.Update)
	mux.HandleFunc("DELETE /employees/{id}", employeeHandler.Delete)

	mux.HandleFunc("GET /departments", departmentHandler.List)
	mux.HandleFunc("POST /departments", departmentHandler.Create)
	mux.HandleFunc("GET /departments/{id}/employees", departmentHandler.GetEmployees)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}
