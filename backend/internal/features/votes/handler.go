package votes

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"soundflow/api/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) VoteOnFeature(w http.ResponseWriter, r *http.Request) {
	uid := httpapi.UserID(r)
	if uid == "" {
		httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Authentication required")
		return
	}
	id := chi.URLParam(r, "id")
	if id == "" {
		httpapi.WriteMessage(w, http.StatusNotFound, httpapi.CodeNotFound, "Feature request not found")
		return
	}
	out, err := h.svc.Cast(r.Context(), CastInput{FeatureID: id, UserID: uid})
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpapi.WriteMessage(w, http.StatusNotFound, httpapi.CodeNotFound, "Feature request not found")
		case errors.Is(err, ErrSelfVote):
			httpapi.WriteError(w, http.StatusForbidden, httpapi.ErrorBody{
				Code:    httpapi.CodeForbidden,
				Message: "You cannot vote on your own feature request",
			})
		case errors.Is(err, ErrAlreadyVoted):
			httpapi.WriteMessage(w, http.StatusConflict, httpapi.CodeConflict, "You have already voted on this feature request")
		default:
			httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		}
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, out.Vote)
}
