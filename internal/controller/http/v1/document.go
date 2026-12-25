package v1

import (
	"mime"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"documents/internal/domain"
	"documents/internal/dto"
	"documents/pkg/render"
)

func (h *Handlers) GetDocument(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, domain.ErrInvalidInput)
		return
	}

	input := dto.GetDocumentInput{ID: id, SkipFileContent: r.Method == http.MethodHead}
	doc, err := h.usecase.GetDocument(r.Context(), r.URL.Query().Get("token"), input)
	if err != nil {
		writeError(w, r, err)
		return
	}

	if doc.File {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": doc.Name}))
		if r.Method == http.MethodHead {
			render.Headers(w, http.StatusOK, doc.MIME, doc.FileSize)
			return
		}
		render.Write(w, r, http.StatusOK, doc.MIME, doc.Content)
		return
	}
	render.JSON(w, r, http.StatusOK, response{Data: doc.JSON})
}

func (h *Handlers) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, domain.ErrInvalidInput)
		return
	}

	err = h.usecase.DeleteDocument(r.Context(), r.URL.Query().Get("token"), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	render.JSON(w, r, http.StatusOK, response{Response: map[string]bool{id.String(): true}})
}
