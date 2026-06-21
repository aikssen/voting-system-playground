package db

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func NewTestDB(t testing.TB) *sql.DB {
	t.Helper()
	ctx := context.Background()
	d, err := OpenInMemory(ctx)
	if err != nil {
		t.Fatalf("open in-memory: %v", err)
	}
	if err := RunMigrations(ctx, d); err != nil {
		_ = d.Close()
		t.Fatalf("migrations: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func TempFileDB(t testing.TB) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	cfg := Config{Path: filepath.Join(dir, "test.db")}
	ctx := context.Background()
	d, err := Open(ctx, cfg)
	if err != nil {
		t.Fatalf("open file db: %v", err)
	}
	if err := RunMigrations(ctx, d); err != nil {
		_ = d.Close()
		t.Fatalf("migrations: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func StringPtr(s string) *string { return &s }

func MustExec(t testing.TB, d *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := d.Exec(q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

func QueryOne[T any](d *sql.DB, q string, scan func(*sql.Rows) (T, error), args ...any) (T, error) {
	var zero T
	rows, err := d.Query(q, args...)
	if err != nil {
		return zero, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return zero, sql.ErrNoRows
	}
	v, err := scan(rows)
	if err != nil {
		return zero, err
	}
	return v, nil
}
