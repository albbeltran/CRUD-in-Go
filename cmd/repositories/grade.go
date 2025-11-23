package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/albbeltran/go-crud-api/cmd/database"
	"github.com/albbeltran/go-crud-api/cmd/models"
)

type GradeRepository struct {
	DB *database.Database
}

func NewGradeRepository(db *database.Database) *GradeRepository {
	return &GradeRepository{DB: db}
}

func (r *GradeRepository) Create(grade models.Grade) (models.Grade, error) {
	if grade.Grade < 0 || grade.Grade > 10 {
		return models.Grade{}, errors.New("invalid grade: must be between 0 and 10")
	}

	var studentExists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM students WHERE student_id = ?)", grade.StudentID).
		Scan(&studentExists)
	if err != nil || !studentExists {
		return models.Grade{}, fmt.Errorf("student with ID %d not found", grade.StudentID)
	}

	var subjectExists bool
	err = r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM subjects WHERE subject_id = ?)", grade.SubjectID).
		Scan(&subjectExists)
	if err != nil || !subjectExists {
		return models.Grade{}, fmt.Errorf("subject with ID %d not found", grade.SubjectID)
	}

	result, err := r.DB.GetDB().Exec(
		"INSERT INTO grades (student_id, subject_id, grade) VALUES (?, ?, ?)",
		grade.StudentID, grade.SubjectID, grade.Grade,
	)
	if err != nil {
		return models.Grade{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Grade{}, err
	}

	grade.GradeID = int(id)
	return grade, nil
}

func (r *GradeRepository) GetByStudentAndSubject(studentID, subjectID int) (models.Grade, error) {
	var grade models.Grade
	err := r.DB.GetDB().QueryRow(
		"SELECT grade_id, student_id, subject_id, grade FROM grades WHERE student_id = ? AND subject_id = ?",
		studentID, subjectID,
	).Scan(&grade.GradeID, &grade.StudentID, &grade.SubjectID, &grade.Grade)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Grade{}, fmt.Errorf("grade not found for student %d in subject %d", studentID, subjectID)
		}
		return models.Grade{}, fmt.Errorf("error fetching grade: %w", err)
	}
	return grade, nil
}

func (r *GradeRepository) GetAllByStudent(studentID int) ([]models.Grade, error) {
	rows, err := r.DB.GetDB().Query(
		"SELECT grade_id, student_id, subject_id, grade FROM grades WHERE student_id = ?",
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grades []models.Grade
	for rows.Next() {
		var grade models.Grade
		err := rows.Scan(&grade.GradeID, &grade.StudentID, &grade.SubjectID, &grade.Grade)
		if err != nil {
			return nil, err
		}
		grades = append(grades, grade)
	}
	return grades, nil
}

func (r *GradeRepository) Update(id int, grade models.Grade) (models.Grade, error) {
	if grade.Grade < 0 || grade.Grade > 10 {
		return models.Grade{}, errors.New("invalid grade: must be between 0 and 10")
	}

	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM grades WHERE grade_id = ?)", id).Scan(&exists)
	if err != nil {
		return models.Grade{}, fmt.Errorf("error checking grade existence: %w", err)
	}

	if !exists {
		return models.Grade{}, fmt.Errorf("grade with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec(
		"UPDATE grades SET student_id = ?, subject_id = ?, grade = ? WHERE grade_id = ?",
		grade.StudentID, grade.SubjectID, grade.Grade, id,
	)
	if err != nil {
		return models.Grade{}, fmt.Errorf("failed to update grade: %w", err)
	}

	grade.GradeID = id
	return grade, nil
}

func (r *GradeRepository) Delete(id int) error {
	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM grades WHERE grade_id = ?)", id).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error checking grade existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("grade with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec("DELETE FROM grades WHERE grade_id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete grade: %w", err)
	}

	return nil
}
