package users

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/platform/auth"
	"soundflow/api/internal/platform/db"
	"soundflow/api/internal/platform/httpapi"
)

func newTestRouter(t *testing.T) (*chi.Mux, *Service) {
	t.Helper()
	d := db.NewTestDB(t)
	repo := NewRepository(d)
	signer := auth.NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	fixed := time.Now().UTC().Add(-time.Hour)
	svc := NewService(Deps{Repo: repo, Signer: signer, Cost: 4, Now: func() time.Time { return fixed }})
	h := NewHandler(svc)
	r := chi.NewRouter()
	r.Mount("/api/v1/auth", h.PublicRoutes())
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(signer))
		r.Get("/api/v1/auth/me", h.Me)
	})
	return r, svc
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSignupHandler(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(t, r, "POST", "/api/v1/auth/signup", SignupRequest{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	}, nil)
	assert.Equal(t, http.StatusCreated, w.Code)
	var resp AuthResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotEmpty(t, resp.Token)
}

func TestSignupHandlerValidation(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(t, r, "POST", "/api/v1/auth/signup", SignupRequest{Name: "E", Email: "bad", Password: "no", PasswordConfirm: "no"}, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var env httpapi.ErrorEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&env))
	assert.Equal(t, httpapi.CodeValidationFailed, env.Error.Code)
}

func TestLoginHandler(t *testing.T) {
	r, svc := newTestRouter(t)
	_, _, err := svc.Signup(context.Background(), SignupInput{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	})
	require.NoError(t, err)

	t.Run("ok", func(t *testing.T) {
		w := doJSON(t, r, "POST", "/api/v1/auth/login", LoginRequest{Email: "ever@soundflow.test", Password: "soundflow!"}, nil)
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("bad creds", func(t *testing.T) {
		w := doJSON(t, r, "POST", "/api/v1/auth/login", LoginRequest{Email: "ever@soundflow.test", Password: "wrong!"}, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestMeHandler(t *testing.T) {
	r, svc := newTestRouter(t)
	u, tok, err := svc.Signup(context.Background(), SignupInput{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	})
	require.NoError(t, err)

	t.Run("no token", func(t *testing.T) {
		w := doJSON(t, r, "GET", "/api/v1/auth/me", nil, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
	t.Run("ok", func(t *testing.T) {
		w := doJSON(t, r, "GET", "/api/v1/auth/me", nil, map[string]string{"Authorization": "Bearer " + tok})
		assert.Equal(t, http.StatusOK, w.Code)
		var got AuthUser
		require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
		assert.Equal(t, u.ID, got.ID)
	})
}
