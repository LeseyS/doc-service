package domain

import (
	"encoding/json"
	"mime"
	"slices"
	"strings"

	"github.com/google/uuid"
)

type DocumentInfo struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	MIME    string    `json:"mime"`
	File    bool      `json:"file"`
	Public  bool      `json:"public"`
	Created string    `json:"created"`
	Grant   []string  `json:"grant"`
}

type Document struct {
	DocumentInfo
	Owner    string
	FileSize int
	JSON     json.RawMessage
	Content  []byte
}

func (d Document) CanRead(login string) bool {
	return d.Owner == login || d.Public || slices.Contains(d.Grant, login)
}

func (d Document) Validate() error {
	if strings.TrimSpace(d.Name) == "" || strings.ContainsAny(d.Name, "\x00\r\n") {
		return ErrInvalidInput
	}
	if d.File != (d.Content != nil) || (!d.File && d.JSON == nil) {
		return ErrInvalidInput
	}
	if d.JSON != nil && !json.Valid(d.JSON) {
		return ErrInvalidInput
	}
	mediaType, _, err := mime.ParseMediaType(d.MIME)
	if err != nil || !strings.Contains(mediaType, "/") || strings.ContainsAny(d.MIME, "\r\n") {
		return ErrInvalidInput
	}
	for _, login := range d.Grant {
		if !loginPattern.MatchString(login) {
			return ErrLogin
		}
	}
	return nil
}
