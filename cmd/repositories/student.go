package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/albbeltran/go-crud-api/cmd/database"
	"github.com/albbeltran/go-crud-api/cmd/models"
)

type StudentRepository struct {
	DB *database.Database
}

func NewStudentRepository(db *database.Database) *StudentRepository {
	return &StudentRepository{DB: db}
}

func (r *StudentRepository) GetAll() ([]models.Student, error) {
	rows, err := r.DB.GetDB().Query("SELECT student_id, name, \"group\", email FROM students")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var student models.Student
		err := rows.Scan(&student.StudentID, &student.Name, &student.Group, &student.Email)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, nil
}

func (r *StudentRepository) Create(student models.Student) (models.Student, error) {
	result, err := r.DB.GetDB().Exec("INSERT INTO students (name, \"group\", email) VALUES (?, ?, ?)",
		student.Name, student.Group, student.Email)
	if err != nil {
		return models.Student{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Student{}, err
	}

	student.StudentID = int(id)
	return student, nil
}

func (r *StudentRepository) GetByID(id int) (models.Student, error) {
	var student models.Student
	err := r.DB.GetDB().QueryRow("SELECT student_id, name, \"group\", email FROM students WHERE student_id = ?", id).
		Scan(&student.StudentID, &student.Name, &student.Group, &student.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Student{}, fmt.Errorf("student with ID %d not found", id)
		}
		return models.Student{}, fmt.Errorf("error fetching student: %w", err)
	}
	return student, nil
}

func (r *StudentRepository) Update(id int, student models.Student) (models.Student, error) {
	if student.Name == "" || student.Email == "" {
		return models.Student{}, errors.New("invalid student data: name and email are required")
	}

	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM students WHERE student_id = ?)", id).Scan(&exists)
	if err != nil {
		return models.Student{}, fmt.Errorf("error checking student existence: %w", err)
	}

	if !exists {
		return models.Student{}, fmt.Errorf("student with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec(
		"UPDATE students SET name = ?, \"group\" = ?, email = ? WHERE student_id = ?",
		student.Name,
		student.Group,
		student.Email,
		id,
	)
	if err != nil {
		return models.Student{}, fmt.Errorf("failed to update student: %w", err)
	}

	student.StudentID = id
	return student, nil
}

func (r *StudentRepository) Delete(id int) error {
	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM students WHERE student_id = ?)", id).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error checking student existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("student with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec("DELETE FROM students WHERE student_id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete student: %w", err)
	}

	return nil
}
