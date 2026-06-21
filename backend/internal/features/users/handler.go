package users

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"soundflow/api/internal/platform/auth"
	"soundflow/api/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) PublicRoutes() http.Handler {
	r := chi.NewRouter()
	r.Post("/signup", h.signup)
	r.Post("/login", h.login)
	return r
}

func (h *Handler) signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpapi.WriteMessage(w, http.StatusBadRequest, httpapi.CodeValidationFailed, "Invalid JSON body")
		return
	}
	u, tok, err := h.svc.Signup(r.Context(), SignupInput{
		Name:            req.Name,
		Email:           req.Email,
		Password:        req.Password,
		PasswordConfirm: req.PasswordConfirm,
	})
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			httpapi.WriteValidation(w, ve.Fields)
			return
		}
		if errors.Is(err, ErrEmailTaken) {
			httpapi.WriteError(w, http.StatusConflict, httpapi.ErrorBody{
				Code:    httpapi.CodeConflict,
				Message: "Email is already in use",
				Fields:  map[string]string{"email": "Email is already in use"},
			})
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, AuthResponse{
		Token: tok,
		User:  toAuth(u),
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpapi.WriteMessage(w, http.StatusBadRequest, httpapi.CodeValidationFailed, "Invalid JSON body")
		return
	}
	u, tok, err := h.svc.Login(r.Context(), LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		if errors.Is(err, ErrInvalidLogin) {
			httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Invalid email or password")
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, AuthResponse{
		Token: tok,
		User:  toAuth(u),
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	uid := httpapi.UserID(r)
	if uid == "" {
		httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Authentication required")
		return
	}
	u, err := h.svc.Me(r.Context(), uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "User no longer exists")
			return
		}
		httpapi.WriteMessage(w, http.StatusInternalServerError, httpapi.CodeInternal, "Internal server error")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, toAuth(u))
}

func toAuth(u User) AuthUser {
	return AuthUser{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Unix(),
	}
}

func AuthMiddleware(signer *auth.Signer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok := httpapi.Bearer(r)
			if tok == "" {
				httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Authentication required")
				return
			}
			claims, err := signer.Parse(tok)
			if err != nil {
				httpapi.WriteMessage(w, http.StatusUnauthorized, httpapi.CodeUnauthorized, "Invalid or expired token")
				return
			}
			ctx := httpapi.WithUserID(r.Context(), claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
