package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Config struct {
	Path string
}

func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_fk=1&_journal_mode=WAL&_busy_timeout=5000&_synchronous=NORMAL&_loc=UTC", cfg.Path)
	d, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	d.SetMaxOpenConns(1)
	if _, err := d.ExecContext(ctx, `PRAGMA foreign_keys = ON;`); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	if _, err := d.ExecContext(ctx, `PRAGMA journal_mode = WAL;`); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("set journal mode: %w", err)
	}
	if _, err := d.ExecContext(ctx, `PRAGMA busy_timeout = 5000;`); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("set busy timeout: %w", err)
	}
	if _, err := d.ExecContext(ctx, `PRAGMA synchronous = NORMAL;`); err != nil {
		_ = d.Close()
		return nil, fmt.Errorf("set synchronous: %w", err)
	}
	return d, nil
}

func OpenInMemory(ctx context.Context) (*sql.DB, error) {
	dsn := `file::memory:?_fk=1&_journal_mode=MEMORY&_loc=UTC&cache=shared`
	d, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open in-memory sqlite: %w", err)
	}
	d.SetMaxOpenConns(1)
	if _, err := d.ExecContext(ctx, `PRAGMA foreign_keys = ON;`); err != nil {
		_ = d.Close()
		return nil, err
	}
	return d, nil
}

func Ping(ctx context.Context, d *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return d.PingContext(ctx)
}
