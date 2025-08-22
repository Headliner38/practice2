package service

import "notes-service/internal/models"

// NoteService определяет интерфейс для бизнес-логики заметок
type NoteService interface {
	CreateNote(req *models.CreateNoteRequest) (*models.NoteResponse, error)
	GetNoteByID(id int) (*models.NoteResponse, error)
	GetAllNotes() ([]*models.NoteResponse, error)
	UpdateNote(id int, req *models.UpdateNoteRequest) (*models.NoteResponse, error)
	DeleteNote(id int) error
}
