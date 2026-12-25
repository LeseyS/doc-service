package v1

import (
	"encoding/json"
	"io"
	"net/http"

	"documents/internal/domain"
	"documents/internal/dto"
	"documents/pkg/render"
)

const maxUploadSize = 10 << 20

func (h *Handlers) CreateDocument(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, r, domain.ErrInvalidInput)
		return
	}

	var input dto.CreateDocumentInput
	if err := json.Unmarshal([]byte(r.PostForm.Get("meta")), &input); err != nil {
		writeError(w, r, domain.ErrInvalidInput)
		return
	}

	if r.PostForm.Has("json") {
		input.JSON = json.RawMessage(r.PostForm.Get("json"))
	}

	files := r.MultipartForm.File["file"]
	if len(files) > 1 {
		writeError(w, r, domain.ErrInvalidInput)
		return
	}

	if len(files) == 1 {
		file, err := files[0].Open()
		if err != nil {
			writeError(w, r, err)
			return
		}
		defer func() { _ = file.Close() }()

		input.Content, err = io.ReadAll(file)
		if err != nil {
			writeError(w, r, err)
			return
		}
	}

	output, err := h.usecase.CreateDocument(r.Context(), input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	render.JSON(w, r, http.StatusOK, response{Data: output})
}
