package routes

import (
	"net/http"

	"github.com/albbeltran/go-crud-api/cmd/handlers"
)

func SetupStudentRoutes(studentHandler *handlers.StudentHandler) {
	http.HandleFunc("/api/students/", studentHandler.HandleStudents)
}

func SetupSubjectRoutes(studentHandler *handlers.SubjectHandler) {
	http.HandleFunc("/api/subjects/", studentHandler.HandleSubjects)
}

func SetupGradeRoutes(gradeHandler *handlers.GradeHandler) {
	http.HandleFunc("/api/grades/", gradeHandler.HandleGrades)
}
