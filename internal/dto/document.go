package dto

import (
	"encoding/json"
	"sync"

	"github.com/google/uuid"

	"documents/internal/domain"
)

type CreateDocumentInput struct {
	Token   string          `json:"token"`
	Name    string          `json:"name"`
	MIME    string          `json:"mime"`
	File    bool            `json:"file"`
	Public  bool            `json:"public"`
	Grant   []string        `json:"grant"`
	JSON    json.RawMessage `json:"-"`
	Content []byte          `json:"-"`
}

type CreateDocumentOutput struct {
	JSON json.RawMessage `json:"json,omitempty"`
	File string          `json:"file,omitempty"`
}

type GetDocumentInput struct {
	ID              uuid.UUID
	SkipFileContent bool
}

type GetDocumentsInput struct {
	Viewer string
	Owner  string
	Key    string
	Value  string
	Limit  int
}

type GetDocumentsOutput struct {
	docs []domain.DocumentInfo
	once sync.Once
	body []byte
	err  error
}

func NewGetDocumentsOutput(docs []domain.DocumentInfo) *GetDocumentsOutput {
	return &GetDocumentsOutput{docs: docs}
}

func (out *GetDocumentsOutput) JSON() ([]byte, error) {
	out.once.Do(func() {
		var response struct {
			Data struct {
				Docs []domain.DocumentInfo `json:"docs"`
			} `json:"data"`
		}
		response.Data.Docs = out.docs
		out.body, out.err = json.Marshal(response)
		out.docs = nil
	})

	return out.body, out.err
}
