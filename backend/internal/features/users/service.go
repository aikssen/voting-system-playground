package users

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"soundflow/api/internal/platform/auth"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrInvalidLogin = errors.New("invalid email or password")
)

type Service struct {
	repo   *Repository
	signer *auth.Signer
	cost   int
	nowFn  func() time.Time
}

type Deps struct {
	Repo   *Repository
	Signer *auth.Signer
	Cost   int
	Now    func() time.Time
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = func() time.Time { return time.Now().UTC() }
	}
	return &Service{repo: d.Repo, signer: d.Signer, cost: d.Cost, nowFn: d.Now}
}

type SignupInput struct {
	Name            string
	Email           string
	Password        string
	PasswordConfirm string
}

func (s *Service) Signup(ctx context.Context, in SignupInput) (User, string, error) {
	fields := map[string]string{}
	name := strings_trim(in.Name)
	email := auth.NormalizeEmail(in.Email)

	if err := auth.ValidateName(name); err != nil {
		fields["name"] = err.Error()
	}
	if err := auth.ValidateEmail(email); err != nil {
		fields["email"] = err.Error()
	}
	if err := auth.ValidatePassword(in.Password); err != nil {
		fields["password"] = err.Error()
	}
	if in.Password != in.PasswordConfirm {
		fields["password_confirm"] = "passwords do not match"
	}
	if len(fields) > 0 {
		return User{}, "", validationErr(fields)
	}

	hash, err := auth.HashPassword(in.Password, s.cost)
	if err != nil {
		return User{}, "", err
	}

	u := User{
		ID:        uuid.Must(uuid.NewV7()).String(),
		Name:      name,
		Email:     email,
		CreatedAt: s.nowFn(),
	}
	if err := s.repo.Insert(ctx, u, hash); err != nil {
		return User{}, "", err
	}
	tok, err := s.signer.Issue(u.ID, s.nowFn())
	if err != nil {
		return User{}, "", err
	}
	return u, tok, nil
}

type LoginInput struct {
	Email    string
	Password string
}

func (s *Service) Login(ctx context.Context, in LoginInput) (User, string, error) {
	u, hash, err := s.repo.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return User{}, "", ErrInvalidLogin
		}
		return User{}, "", err
	}
	if !auth.VerifyPassword(hash, in.Password) {
		return User{}, "", ErrInvalidLogin
	}
	tok, err := s.signer.Issue(u.ID, s.nowFn())
	if err != nil {
		return User{}, "", err
	}
	return u, tok, nil
}

func (s *Service) Me(ctx context.Context, id string) (User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) SignupAndLogin(ctx context.Context, in SignupInput, _ string) (string, error) {
	_, tok, err := s.Signup(ctx, in)
	return tok, err
}

type ValidationError struct{ Fields map[string]string }

func (v *ValidationError) Error() string { return "validation failed" }

func validationErr(f map[string]string) error { return &ValidationError{Fields: f} }

func strings_trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
