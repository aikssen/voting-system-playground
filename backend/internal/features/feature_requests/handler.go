package feature_requests

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"soundflow/api/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/", h.Create)
	r.Get("/", h.List)
	r.Get("/{id}", h.Get)
	return r
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid := httpapi.UserID(r)
	if uid == "" {
		httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Authentication required")
		return
	}
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpapi.WriteMessage(w, http.StatusBadRequest, httpapi.CodeValidationFailed, "Invalid JSON body")
		return
	}
	out, err := h.svc.Create(r.Context(), CreateInput{
		Title:       req.Title,
		Description: req.Description,
		AuthorID:    uid,
	})
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			httpapi.WriteValidation(w, ve.Fields)
			return
		}
		if errors.Is(err, ErrDuplicate) && out.Duplicate != nil {
			httpapi.WriteError(w, http.StatusConflict, httpapi.ErrorBody{
				Code:    httpapi.CodeDuplicateFeatureRequest,
				Message: "A similar request was created in the last 30 days",
				Fields: map[string]string{
					"id":    out.Duplicate.ExistingID,
					"title": "A request with this title already exists",
				},
			})
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, out.Item)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := ListQuery{
		Q:        r.URL.Query().Get("q"),
		Sort:     SortMode(r.URL.Query().Get("sort")),
		Page:     atoiOr(r.URL.Query().Get("page"), 1),
		Limit:    atoiOr(r.URL.Query().Get("limit"), DefaultLimit),
		ViewerID: httpapi.UserID(r),
	}
	page, err := h.svc.List(r.Context(), q)
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			httpapi.WriteValidation(w, ve.Fields)
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		httpapi.WriteMessage(w, http.StatusNotFound, httpapi.CodeNotFound, "Feature request not found")
		return
	}
	item, err := h.svc.Get(r.Context(), id, httpapi.UserID(r))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpapi.WriteMessage(w, http.StatusNotFound, httpapi.CodeNotFound, "Feature request not found")
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, item)
}

func atoiOr(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
