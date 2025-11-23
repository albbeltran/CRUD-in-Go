package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/albbeltran/go-crud-api/cmd/models"
	"github.com/albbeltran/go-crud-api/cmd/repositories"
)

type StudentHandler struct {
	repo *repositories.StudentRepository
}

func NewStudentHandler(repo *repositories.StudentRepository) *StudentHandler {
	return &StudentHandler{repo: repo}
}

func (h *StudentHandler) HandleStudents(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/api/students/" {
		switch r.Method {
		case "GET":
			h.getAllStudents(w, r)
		case "POST":
			h.createStudent(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	} else {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) != 3 || parts[0] != "api" || parts[1] != "students" {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case "GET":
			h.getStudent(w, r, id)
		case "PUT":
			h.updateStudent(w, r, id)
		case "DELETE":
			h.deleteStudent(w, r, id)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (h *StudentHandler) getAllStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.repo.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func (h *StudentHandler) getStudent(w http.ResponseWriter, r *http.Request, id int) {
	student, err := h.repo.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}

func (h *StudentHandler) createStudent(w http.ResponseWriter, r *http.Request) {
	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	student, err := h.repo.Create(student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(student)
}

func (h *StudentHandler) updateStudent(w http.ResponseWriter, r *http.Request, id int) {
	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	student.StudentID = id
	student, err := h.repo.Update(id, student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}

func (h *StudentHandler) deleteStudent(w http.ResponseWriter, r *http.Request, id int) {
	err := h.repo.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
