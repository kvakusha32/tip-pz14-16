package repo

import (
	"context"
	"database/sql"
	"example.com/pz16/internal/models"
)

type Repo struct{ DB *sql.DB }

const fields = "id, title, content, created_at, updated_at"

type scanner interface{ Scan(...any) error }

func scan(s scanner) (models.Note, error) {
	var n models.Note
	err := s.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}
func (r Repo) Create(ctx context.Context, title, content string) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx, "INSERT INTO notes(title,content) VALUES($1,$2) RETURNING "+fields, title, content))
}
func (r Repo) Get(ctx context.Context, id int64) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx, "SELECT "+fields+" FROM notes WHERE id=$1", id))
}
func (r Repo) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx, "UPDATE notes SET title=$2,content=$3 WHERE id=$1 RETURNING "+fields, id, title, content))
}
func (r Repo) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM notes WHERE id=$1", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
func (r Repo) List(ctx context.Context) ([]models.Note, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT "+fields+" FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Note{}
	for rows.Next() {
		n, e := scan(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
