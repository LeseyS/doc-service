package domain

import (
	"regexp"
	"unicode"
	"unicode/utf8"
)

var loginPattern = regexp.MustCompile("^[a-zA-Z0-9]{8,}$")

func ValidateUser(login, password string) error {
	if !loginPattern.MatchString(login) {
		return ErrLogin
	}

	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return ErrPassword
	}

	var lower, upper, digit, special bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		case !unicode.IsLetter(r) && !unicode.IsNumber(r):
			special = true
		}
	}

	if !lower || !upper || !digit || !special {
		return ErrPassword
	}

	return nil
}
