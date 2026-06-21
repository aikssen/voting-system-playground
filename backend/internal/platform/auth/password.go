package auth

import (
	"errors"
	"unicode/utf8"
)

const (
	MinPasswordRunes = 4
	MaxPasswordBytes = 72
	MinNameRunes     = 1
	MaxNameRunes     = 60
	MaxEmailLen      = 254
)

var ErrPasswordTooShort = errors.New("password too short")
var ErrPasswordTooLong = errors.New("password too long")
var ErrPasswordMissingSpecial = errors.New("password must contain at least 1 special character")
var ErrNameInvalid = errors.New("name must be 1-60 characters")
var ErrEmailInvalid = errors.New("email is not a valid address")

const specialChars = `!@#$%^&*()_+-=[]{};':"\|,.<>/?`

func IsSpecial(r rune) bool {
	for _, s := range specialChars {
		if r == s {
			return true
		}
	}
	return false
}

func ValidatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordRunes {
		return ErrPasswordTooShort
	}
	if len(pw) > MaxPasswordBytes {
		return ErrPasswordTooLong
	}
	hasSpecial := false
	for _, r := range pw {
		if IsSpecial(r) {
			hasSpecial = true
			break
		}
	}
	if !hasSpecial {
		return ErrPasswordMissingSpecial
	}
	return nil
}

func ValidateName(name string) error {
	trimmed := trimSpace(name)
	n := utf8.RuneCountInString(trimmed)
	if n < MinNameRunes || n > MaxNameRunes {
		return ErrNameInvalid
	}
	return nil
}

func ValidateEmail(email string) error {
	if len(email) == 0 || len(email) > MaxEmailLen {
		return ErrEmailInvalid
	}
	at := -1
	for i, r := range email {
		if r == '@' {
			at = i
			break
		}
	}
	if at <= 0 || at == len(email)-1 {
		return ErrEmailInvalid
	}
	local := email[:at]
	domain := email[at+1:]
	if !validLocal(local) || !validDomain(domain) {
		return ErrEmailInvalid
	}
	return nil
}

func validLocal(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '.' || r == '_' || r == '-' || r == '+' || r == '%'
		if !ok {
			return false
		}
	}
	return true
}

func validDomain(s string) bool {
	if s == "" {
		return false
	}
	hasDot := false
	last := rune(0)
	for _, r := range s {
		if r == '.' {
			hasDot = true
		}
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-'
		if !ok {
			return false
		}
		last = r
	}
	if !hasDot || last == '.' {
		return false
	}
	return true
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end {
		r, size := utf8.DecodeRuneInString(s[start:end])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		start += size
	}
	for end > start {
		r, size := utf8.DecodeLastRuneInString(s[:end])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		end -= size
	}
	return s[start:end]
}

func NormalizeEmail(email string) string {
	return trimSpace(toLower(email))
}

func toLower(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}

func NormalizeTitle(title string) string {
	return trimSpace(toLower(title))
}
