package feature_requests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	"soundflow/api/internal/platform/httpapi"
)

func setupHandler(t *testing.T) (*chi.Mux, string) {
	t.Helper()
	d := db.NewTestDB(t)
	repo := NewRepository(d)
	fixed := time.Now().UTC().Add(-time.Hour)
	svc := NewService(Deps{Repo: repo, Now: func() time.Time { return fixed }})

	signer := auth.NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	usersRepo := users.NewRepository(d)
	usersSvc := users.NewService(users.Deps{Repo: usersRepo, Signer: signer, Cost: 4, Now: func() time.Time { return fixed }})
	usersHandler := users.NewHandler(usersSvc)

	h := NewHandler(svc)
	r := chi.NewRouter()
	r.Mount("/api/v1/auth", usersHandler.PublicRoutes())
	r.Group(func(r chi.Router) {
		r.Use(users.AuthMiddleware(signer))
		r.Get("/api/v1/auth/me", usersHandler.Me)
	})
	r.Group(func(r chi.Router) {
		r.Get("/api/v1/features", h.List)
		r.Get("/api/v1/features/{id}", h.Get)
	})
	r.Group(func(r chi.Router) {
		r.Use(users.AuthMiddleware(signer))
		r.Post("/api/v1/features", h.Create)
	})

	u, tok, err := usersSvc.Signup(context.Background(), users.SignupInput{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	})
	require.NoError(t, err)
	_ = u
	return r, tok
}

func doJSONReq(t *testing.T, r http.Handler, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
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

func TestCreateHandler(t *testing.T) {
	r, tok := setupHandler(t)
	w := doJSONReq(t, r, "POST", "/api/v1/features",
		CreateRequest{Title: "Offline downloads", Description: "Save for travel"},
		map[string]string{"Authorization": "Bearer " + tok},
	)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateHandlerUnauthorized(t *testing.T) {
	r, _ := setupHandler(t)
	w := doJSONReq(t, r, "POST", "/api/v1/features",
		CreateRequest{Title: "X", Description: "Y"}, nil,
	)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateHandlerDuplicate(t *testing.T) {
	r, tok := setupHandler(t)
	body := CreateRequest{Title: "Offline downloads", Description: "first"}
	w1 := doJSONReq(t, r, "POST", "/api/v1/features", body, map[string]string{"Authorization": "Bearer " + tok})
	assert.Equal(t, http.StatusCreated, w1.Code)
	w2 := doJSONReq(t, r, "POST", "/api/v1/features",
		CreateRequest{Title: "offline downloads", Description: "dup"},
		map[string]string{"Authorization": "Bearer " + tok},
	)
	assert.Equal(t, http.StatusConflict, w2.Code)
	var env httpapi.ErrorEnvelope
	require.NoError(t, json.NewDecoder(w2.Body).Decode(&env))
	assert.Equal(t, httpapi.CodeDuplicateFeatureRequest, env.Error.Code)
	assert.NotEmpty(t, env.Error.Fields["id"])
}

func TestCreateHandlerValidation(t *testing.T) {
	r, tok := setupHandler(t)
	w := doJSONReq(t, r, "POST", "/api/v1/features",
		CreateRequest{Title: "a", Description: "b"},
		map[string]string{"Authorization": "Bearer " + tok},
	)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListHandler(t *testing.T) {
	r, tok := setupHandler(t)
	for i := 0; i < 3; i++ {
		title := fmt.Sprintf("Title %d %s", i, uuid.Must(uuid.NewV7()).String())
		w := doJSONReq(t, r, "POST", "/api/v1/features",
			CreateRequest{Title: title, Description: "default desc"},
			map[string]string{"Authorization": "Bearer " + tok},
		)
		require.Equal(t, http.StatusCreated, w.Code)
	}
	w := doJSONReq(t, r, "GET", "/api/v1/features?sort=newest&page=1&limit=10", nil, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var page Page
	require.NoError(t, json.NewDecoder(w.Body).Decode(&page))
	assert.GreaterOrEqual(t, page.Total, 3)
}

func TestGetHandler(t *testing.T) {
	r, tok := setupHandler(t)
	w := doJSONReq(t, r, "POST", "/api/v1/features",
		CreateRequest{Title: "Get Me", Description: "default desc"},
		map[string]string{"Authorization": "Bearer " + tok},
	)
	require.Equal(t, http.StatusCreated, w.Code)
	var item Item
	require.NoError(t, json.NewDecoder(w.Body).Decode(&item))

	w2 := doJSONReq(t, r, "GET", "/api/v1/features/"+item.ID, nil, nil)
	assert.Equal(t, http.StatusOK, w2.Code)
}
