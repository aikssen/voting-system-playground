package feature_requests

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/platform/db"
)

func newTestService(t *testing.T) (*Service, *sql.DB, string) {
	t.Helper()
	d := db.NewTestDB(t)
	repo := NewRepository(d)
	fixed := time.Now().UTC().Add(-time.Hour)
	svc := NewService(Deps{Repo: repo, Now: func() time.Time { return fixed }})

	authorID := uuid.Must(uuid.NewV7()).String()
	db.MustExec(t, d,
		`INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		authorID, "Author", "author@soundflow.test", "x", fixed.Unix(),
	)
	return svc, d, authorID
}

func TestCreate(t *testing.T) {
	svc, _, authorID := newTestService(t)
	out, err := svc.Create(context.Background(), CreateInput{
		Title: "Offline downloads", Description: "Save playlists for travel", AuthorID: authorID,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, out.Item.ID)
	assert.Equal(t, 0, out.Item.VoteCount)
}

func TestCreateValidation(t *testing.T) {
	svc, _, authorID := newTestService(t)
	cases := []struct {
		name string
		in   CreateInput
		key  string
	}{
		{"title too short", CreateInput{Title: "a", Description: "long enough", AuthorID: authorID}, "title"},
		{"title too long", CreateInput{Title: string(make([]rune, 101)), Description: "long enough", AuthorID: authorID}, "title"},
		{"desc too short", CreateInput{Title: "valid title", Description: "x", AuthorID: authorID}, "description"},
		{"desc too long", CreateInput{Title: "valid title", Description: string(make([]rune, 201)), AuthorID: authorID}, "description"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), c.in)
			require.Error(t, err)
			var ve *ValidationError
			require.ErrorAs(t, err, &ve)
			_, ok := ve.Fields[c.key]
			assert.True(t, ok, "expected field %s in %v", c.key, ve.Fields)
		})
	}
}

func TestCreateDuplicate(t *testing.T) {
	svc, _, authorID := newTestService(t)
	in := CreateInput{Title: "  Offline Downloads  ", Description: "first try", AuthorID: authorID}
	_, err := svc.Create(context.Background(), in)
	require.NoError(t, err)

	out, err := svc.Create(context.Background(), CreateInput{Title: "offline downloads", Description: "duplicate", AuthorID: authorID})
	assert.ErrorIs(t, err, ErrDuplicate)
	require.NotNil(t, out.Duplicate)
	assert.NotEmpty(t, out.Duplicate.ExistingID)
}

func TestCreateDuplicateOutside30Days(t *testing.T) {
	svc, d, authorID := newTestService(t)
	old := time.Now().UTC().Add(-31 * 24 * time.Hour)
	db.MustExec(t, d,
		`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		uuid.Must(uuid.NewV7()).String(), "old request", "old", authorID, old.Unix(),
	)
	_, err := svc.Create(context.Background(), CreateInput{Title: "Old Request", Description: "re-create", AuthorID: authorID})
	assert.NoError(t, err)
}

func TestListSorts(t *testing.T) {
	svc, _, authorID := newTestService(t)
	for _, title := range []string{"Alpha", "Beta", "Gamma", "Delta"} {
		in := CreateInput{Title: title, Description: "default desc", AuthorID: authorID}
		_, err := svc.Create(context.Background(), in)
		require.NoError(t, err)
		time.Sleep(1 * time.Millisecond)
	}
	t.Run("newest", func(t *testing.T) {
		p, err := svc.List(context.Background(), ListQuery{Sort: SortNewest, Limit: 10})
		require.NoError(t, err)
		require.NotEmpty(t, p.Items)
		assert.Equal(t, "Delta", p.Items[0].Title)
	})
	t.Run("invalid sort", func(t *testing.T) {
		_, err := svc.List(context.Background(), ListQuery{Sort: "garbage"})
		assert.Error(t, err)
	})
}

func TestSearchQ(t *testing.T) {
	svc, _, authorID := newTestService(t)
	_, err := svc.Create(context.Background(), CreateInput{Title: "Offline downloads", Description: "Save for travel", AuthorID: authorID})
	require.NoError(t, err)
	_, err = svc.Create(context.Background(), CreateInput{Title: "Lossless audio", Description: "High fidelity streaming", AuthorID: authorID})
	require.NoError(t, err)

	p, err := svc.List(context.Background(), ListQuery{Q: "offline", Limit: 10})
	require.NoError(t, err)
	require.Len(t, p.Items, 1)
	assert.Equal(t, "Offline downloads", p.Items[0].Title)
}
