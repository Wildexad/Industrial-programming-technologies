package service

import (
	"errors"

	"example.com/notes-api/internal/core"
	"example.com/notes-api/internal/repo"
)

var ErrNotFound = errors.New("note not found")

type NoteService struct {
	repo *repo.NoteRepoMem
}

func NewNoteService(r *repo.NoteRepoMem) *NoteService {
	return &NoteService{repo: r}
}

func (s *NoteService) Create(title, content string) (*core.Note, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}
	n := core.Note{Title: title, Content: content}
	id, err := s.repo.Create(n)
	if err != nil {
		return nil, err
	}
	n.ID = id
	return &n, nil
}

func (s *NoteService) GetByID(id int64) (*core.Note, error) {
	return s.repo.ByID(id)
}

func (s *NoteService) List() ([]*core.Note, error) {
	return s.repo.List()
}

func (s *NoteService) Update(id int64, title, content *string) (*core.Note, error) {
	return s.repo.Update(id, title, content)
}

func (s *NoteService) Delete(id int64) error {
	return s.repo.Delete(id)
}
