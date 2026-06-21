package feature_requests

import (
	"context"
	"database/sql"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/platform/db"
)

func setupSeed(t *testing.T) (*Service, *sql.DB, string) {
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

func TestTrendingKnownValues(t *testing.T) {
	svc, d, authorID := setupSeed(t)
	now := time.Now().UTC()

	db.MustExec(t, d,
		`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		"01HZ00000000000000000000000", "older popular", "x", authorID, now.Add(-48*time.Hour).Unix(),
	)
	db.MustExec(t, d,
		`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		"01HZ00000000000000000000001", "fresh quiet", "x", authorID, now.Add(-1*time.Hour).Unix(),
	)
	db.MustExec(t, d,
		`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		"01HZ00000000000000000000002", "stale popular", "x", authorID, now.Add(-72*time.Hour).Unix(),
	)

	voter := func(email string) string {
		id := uuid.Must(uuid.NewV7()).String()
		db.MustExec(t, d,
			`INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, email, email+"@x.test", "x", now.Unix(),
		)
		return id
	}
	u1 := voter("a")
	u2 := voter("b")
	u3 := voter("c")
	u4 := voter("d")

	for _, uid := range []string{u1, u2, u3} {
		db.MustExec(t, d,
			`INSERT INTO votes (id, user_id, feature_request_id, created_at) VALUES (?, ?, ?, ?)`,
			uuid.Must(uuid.NewV7()).String(), uid, "01HZ00000000000000000000000", now.Add(-2*time.Hour).Unix(),
		)
	}
	db.MustExec(t, d,
		`INSERT INTO votes (id, user_id, feature_request_id, created_at) VALUES (?, ?, ?, ?)`,
		uuid.Must(uuid.NewV7()).String(), u4, "01HZ00000000000000000000002", now.Add(-70*time.Hour).Unix(),
	)

	page, err := svc.List(context.Background(), ListQuery{Sort: SortTrending, Limit: 10})
	require.NoError(t, err)
	require.Len(t, page.Items, 3)

	score := func(votes int, hoursAgo float64) float64 {
		return float64(votes) / math.Pow(hoursAgo+2.0, 1.8)
	}
	expected := []struct {
		id    string
		score float64
	}{
		{"01HZ00000000000000000000000", score(3, 2)},
		{"01HZ00000000000000000000002", score(1, 70)},
		{"01HZ00000000000000000000001", score(0, 1)},
	}
	for i, e := range expected {
		assert.Equal(t, e.id, page.Items[i].ID)
		assert.InDelta(t, e.score, expected[i].score, 1e-9)
	}
}

func TestTrendingInvariant(t *testing.T) {
	svc, d, authorID := setupSeed(t)
	now := time.Now().UTC()

	ids := []string{
		"01HZ00000000000000000000010",
		"01HZ00000000000000000000020",
		"01HZ00000000000000000000030",
		"01HZ00000000000000000000040",
	}
	hoursAgo := []int{48, 24, 12, 6}
	for i, id := range ids {
		db.MustExec(t, d,
			`INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
			id, "T"+id, "x", authorID, now.Add(-time.Duration(hoursAgo[i])*time.Hour).Unix(),
		)
	}

	page, err := svc.List(context.Background(), ListQuery{Sort: SortTrending, Limit: 10})
	require.NoError(t, err)
	require.Len(t, page.Items, 4)
	for i := 0; i < len(page.Items); i++ {
		for j := 0; j < len(page.Items); j++ {
			if i == j {
				continue
			}
			a, b := page.Items[i], page.Items[j]
			aIdx, bIdx := idxOf(ids, a.ID), idxOf(ids, b.ID)
			if aIdx < 0 || bIdx < 0 {
				continue
			}
			if hoursAgo[aIdx] < hoursAgo[bIdx] && a.VoteCount >= b.VoteCount {
				assert.LessOrEqual(t, i, j, "A more recent with >= votes must not rank below B")
			}
		}
	}
}

func idxOf(arr []string, v string) int {
	for i, x := range arr {
		if x == v {
			return i
		}
	}
	return -1
}
