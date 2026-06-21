package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidatePassword(t *testing.T) {
	tooLong := make([]byte, 73)
	for i := range tooLong {
		tooLong[i] = 'a'
	}
	tooLong[72] = '!'

	maxOK := make([]byte, 72)
	for i := range maxOK {
		maxOK[i] = 'a'
	}
	maxOK[71] = '!'

	cases := []struct {
		name string
		pw   string
		ok   bool
	}{
		{"too short", "a!@", false},
		{"no special", "abcdefgh", false},
		{"valid short", "ab!@", true},
		{"valid with space", "good pw!", true},
		{"exactly 72 bytes ok", string(maxOK), true},
		{"73 bytes rejected", string(tooLong), false},
		{"unicode special", "pässwörd!", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidatePassword(c.pw)
			if c.ok {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	assert.NoError(t, ValidateName("Ever"))
	assert.NoError(t, ValidateName("  Ever  "))
	assert.Error(t, ValidateName(""))
	assert.Error(t, ValidateName("   "))
	assert.Error(t, ValidateName(string(make([]rune, 61))))
	assert.NoError(t, ValidateName(string(make([]rune, 60))))
}

func TestValidateEmail(t *testing.T) {
	good := []string{
		"a@b.co", "first.last@example.com", "user+tag@sub.example.io",
		"x_y@domain-1.com",
	}
	for _, e := range good {
		assert.NoError(t, ValidateEmail(e), e)
	}
	bad := []string{
		"", "no-at", "@nodomain.com", "nolocal@", "spaces in@email.com", "no@dot",
		string(make([]byte, 255)),
	}
	for _, e := range bad {
		assert.Error(t, ValidateEmail(e), e)
	}
}

func TestNormalize(t *testing.T) {
	assert.Equal(t, "ever@soundflow.test", NormalizeEmail("  Ever@SoundFlow.Test  "))
	assert.Equal(t, "offline downloads", NormalizeTitle("  Offline Downloads  "))
}

func TestSignAndParse(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	now := time.Now().UTC()
	tok, err := s.Issue("user-id-1", now)
	assert.NoError(t, err)
	claims, err := s.Parse(tok)
	assert.NoError(t, err)
	assert.Equal(t, "user-id-1", claims.UserID)
}

func TestParseWrongSecret(t *testing.T) {
	s1 := NewSigner([]byte("0123456789abcdef0123456789abcdef"), 24*time.Hour)
	s2 := NewSigner([]byte("zyxwvutsrqponmlkjihgfedcba987654"), 24*time.Hour)
	now := time.Now().UTC()
	tok, err := s1.Issue("user-id-1", now)
	assert.NoError(t, err)
	_, err = s2.Parse(tok)
	assert.Error(t, err)
}

func TestParseExpired(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	tok, err := s.Issue("u1", time.Now().Add(-2*time.Hour))
	assert.NoError(t, err)
	_, err = s.Parse(tok)
	assert.Error(t, err)
}
