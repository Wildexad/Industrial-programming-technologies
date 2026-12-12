package repo

import (
	"context"
	"database/sql"
	"errors"

	"example.com/pz16-integration/internal/models"
)

var ErrNotFound = errors.New("note not found")

type NoteRepo struct {
	DB *sql.DB
}

func (r NoteRepo) Create(ctx context.Context, n *models.Note) error {
	return r.DB.QueryRowContext(ctx,
		`INSERT INTO notes(title, content) VALUES($1,$2) RETURNING id`,
		n.Title, n.Content,
	).Scan(&n.ID)
}

func (r NoteRepo) Get(ctx context.Context, id int64) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRowContext(ctx,
		`SELECT id, title, content, created_at, updated_at FROM notes WHERE id=$1`, id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if err == sql.ErrNoRows {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r NoteRepo) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRowContext(ctx,
		`UPDATE notes SET title=$1, content=$2 WHERE id=$3 RETURNING id, title, content, created_at, updated_at`,
		title, content, id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if err == sql.ErrNoRows {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r NoteRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM notes WHERE id=$1`, id)
	if err != nil {
		return err
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}

func (r NoteRepo) List(ctx context.Context, limit int64) ([]models.Note, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT id, title, content, created_at, updated_at FROM notes ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Note
	for rows.Next() {
		var n models.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
