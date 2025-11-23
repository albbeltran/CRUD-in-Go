package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/albbeltran/go-crud-api/cmd/models"
	"github.com/albbeltran/go-crud-api/cmd/repositories"
)

type GradeHandler struct {
	repo *repositories.GradeRepository
}

func NewGradeHandler(repo *repositories.GradeRepository) *GradeHandler {
	return &GradeHandler{repo: repo}
}

func (h *GradeHandler) HandleGrades(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if path == "/api/grades/" && r.Method == "POST" {
		h.createGrade(w, r)
		return
	}

	if len(parts) < 2 || parts[0] != "api" || parts[1] != "grades" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	if len(parts) == 3 {
		gradeID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid Grade ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case "PUT":
			h.updateGrade(w, r, gradeID)
		case "DELETE":
			h.deleteGrade(w, r, gradeID)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	if len(parts) == 5 && parts[3] == "student" && r.Method == "GET" {
		gradeID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid Grade ID", http.StatusBadRequest)
			return
		}

		studentID, err := strconv.Atoi(parts[4])
		if err != nil {
			http.Error(w, "Invalid Student ID", http.StatusBadRequest)
			return
		}

		h.getGradeByStudentAndSubject(w, r, studentID, gradeID)
		return
	}

	if len(parts) == 4 && parts[2] == "student" && r.Method == "GET" {
		studentID, err := strconv.Atoi(parts[3])
		if err != nil {
			http.Error(w, "Invalid Student ID", http.StatusBadRequest)
			return
		}

		h.getAllGradesByStudent(w, r, studentID)
		return
	}

	http.Error(w, "Not found", http.StatusNotFound)
}

func (h *GradeHandler) createGrade(w http.ResponseWriter, r *http.Request) {
	var grade models.Grade
	if err := json.NewDecoder(r.Body).Decode(&grade); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdGrade, err := h.repo.Create(grade)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdGrade)
}

func (h *GradeHandler) updateGrade(w http.ResponseWriter, r *http.Request, id int) {
	var grade models.Grade
	if err := json.NewDecoder(r.Body).Decode(&grade); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	grade.GradeID = id
	updatedGrade, err := h.repo.Update(id, grade)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedGrade)
}

func (h *GradeHandler) deleteGrade(w http.ResponseWriter, r *http.Request, id int) {
	err := h.repo.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *GradeHandler) getGradeByStudentAndSubject(w http.ResponseWriter, r *http.Request, studentID, subjectID int) {
	grade, err := h.repo.GetByStudentAndSubject(studentID, subjectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(grade)
}

func (h *GradeHandler) getAllGradesByStudent(w http.ResponseWriter, r *http.Request, studentID int) {
	grades, err := h.repo.GetAllByStudent(studentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(grades)
}
