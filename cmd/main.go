package main

import (
	"log"
	"net/http"

	"gorm.io/gorm"

	"org-structure-api/internal/handlers"
	"org-structure-api/internal/models"
	"org-structure-api/internal/repositories"
	"org-structure-api/internal/services"
	"org-structure-api/pkg/config"
	"org-structure-api/pkg/database"
	"org-structure-api/pkg/logger"
)

func main() {
	cfg := config.Load()

	logr := logger.New()
	logr.Info("Starting application...")

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close(db)

	if err := autoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	logr.Info("Database migration completed successfully")

	deptRepo := repositories.NewDepartmentRepository(db)
	empRepo := repositories.NewEmployeeRepository(db)

	deptService := services.NewDepartmentService(deptRepo)
	empService := services.NewEmployeeService(empRepo, deptRepo)
	deptHandler := handlers.NewDepartmentHandler(deptService, logr)
	empHandler := handlers.NewEmployeeHandler(empService, logr)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /departments/", deptHandler.CreateDepartment)
	mux.HandleFunc("GET /departments/{id}", deptHandler.GetDepartment)
	mux.HandleFunc("PATCH /departments/{id}", deptHandler.UpdateDepartment)
	mux.HandleFunc("DELETE /departments/{id}", deptHandler.DeleteDepartment)

	mux.HandleFunc("POST /departments/{id}/employees/", empHandler.CreateEmployee)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	serverAddr := cfg.Server.GetServerAddress()
	logr.Info("Server starting on %s", serverAddr)

	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// autoMigrate выполняет автоматическую миграцию моделей
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Department{},
		&models.Employee{},
	)
}
