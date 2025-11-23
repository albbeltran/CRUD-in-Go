package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/albbeltran/go-crud-api/cmd/database"
	"github.com/albbeltran/go-crud-api/cmd/models"
)

type SubjectRepository struct {
	DB *database.Database
}

func NewSubjectRepository(db *database.Database) *SubjectRepository {
	return &SubjectRepository{DB: db}
}

func (r *SubjectRepository) GetAll() ([]models.Subject, error) {
	rows, err := r.DB.GetDB().Query("SELECT subject_id, name FROM subjects")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects []models.Subject
	for rows.Next() {
		var subject models.Subject
		err := rows.Scan(&subject.SubjectID, &subject.Name)
		if err != nil {
			return nil, err
		}
		subjects = append(subjects, subject)
	}
	return subjects, nil
}

func (r *SubjectRepository) Create(subject models.Subject) (models.Subject, error) {
	if subject.Name == "" {
		return models.Subject{}, errors.New("invalid subject data: name is required")
	}

	result, err := r.DB.GetDB().Exec("INSERT INTO subjects (name) VALUES (?)", subject.Name)
	if err != nil {
		return models.Subject{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Subject{}, err
	}

	subject.SubjectID = int(id)
	return subject, nil
}

func (r *SubjectRepository) GetByID(id int) (models.Subject, error) {
	var subject models.Subject
	err := r.DB.GetDB().QueryRow("SELECT subject_id, name FROM subjects WHERE subject_id = ?", id).
		Scan(&subject.SubjectID, &subject.Name)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Subject{}, fmt.Errorf("subject with ID %d not found", id)
		}
		return models.Subject{}, fmt.Errorf("error fetching subject: %w", err)
	}
	return subject, nil
}

func (r *SubjectRepository) Update(id int, subject models.Subject) (models.Subject, error) {
	if subject.Name == "" {
		return models.Subject{}, errors.New("invalid subject data: name is required")
	}

	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM subjects WHERE subject_id = ?)", id).Scan(&exists)
	if err != nil {
		return models.Subject{}, fmt.Errorf("error checking subject existence: %w", err)
	}

	if !exists {
		return models.Subject{}, fmt.Errorf("subject with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec(
		"UPDATE subjects SET name = ? WHERE subject_id = ?",
		subject.Name,
		id,
	)
	if err != nil {
		return models.Subject{}, fmt.Errorf("failed to update subject: %w", err)
	}

	subject.SubjectID = id
	return subject, nil
}

func (r *SubjectRepository) Delete(id int) error {
	var exists bool
	err := r.DB.GetDB().QueryRow("SELECT EXISTS(SELECT 1 FROM subjects WHERE subject_id = ?)", id).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error checking subject existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("subject with ID %d not found", id)
	}

	_, err = r.DB.GetDB().Exec("DELETE FROM subjects WHERE subject_id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete subject: %w", err)
	}

	return nil
}
