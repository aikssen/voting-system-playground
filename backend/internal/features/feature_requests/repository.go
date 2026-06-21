package feature_requests

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("feature request not found")
var ErrDuplicate = errors.New("duplicate feature request within 30 days")

type DuplicateHit struct {
	ExistingID string
	Title      string
	CreatedAt  time.Time
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Insert(ctx context.Context, fr FeatureRequest) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		fr.ID, fr.Title, fr.Description, fr.AuthorID, fr.CreatedAt.Unix(),
	)
	return err
}

func (r *Repository) FindByID(ctx context.Context, id string) (FeatureRequest, error) {
	var fr FeatureRequest
	var createdAt int64
	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, description, author_id, created_at FROM feature_requests WHERE id = ?`, id,
	).Scan(&fr.ID, &fr.Title, &fr.Description, &fr.AuthorID, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fr, ErrNotFound
		}
		return fr, err
	}
	fr.CreatedAt = time.Unix(createdAt, 0).UTC()
	return fr, nil
}

func (r *Repository) FindRecentDuplicate(ctx context.Context, normalizedTitle string, withinSeconds int64) (DuplicateHit, error) {
	var hit DuplicateHit
	var createdAt int64
	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, created_at FROM feature_requests
		 WHERE LOWER(TRIM(title)) = ?
		   AND created_at >= strftime('%s','now') - ?
		 ORDER BY created_at DESC
		 LIMIT 1`,
		strings.ToLower(strings.TrimSpace(normalizedTitle)), withinSeconds,
	).Scan(&hit.ExistingID, &hit.Title, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return hit, ErrNotFound
		}
		return hit, err
	}
	hit.CreatedAt = time.Unix(createdAt, 0).UTC()
	return hit, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

type listRow struct {
	ID          string
	Title       string
	Description string
	AuthorID    string
	AuthorName  string
	CreatedAt   int64
	VoteCount   int
	HasVoted    int
}

func (r *Repository) List(ctx context.Context, q ListQuery) (Page, error) {
	if q.Sort == "" {
		q.Sort = SortTrending
	}
	if q.Limit <= 0 {
		q.Limit = DefaultLimit
	}
	if q.Limit > MaxLimit {
		q.Limit = MaxLimit
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	offset := (q.Page - 1) * q.Limit

	statsCTE := `WITH stats AS (
  SELECT
    fr.id, fr.title, fr.description, fr.author_id, fr.created_at,
    u.name AS author_name,
    COALESCE(v.cnt, 0) AS vote_count,
    COALESCE(v.last_vote_at, fr.created_at) AS last_activity,
    CAST((strftime('%s', 'now') - COALESCE(v.last_vote_at, fr.created_at)) / 3600.0 AS REAL) AS hours_since,
    COALESCE((
      SELECT 1 FROM votes v2
      WHERE v2.feature_request_id = fr.id AND v2.user_id = ?
      LIMIT 1
    ), 0) AS has_voted
  FROM feature_requests fr
  JOIN users u ON u.id = fr.author_id
  LEFT JOIN (
    SELECT feature_request_id, COUNT(*) AS cnt, MAX(created_at) AS last_vote_at
    FROM votes
    GROUP BY feature_request_id
  ) v ON v.feature_request_id = fr.id
)`

	where := ""
	args := []any{q.ViewerID}
	if q.Q != "" {
		where = ` WHERE LOWER(title) LIKE ? OR LOWER(description) LIKE ? `
		pat := "%" + strings.ToLower(q.Q) + "%"
		args = append(args, pat, pat)
	}

	var order string
	switch q.Sort {
	case SortNewest:
		order = ` ORDER BY created_at DESC, id DESC `
	case SortMostVoted:
		order = ` ORDER BY vote_count DESC, created_at DESC, id DESC `
	default:
		order = ` ORDER BY vote_count / POWER(hours_since + 2.0, 1.8) DESC, id DESC `
	}

	countSQL := statsCTE + `SELECT COUNT(*) FROM stats` + where
	var total int
	if err := r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return Page{}, err
	}

	limitSQL := statsCTE + `SELECT id, title, description, author_id, created_at, author_name, vote_count, has_voted FROM stats` + where + order + ` LIMIT ? OFFSET ?`
	args = append(args, q.Limit, offset)
	rows, err := r.db.QueryContext(ctx, limitSQL, args...)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()

	out := Page{Page: q.Page, Limit: q.Limit, Total: total, HasMore: offset+0 < total}
	for rows.Next() {
		var lr listRow
		if err := rows.Scan(&lr.ID, &lr.Title, &lr.Description, &lr.AuthorID, &lr.CreatedAt, &lr.AuthorName, &lr.VoteCount, &lr.HasVoted); err != nil {
			return Page{}, err
		}
		out.Items = append(out.Items, Item{
			ID:          lr.ID,
			Title:       lr.Title,
			Description: lr.Description,
			Author:      Author{ID: lr.AuthorID, Name: lr.AuthorName},
			CreatedAt:   lr.CreatedAt,
			VoteCount:   lr.VoteCount,
			HasVoted:    lr.HasVoted == 1,
		})
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	if out.Items == nil {
		out.Items = []Item{}
	}
	out.HasMore = offset+len(out.Items) < total
	return out, nil
}

func (r *Repository) VoteCountFor(ctx context.Context, id string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM votes WHERE feature_request_id = ?`, id).Scan(&n)
	return n, err
}

func (r *Repository) HasViewerVoted(ctx context.Context, featureID, userID string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM votes WHERE feature_request_id = ? AND user_id = ?`, featureID, userID,
	).Scan(&n)
	return n > 0, err
}

func (r *Repository) GetAuthorName(ctx context.Context, authorID string) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx, `SELECT name FROM users WHERE id = ?`, authorID).Scan(&name)
	return name, err
}
