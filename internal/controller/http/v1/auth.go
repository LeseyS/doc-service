package v1

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/go-chi/chi/v5"

	"documents/internal/domain"
	"documents/internal/dto"
	"documents/pkg/render"
)

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	input, err := readCredentials(w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.usecase.Register(r.Context(), input); err != nil {
		writeError(w, r, err)
		return
	}

	render.JSON(w, r, http.StatusOK, response{Response: map[string]string{"login": input.Login}})
}

func (h *Handlers) Auth(w http.ResponseWriter, r *http.Request) {
	input, err := readCredentials(w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}

	token, err := h.usecase.Auth(r.Context(), input)
	if err != nil {
		writeError(w, r, err)
		return
	}

	render.JSON(w, r, http.StatusOK, response{Response: map[string]string{"token": token}})
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if err := h.usecase.Logout(token); err != nil {
		writeError(w, r, err)
		return
	}

	render.JSON(w, r, http.StatusOK, response{Response: map[string]bool{token: true}})
}

func readCredentials(w http.ResponseWriter, r *http.Request) (dto.Credentials, error) {
	var input dto.Credentials
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch contentType {
	case "application/json":
		data, err := io.ReadAll(r.Body)
		if err != nil || json.Unmarshal(data, &input) != nil {
			return input, domain.ErrInvalidInput
		}
		return input, nil
	case "multipart/form-data":
		if err := r.ParseMultipartForm(64 << 10); err != nil {
			return input, domain.ErrInvalidInput
		}
	default:
		if err := r.ParseForm(); err != nil {
			return input, domain.ErrInvalidInput
		}
	}

	input.Token = r.PostForm.Get("token")
	input.Login = r.PostForm.Get("login")
	input.Password = r.PostForm.Get("pswd")

	return input, nil
}
