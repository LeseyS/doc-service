package v1

import (
	"errors"
	"log/slog"
	"net/http"

	"documents/internal/domain"
	"documents/internal/usecase"
	"documents/pkg/render"
)

type Handlers struct {
	usecase *usecase.UseCase
}

func New(uc *usecase.UseCase) *Handlers {
	return &Handlers{usecase: uc}
}

type response struct {
	Response any       `json:"response,omitempty"`
	Data     any       `json:"data,omitempty"`
	Error    *apiError `json:"error,omitempty"`
}

type apiError struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

func StatusError(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, r, status, response{Error: &apiError{Code: status, Text: http.StatusText(status)}})
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var status int
	switch {
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrLogin),
		errors.Is(err, domain.ErrPassword), errors.Is(err, domain.ErrLoginTaken),
		errors.Is(err, domain.ErrUnknownRecipient):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	default:
		slog.Error("request failed", "error", err)
		StatusError(http.StatusInternalServerError)(w, r)
		return
	}

	render.JSON(w, r, status, response{Error: &apiError{Code: status, Text: err.Error()}})
}
