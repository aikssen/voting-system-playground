package users

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"soundflow/api/internal/platform/auth"
	"soundflow/api/internal/platform/db"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	d := db.NewTestDB(t)
	repo := NewRepository(d)
	signer := auth.NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	fixed := time.Now().UTC().Add(-time.Hour)
	return NewService(Deps{Repo: repo, Signer: signer, Cost: 4, Now: func() time.Time { return fixed }})
}

func TestSignupSuccess(t *testing.T) {
	svc := newTestService(t)
	u, tok, err := svc.Signup(context.Background(), SignupInput{
		Name:            "Ever",
		Email:           "Ever@SoundFlow.Test",
		Password:        "secret!",
		PasswordConfirm: "secret!",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, tok)
	assert.NotEmpty(t, u.ID)
	assert.Equal(t, "ever@soundflow.test", u.Email)
}

func TestSignupEmailNormalized(t *testing.T) {
	svc := newTestService(t)
	_, _, err := svc.Signup(context.Background(), SignupInput{
		Name: "A", Email: "ABC@Example.com", Password: "secret!", PasswordConfirm: "secret!",
	})
	require.NoError(t, err)
}

func TestSignupDuplicateEmail(t *testing.T) {
	svc := newTestService(t)
	in := SignupInput{Name: "A", Email: "a@b.co", Password: "secret!", PasswordConfirm: "secret!"}
	_, _, err := svc.Signup(context.Background(), in)
	require.NoError(t, err)
	_, _, err = svc.Signup(context.Background(), in)
	assert.ErrorIs(t, err, ErrEmailTaken)
}

func TestSignupValidation(t *testing.T) {
	svc := newTestService(t)
	cases := []struct {
		name string
		in   SignupInput
		want map[string]string
	}{
		{
			"empty name", SignupInput{Name: "", Email: "a@b.co", Password: "good!", PasswordConfirm: "good!"},
			map[string]string{"name": "name must be 1-60 characters"},
		},
		{
			"bad email", SignupInput{Name: "A", Email: "no-at", Password: "good!", PasswordConfirm: "good!"},
			map[string]string{"email": "email is not a valid address"},
		},
		{
			"short password", SignupInput{Name: "A", Email: "a@b.co", Password: "a!", PasswordConfirm: "a!"},
			map[string]string{"password": "password too short"},
		},
		{
			"no special", SignupInput{Name: "A", Email: "a@b.co", Password: "longenough", PasswordConfirm: "longenough"},
			map[string]string{"password": "password must contain at least 1 special character"},
		},
		{
			"mismatched confirm", SignupInput{Name: "A", Email: "a@b.co", Password: "good!", PasswordConfirm: "different!"},
			map[string]string{"password_confirm": "passwords do not match"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := svc.Signup(context.Background(), c.in)
			require.Error(t, err)
			var ve *ValidationError
			require.ErrorAs(t, err, &ve)
			for k, v := range c.want {
				assert.Equal(t, v, ve.Fields[k])
			}
		})
	}
}

func TestLogin(t *testing.T) {
	svc := newTestService(t)
	_, _, err := svc.Signup(context.Background(), SignupInput{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	})
	require.NoError(t, err)

	t.Run("ok", func(t *testing.T) {
		u, tok, err := svc.Login(context.Background(), LoginInput{Email: "ever@soundflow.test", Password: "soundflow!"})
		require.NoError(t, err)
		assert.NotEmpty(t, tok)
		assert.NotEmpty(t, u.ID)
	})
	t.Run("wrong password", func(t *testing.T) {
		_, _, err := svc.Login(context.Background(), LoginInput{Email: "ever@soundflow.test", Password: "wrong!"})
		assert.ErrorIs(t, err, ErrInvalidLogin)
	})
	t.Run("unknown email", func(t *testing.T) {
		_, _, err := svc.Login(context.Background(), LoginInput{Email: "noone@soundflow.test", Password: "any!"})
		assert.ErrorIs(t, err, ErrInvalidLogin)
	})
}

func TestSignupUUIDv7(t *testing.T) {
	svc := newTestService(t)
	u, _, err := svc.Signup(context.Background(), SignupInput{
		Name: "Ever", Email: "ever@soundflow.test", Password: "soundflow!", PasswordConfirm: "soundflow!",
	})
	require.NoError(t, err)
	parsed, err := uuid.Parse(u.ID)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(7), parsed.Version())
}
