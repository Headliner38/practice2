package postgres

import (
	"database/sql"
	"notes-service/internal/models"
	"notes-service/internal/repository"
)

// noteRepository реализует интерфейс NoteRepository для PostgreSQL
type noteRepository struct {
	db *sql.DB
}

// NewNoteRepository создает новый экземпляр NoteRepository
func NewNoteRepository(db *sql.DB) repository.NoteRepository {
	return &noteRepository{db: db}
}

// CreateNote создает новую заметку в БД
func (r *noteRepository) CreateNote(req *models.CreateNoteRequest) (*models.Note, error) {
	query := `
		INSERT INTO notes (title, content) 
		VALUES ($1, $2) 
		RETURNING id, title, content, created`

	note := &models.Note{}
	err := r.db.QueryRow(query, req.Title, req.Content).Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.Created,
	)
	if err != nil {
		return nil, err
	}

	return note, nil
}

// GetNoteByID получает заметку по ID
func (r *noteRepository) GetNoteByID(id int) (*models.Note, error) {
	query := `SELECT id, title, content, created FROM notes WHERE id = $1`

	note := &models.Note{}
	err := r.db.QueryRow(query, id).Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.Created,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return note, nil
}

// GetAllNotes получает все заметки
func (r *noteRepository) GetAllNotes() ([]*models.Note, error) {
	query := `SELECT id, title, content, created FROM notes ORDER BY created DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []*models.Note
	for rows.Next() {
		note := &models.Note{}
		err := rows.Scan(
			&note.ID,
			&note.Title,
			&note.Content,
			&note.Created,
		)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, nil
}

// UpdateNote обновляет заметку
func (r *noteRepository) UpdateNote(id int, req *models.UpdateNoteRequest) (*models.Note, error) {
	query := `
		UPDATE notes 
		SET title = $1, content = $2 
		WHERE id = $3 
		RETURNING id, title, content, created`

	note := &models.Note{}
	err := r.db.QueryRow(query, req.Title, req.Content, id).Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.Created,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return note, nil
}

// DeleteNote удаляет заметку
func (r *noteRepository) DeleteNote(id int) error {
	query := `DELETE FROM notes WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
