package service

import (
	"context"
	"errors"
	"example.com/pz16/internal/models"
	"example.com/pz16/internal/repo"
	"strings"
)

var ErrInvalid = errors.New("title is required")

type Service struct{ Repo repo.Repo }

func (s Service) Create(ctx context.Context, t, c string) (models.Note, error) {
	t = strings.TrimSpace(t)
	if t == "" {
		return models.Note{}, ErrInvalid
	}
	return s.Repo.Create(ctx, t, c)
}
func (s Service) Update(ctx context.Context, id int64, t, c string) (models.Note, error) {
	t = strings.TrimSpace(t)
	if t == "" {
		return models.Note{}, ErrInvalid
	}
	return s.Repo.Update(ctx, id, t, c)
}
