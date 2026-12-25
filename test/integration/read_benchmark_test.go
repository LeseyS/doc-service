//go:build integration

package integration

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"documents/internal/adapter/cache"
	controller "documents/internal/controller/http"
	"documents/internal/usecase"
)

func BenchmarkRead(b *testing.B) {
	db := newPostgres(b)
	newClient := func(store usecase.Documents) api {
		uc := usecase.New(db, store, "admin")
		return api{t: b, router: controller.NewRouter(uc)}
	}

	const owner = "reader01"
	client := newClient(db)
	token := client.register(owner)
	file := make([]byte, 8<<20)
	_, err := rand.Read(file)
	require.NoError(b, err)
	client.upload(token, `"name":"test.bin","file":true,"mime":"application/octet-stream"`, "", file, 200)
	for i := range 999 {
		meta := fmt.Sprintf(`"name":"file-%03d.bin","file":true,"mime":"application/octet-stream"`, i)
		client.upload(token, meta, "", file[:1024], 200)
	}
	files := client.list(token, "&key=name&value=test.bin")
	require.Len(b, files, 1)
	require.Len(b, client.list(token, "&limit=1000&key=file&value=true"), 1000)

	for _, target := range []struct{ name, path string }{
		{"File8MiB", "docs/" + files[0].ID.String() + "?token="},
		{"List1000", "docs?limit=1000&token="},
	} {
		path := target.path + token
		get := client.request(http.MethodGet, path, "", nil, 200)
		length := strconv.Itoa(get.Body.Len())

		for _, method := range []string{http.MethodGet, http.MethodHead} {
			name := target.name + "/" + method
			b.Run(name+"/Postgres", func(b *testing.B) {
				benchmarkHandler(b, client.router, method, path, length)
			})

			// Прогреваем именно этот метод. Для HEAD по файлу в кеше будут только метаданные.
			warm := newClient(cache.New(db))
			warmPath := target.path + warm.login(owner)
			result := warm.request(method, warmPath, "", nil, 200)
			require.Equal(b, length, result.Header().Get("Content-Length"))
			if method == http.MethodGet {
				require.Equal(b, get.Body.Bytes(), result.Body.Bytes())
			}
			b.Run(name+"/Cache", func(b *testing.B) {
				benchmarkHandler(b, warm.router, method, warmPath, length)
			})
		}
	}
}

func benchmarkHandler(b *testing.B, router http.Handler, method, path, length string) {
	req := httptest.NewRequest(method, "/api/"+path, nil)
	b.ReportAllocs()
	for b.Loop() {
		// При nil Body рекордер не копирует ответ в дополнительный буфер.
		var w httptest.ResponseRecorder
		router.ServeHTTP(&w, req)
		if w.Code != http.StatusOK || w.Header().Get("Content-Length") != length {
			b.Fatalf("status %d, Content-Length %q, want 200 and %s", w.Code, w.Header().Get("Content-Length"), length)
		}
	}
}
