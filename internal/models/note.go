package models

import "time"

// Note представляет модель заметки
type Note struct {
	ID      int       `json:"id" db:"id"`
	Title   string    `json:"title" db:"title"`
	Content string    `json:"content" db:"content"`
	Created time.Time `json:"created" db:"created"`
}

// CreateNoteRequest представляет запрос на создание заметки
type CreateNoteRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

// UpdateNoteRequest представляет запрос на обновление заметки
type UpdateNoteRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

// NoteResponse представляет ответ с заметкой для клиента
type NoteResponse struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Created string `json:"created"`
}

// ToResponse конвертирует Note в NoteResponse
func (n *Note) ToResponse() NoteResponse {
	return NoteResponse{
		ID:      n.ID,
		Title:   n.Title,
		Content: n.Content,
		Created: n.Created.Format("2006-01-02 15:04:05"),
	}
}
