package main

import (
	"log"
	"net/http"
	"path/filepath"

	"github.com/albbeltran/go-crud-api/cmd/database"
	"github.com/albbeltran/go-crud-api/cmd/handlers"
	"github.com/albbeltran/go-crud-api/cmd/repositories"
	"github.com/albbeltran/go-crud-api/cmd/routes"
)

func main() {
	dbPath := filepath.Join("data", "school_management.db")
	db, err := database.NewDatabase(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	studentRepo := repositories.NewStudentRepository(db)
	subjectRepo := repositories.NewSubjectRepository(db)
	gradeRepo := repositories.NewGradeRepository(db)

	studentHandler := handlers.NewStudentHandler(studentRepo)
	subjectHandler := handlers.NewSubjectHandler(subjectRepo)
	gradeHandler := handlers.NewGradeHandler(gradeRepo)

	routes.SetupStudentRoutes(studentHandler)
	routes.SetupSubjectRoutes(subjectHandler)
	routes.SetupGradeRoutes(gradeHandler)

	port := ":3030"
	log.Printf("Server starting on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
