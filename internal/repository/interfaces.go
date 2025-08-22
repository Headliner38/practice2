package repository

import "notes-service/internal/models"

// NoteRepository определяет интерфейс для работы с заметками в БД
type NoteRepository interface {
	CreateNote(note *models.CreateNoteRequest) (*models.Note, error)
	GetNoteByID(id int) (*models.Note, error)
	GetAllNotes() ([]*models.Note, error)
	UpdateNote(id int, note *models.UpdateNoteRequest) (*models.Note, error)
	DeleteNote(id int) error
}
