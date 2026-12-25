package domain

import "errors"

var (
	ErrInvalidInput     = errors.New("invalid parameters")
	ErrLogin            = errors.New("login must contain at least 8 Latin letters or digits")
	ErrPassword         = errors.New("password must contain at least 8 characters, including uppercase, lowercase, a digit and a special character, and fit in 72 bytes")
	ErrLoginTaken       = errors.New("login already taken")
	ErrUnknownRecipient = errors.New("grant contains an unregistered login")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrNotFound         = errors.New("document not found")
)
