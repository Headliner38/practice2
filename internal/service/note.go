package service

import (
	"errors"
	"notes-service/internal/models"
	"notes-service/internal/repository"
)

// noteService реализует интерфейс NoteService
type noteService struct {
	repo repository.NoteRepository
}

// NewNoteService создает новый экземпляр NoteService
func NewNoteService(repo repository.NoteRepository) NoteService {
	return &noteService{repo: repo}
}

// CreateNote создает новую заметку
func (s *noteService) CreateNote(req *models.CreateNoteRequest) (*models.NoteResponse, error) {
	// Валидация
	if req.Title == "" {
		return nil, errors.New("title is required")
	}

	// Создание заметки через repository
	note, err := s.repo.CreateNote(req)
	if err != nil {
		return nil, err
	}

	// Преобразование в response модель
	response := note.ToResponse()
	return &response, nil
}

// GetNoteByID получает заметку по ID
func (s *noteService) GetNoteByID(id int) (*models.NoteResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid note ID")
	}

	note, err := s.repo.GetNoteByID(id)
	if err != nil {
		return nil, err
	}

	if note == nil {
		return nil, errors.New("note not found")
	}

	response := note.ToResponse()
	return &response, nil
}

// GetAllNotes получает все заметки
func (s *noteService) GetAllNotes() ([]*models.NoteResponse, error) {
	notes, err := s.repo.GetAllNotes()
	if err != nil {
		return nil, err
	}

	var responses []*models.NoteResponse
	for _, note := range notes {
		response := note.ToResponse()
		responses = append(responses, &response)
	}

	return responses, nil
}

// UpdateNote обновляет заметку
func (s *noteService) UpdateNote(id int, req *models.UpdateNoteRequest) (*models.NoteResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid note ID")
	}

	if req.Title == "" {
		return nil, errors.New("title is required")
	}

	note, err := s.repo.UpdateNote(id, req)
	if err != nil {
		return nil, err
	}

	if note == nil {
		return nil, errors.New("note not found")
	}

	response := note.ToResponse()
	return &response, nil
}

// DeleteNote удаляет заметку
func (s *noteService) DeleteNote(id int) error {
	if id <= 0 {
		return errors.New("invalid note ID")
	}

	err := s.repo.DeleteNote(id)
	if err != nil {
		return err
	}

	return nil
}
