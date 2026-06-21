package votes

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/platform/db"
)

func setupVote(t *testing.T) (*Service, string, string, string) {
	t.Helper()
	d := db.NewTestDB(t)
	authorID := uuid.Must(uuid.NewV7()).String()
	voterID := uuid.Must(uuid.NewV7()).String()
	featureID := uuid.Must(uuid.NewV7()).String()
	fixed := time.Now().UTC().Add(-time.Hour)
	db.MustExec(t, d, `INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		authorID, "Author", "a@x.test", "x", fixed.Unix())
	db.MustExec(t, d, `INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		voterID, "Voter", "v@x.test", "x", fixed.Unix())
	db.MustExec(t, d, `INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		featureID, "Title", "Desc", authorID, fixed.Unix())
	svc := NewService(Deps{DB: d, Now: func() time.Time { return fixed }})
	return svc, featureID, voterID, authorID
}

func TestCastSuccess(t *testing.T) {
	svc, fid, vid, _ := setupVote(t)
	out, err := svc.Cast(context.Background(), CastInput{FeatureID: fid, UserID: vid})
	require.NoError(t, err)
	assert.Equal(t, 1, out.Vote.VoteCount)
	assert.True(t, out.Vote.HasVoted)
}

func TestCastSelfVote(t *testing.T) {
	svc, fid, _, aid := setupVote(t)
	_, err := svc.Cast(context.Background(), CastInput{FeatureID: fid, UserID: aid})
	assert.ErrorIs(t, err, ErrSelfVote)
}

func TestCastDuplicate(t *testing.T) {
	svc, fid, vid, _ := setupVote(t)
	_, err := svc.Cast(context.Background(), CastInput{FeatureID: fid, UserID: vid})
	require.NoError(t, err)
	_, err = svc.Cast(context.Background(), CastInput{FeatureID: fid, UserID: vid})
	assert.ErrorIs(t, err, ErrAlreadyVoted)
}

func TestCastUnknownFeature(t *testing.T) {
	svc, _, vid, _ := setupVote(t)
	_, err := svc.Cast(context.Background(), CastInput{FeatureID: uuid.Must(uuid.NewV7()).String(), UserID: vid})
	assert.ErrorIs(t, err, ErrNotFound)
}
