package db

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type Deps struct {
	DB             *sql.DB
	StmtGetNote    *sql.Stmt
	StmtListNotes  *sql.Stmt
	StmtBatchNotes *sql.Stmt
}

func Connect(dsn string) (*Deps, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// Настройка пула соединений
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	log.Println("Connected to PostgreSQL, pool tuned (MaxOpen=20, MaxIdle=10, MaxLifetime=30m, MaxIdleTime=5m)")

	// Подготовленные запросы ( prepared statements )
	stmtGetNote, err := db.PrepareContext(ctx, `
		SELECT id, title, content, created_at FROM notes WHERE id = $1`)
	if err != nil {
		return nil, err
	}

	stmtListNotes, err := db.PrepareContext(ctx, `
		SELECT id, title, content, created_at FROM notes
		WHERE (created_at, id) < ($1, $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3`)
	if err != nil {
		return nil, err
	}

	stmtBatchNotes, err := db.PrepareContext(ctx, `
		SELECT id, title, content, created_at FROM notes
		WHERE id = ANY($1::bigint[])
		ORDER BY id`)
	if err != nil {
		return nil, err
	}

	return &Deps{
		DB:             db,
		StmtGetNote:    stmtGetNote,
		StmtListNotes:  stmtListNotes,
		StmtBatchNotes: stmtBatchNotes,
	}, nil
}

func (d *Deps) Close() error {
	if d.StmtGetNote != nil {
		d.StmtGetNote.Close()
	}
	if d.StmtListNotes != nil {
		d.StmtListNotes.Close()
	}
	if d.StmtBatchNotes != nil {
		d.StmtBatchNotes.Close()
	}
	if d.DB != nil {
		return d.DB.Close()
	}
	return nil
}
