package votes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/features/users"
	"soundflow/api/internal/platform/auth"
	"soundflow/api/internal/platform/db"
)

type voteSetup struct {
	r       *chi.Mux
	feature string
	author  string
	voter   string
	tok     string
}

func setupVoteHandler(t *testing.T) voteSetup {
	t.Helper()
	d := db.NewTestDB(t)
	fixed := time.Now().UTC().Add(-time.Hour)

	authorID := uuid.Must(uuid.NewV7()).String()
	voterID := uuid.Must(uuid.NewV7()).String()
	featureID := uuid.Must(uuid.NewV7()).String()
	db.MustExec(t, d, `INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		authorID, "Author", "author@soundflow.test", "x", fixed.Unix())
	db.MustExec(t, d, `INSERT INTO users (id, name, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		voterID, "Voter", "voter@soundflow.test", "x", fixed.Unix())
	db.MustExec(t, d, `INSERT INTO feature_requests (id, title, description, author_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		featureID, "Title", "Desc", authorID, fixed.Unix())

	signer := auth.NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	votesSvc := NewService(Deps{DB: d, Now: func() time.Time { return fixed }})

	usersRepo := users.NewRepository(d)
	usersSvc := users.NewService(users.Deps{Repo: usersRepo, Signer: signer, Cost: 4, Now: func() time.Time { return fixed }})

	tok, err := usersSvc.SignupAndLogin(context.Background(), users.SignupInput{
		Name: "Voter", Email: "votertok@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	}, voterID)
	require.NoError(t, err)

	votesHandler := NewHandler(votesSvc)
	r := chi.NewRouter()
	r.Route("/api/v1/features/{id}/vote", func(r chi.Router) {
		r.Use(users.AuthMiddleware(signer))
		r.Post("/", votesHandler.VoteOnFeature)
	})

	return voteSetup{r: r, feature: featureID, author: authorID, voter: voterID, tok: tok}
}

func TestVoteHandlerSuccess(t *testing.T) {
	s := setupVoteHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/features/"+s.feature+"/vote", nil)
	req.Header.Set("Authorization", "Bearer "+s.tok)
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp VoteResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, 1, resp.VoteCount)
	assert.True(t, resp.HasVoted)
}

func TestVoteHandlerNoToken(t *testing.T) {
	s := setupVoteHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/features/"+s.feature+"/vote", nil)
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestVoteHandlerSelfVote(t *testing.T) {
	s := setupVoteHandler(t)
	fixed := time.Now().UTC()
	signer := auth.NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	tok, err := signer.Issue(s.author, fixed)
	require.NoError(t, err)
	req := httptest.NewRequest("POST", "/api/v1/features/"+s.feature+"/vote", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestVoteHandlerUnknownFeature(t *testing.T) {
	s := setupVoteHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/features/"+uuid.Must(uuid.NewV7()).String()+"/vote", nil)
	req.Header.Set("Authorization", "Bearer "+s.tok)
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestVoteHandlerDuplicate(t *testing.T) {
	s := setupVoteHandler(t)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/api/v1/features/"+s.feature+"/vote", nil)
		req.Header.Set("Authorization", "Bearer "+s.tok)
		w := httptest.NewRecorder()
		s.r.ServeHTTP(w, req)
		if i == 0 {
			assert.Equal(t, http.StatusOK, w.Code)
		} else {
			assert.Equal(t, http.StatusConflict, w.Code)
		}
	}
}
