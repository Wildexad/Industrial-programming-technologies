package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"example.com/pz14-dbopt/internal/db"
	"example.com/pz14-dbopt/internal/model"
)

var ErrNotFound = errors.New("note not found")

type Repo struct {
	deps *db.Deps
}

func NewRepo(deps *db.Deps) *Repo {
	return &Repo{deps: deps}
}

func (r *Repo) Create(ctx context.Context, title, content string) (*model.Note, error) {
	var n model.Note
	err := r.deps.DB.QueryRowContext(ctx, `
		INSERT INTO notes (title, content) VALUES ($1, $2)
		RETURNING id, title, content, created_at`,
		title, content).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repo) Get(ctx context.Context, id int64) (*model.Note, error) {
	var n model.Note
	err := r.deps.StmtGetNote.QueryRowContext(ctx, id).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repo) List(ctx context.Context, cursorCreatedAt *time.Time, cursorID *int64, limit int64) ([]*model.Note, error) {
	var createdAtArg interface{} = nil
	var idArg interface{} = nil

	if cursorCreatedAt != nil && cursorID != nil {
		createdAtArg = *cursorCreatedAt
		idArg = *cursorID
	} else {
		createdAtArg = time.Now().Add(time.Hour * 24 * 365 * 100)
		idArg = int64(1<<63 - 1)
	}

	rows, err := r.deps.StmtListNotes.QueryContext(ctx, createdAtArg, idArg, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.Note
	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &n)
	}
	return out, rows.Err()
}

func (r *Repo) BatchGet(ctx context.Context, ids []int64) ([]*model.Note, error) {
	if len(ids) == 0 {
		return []*model.Note{}, nil
	}
	rows, err := r.deps.StmtBatchNotes.QueryContext(ctx, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.Note
	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &n)
	}
	return out, rows.Err()
}

func (r *Repo) Update(ctx context.Context, id int64, title, content string) (*model.Note, error) {
	var n model.Note
	err := r.deps.DB.QueryRowContext(ctx, `
		UPDATE notes SET title = $1, content = $2 WHERE id = $3
		RETURNING id, title, content, created_at`,
		title, content, id).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.deps.DB.ExecContext(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	cnt, _ := res.RowsAffected()
	if cnt == 0 {
		return ErrNotFound
	}
	return nil
}
