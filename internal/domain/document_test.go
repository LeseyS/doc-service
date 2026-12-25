package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDocumentValidate(t *testing.T) {
	doc := Document{DocumentInfo: DocumentInfo{Name: "test", MIME: "application/json"}}
	require.ErrorIs(t, doc.Validate(), ErrInvalidInput)
	doc.JSON = json.RawMessage(`{"test":`)
	require.ErrorIs(t, doc.Validate(), ErrInvalidInput)
	doc.JSON = json.RawMessage(`[1,2]`)
	require.NoError(t, doc.Validate())

	doc.File = true
	require.ErrorIs(t, doc.Validate(), ErrInvalidInput)
	doc.Content = []byte{}
	require.NoError(t, doc.Validate())
	doc.MIME = "text/plain\r\nX-Test: yes"
	require.ErrorIs(t, doc.Validate(), ErrInvalidInput)
}

func TestDocumentCanRead(t *testing.T) {
	doc := Document{Owner: "owner123", DocumentInfo: DocumentInfo{Grant: []string{"guest123"}}}
	require.True(t, doc.CanRead("owner123"))
	require.True(t, doc.CanRead("guest123"))
	require.False(t, doc.CanRead("other123"))
	doc.Public = true
	require.True(t, doc.CanRead("other123"))
}
