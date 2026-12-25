package v1

import (
	"net/http"
	"strconv"

	"documents/internal/domain"
	"documents/internal/dto"
	"documents/pkg/render"
)

func (h *Handlers) GetDocuments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	input := dto.GetDocumentsInput{
		Owner: query.Get("login"),
		Key:   query.Get("key"),
		Value: query.Get("value"),
		Limit: 100,
	}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			writeError(w, r, domain.ErrInvalidInput)
			return
		}
		input.Limit = limit
	}

	output, err := h.usecase.GetDocuments(r.Context(), query.Get("token"), input)
	if err != nil {
		writeError(w, r, err)
		return
	}

	body, err := output.JSON()
	if err != nil {
		writeError(w, r, err)
		return
	}
	render.Write(w, r, http.StatusOK, "application/json", body)
}
