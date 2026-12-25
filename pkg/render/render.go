package render

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

func JSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		slog.Error("encode response", "error", err)
		status = http.StatusInternalServerError
		data = []byte(`{"error":{"code":500,"text":"Internal Server Error"}}`)
	}
	Write(w, r, status, "application/json", data)
}

func Write(w http.ResponseWriter, r *http.Request, status int, contentType string, data []byte) {
	Headers(w, status, contentType, len(data))
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func Headers(w http.ResponseWriter, status int, contentType string, size int) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(size))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
}
