package votes

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("feature request not found")
	ErrSelfVote     = errors.New("cannot vote for your own feature request")
	ErrAlreadyVoted = errors.New("already voted on this feature request")
)

type Service struct {
	db    *sql.DB
	nowFn func() time.Time
}

type Deps struct {
	DB  *sql.DB
	Now func() time.Time
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = func() time.Time { return time.Now().UTC() }
	}
	return &Service{db: d.DB, nowFn: d.Now}
}

type CastInput struct {
	FeatureID string
	UserID    string
}

type CastOutput struct {
	Vote VoteResponse
}

func (s *Service) Cast(ctx context.Context, in CastInput) (CastOutput, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CastOutput{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var authorID string
	err = tx.QueryRowContext(ctx,
		`SELECT author_id FROM feature_requests WHERE id = ?`, in.FeatureID,
	).Scan(&authorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CastOutput{}, ErrNotFound
		}
		return CastOutput{}, err
	}
	if authorID == in.UserID {
		return CastOutput{}, ErrSelfVote
	}

	voteID := uuid.Must(uuid.NewV7()).String()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO votes (id, user_id, feature_request_id, created_at) VALUES (?, ?, ?, ?)`,
		voteID, in.UserID, in.FeatureID, s.nowFn().Unix(),
	); err != nil {
		msg := err.Error()
		if contains(msg, "UNIQUE constraint failed") {
			return CastOutput{}, ErrAlreadyVoted
		}
		return CastOutput{}, err
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM votes WHERE feature_request_id = ?`, in.FeatureID,
	).Scan(&count); err != nil {
		return CastOutput{}, err
	}
	if err := tx.Commit(); err != nil {
		return CastOutput{}, err
	}
	return CastOutput{
		Vote: VoteResponse{
			FeatureRequestID: in.FeatureID,
			VoteCount:        count,
			HasVoted:         true,
		},
	}, nil
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
