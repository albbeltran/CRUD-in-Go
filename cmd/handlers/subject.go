package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/albbeltran/go-crud-api/cmd/models"
	"github.com/albbeltran/go-crud-api/cmd/repositories"
)

type SubjectHandler struct {
	repo *repositories.SubjectRepository
}

func NewSubjectHandler(repo *repositories.SubjectRepository) *SubjectHandler {
	return &SubjectHandler{repo: repo}
}

func (h *SubjectHandler) HandleSubjects(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/api/subjects/" {
		switch r.Method {
		case "GET":
			h.getAllSubjects(w, r)
		case "POST":
			h.createSubject(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	} else {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) != 3 || parts[0] != "api" || parts[1] != "subjects" {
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
			h.getSubject(w, r, id)
		case "PUT":
			h.updateSubject(w, r, id)
		case "DELETE":
			h.deleteSubject(w, r, id)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (h *SubjectHandler) getAllSubjects(w http.ResponseWriter, r *http.Request) {
	subjects, err := h.repo.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subjects)
}

func (h *SubjectHandler) getSubject(w http.ResponseWriter, r *http.Request, id int) {
	subject, err := h.repo.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subject)
}

func (h *SubjectHandler) createSubject(w http.ResponseWriter, r *http.Request) {
	var subject models.Subject
	if err := json.NewDecoder(r.Body).Decode(&subject); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdSubject, err := h.repo.Create(subject)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdSubject)
}

func (h *SubjectHandler) updateSubject(w http.ResponseWriter, r *http.Request, id int) {
	var subject models.Subject
	if err := json.NewDecoder(r.Body).Decode(&subject); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	subject.SubjectID = id
	updatedSubject, err := h.repo.Update(id, subject)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedSubject)
}

func (h *SubjectHandler) deleteSubject(w http.ResponseWriter, r *http.Request, id int) {
	err := h.repo.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
