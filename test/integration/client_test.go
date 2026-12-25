//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"documents/internal/adapter/cache"
	"documents/internal/adapter/postgres"
	controller "documents/internal/controller/http"
	"documents/internal/domain"
	"documents/internal/usecase"
)

type api struct {
	t      testing.TB
	router http.Handler
}

const testPassword = "Strong1!"

func newAPI(t *testing.T) api {
	t.Helper()
	db := newPostgres(t)
	return api{t: t, router: controller.NewRouter(usecase.New(db, cache.New(db), "admin"))}
}

func newPostgres(t testing.TB) *postgres.Postgres {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://documents:documents@localhost:5434/documents?sslmode=disable"
	}

	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	_, err = pool.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		require.NoError(t, err)
	})
	migration, err := os.ReadFile("../../migration/postgres/000001_init.up.sql")
	require.NoError(t, err)
	_, err = pool.Exec(ctx, string(migration))
	require.NoError(t, err)

	return postgres.New(pool)
}

func (client api) request(method, path, contentType string, body io.Reader, status int) *httptest.ResponseRecorder {
	t := client.t
	t.Helper()
	req := httptest.NewRequest(method, "/api/"+path, body)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	client.router.ServeHTTP(w, req)
	require.Equal(t, status, w.Code, w.Body.String())
	if method == "HEAD" {
		require.Empty(t, w.Body.Bytes())
	} else if status >= 400 {
		var result struct {
			Error struct {
				Code int
				Text string
			}
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
		require.Equal(t, status, result.Error.Code)
		require.NotEmpty(t, result.Error.Text)
	}
	return w
}

func (client api) form(path, fields string, status int) string {
	t := client.t
	t.Helper()
	return client.request("POST", path, "application/x-www-form-urlencoded", strings.NewReader(fields), status).Body.String()
}

func (client api) register(login string) string {
	t := client.t
	t.Helper()
	result := client.form("register", "token=admin&login="+login+"&pswd="+testPassword, 200)
	require.JSONEq(t, `{"response":{"login":"`+login+`"}}`, result)
	return client.login(login)
}

func (client api) login(login string) string {
	t := client.t
	t.Helper()
	fields := "login=" + login + "&pswd=" + testPassword
	var auth struct{ Response struct{ Token string } }
	require.NoError(t, json.Unmarshal([]byte(client.form("auth", fields, 200)), &auth))
	require.NotEmpty(t, auth.Response.Token)
	return auth.Response.Token
}

func (client api) upload(owner, meta, payload string, file []byte, status int) string {
	t := client.t
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("meta", `{"token":"`+owner+`",`+meta+`}`))
	if payload != "" {
		require.NoError(t, writer.WriteField("json", payload))
	}
	if file != nil {
		part, err := writer.CreateFormFile("file", "test.bin")
		require.NoError(t, err)
		_, err = part.Write(file)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return client.request("POST", "docs", writer.FormDataContentType(), &body, status).Body.String()
}

func (client api) list(token, filter string) []domain.DocumentInfo {
	t := client.t
	t.Helper()
	w := client.request("GET", "docs?token="+token+filter, "", nil, 200)
	var result struct {
		Data struct{ Docs []domain.DocumentInfo }
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	require.NotNil(t, result.Data.Docs)
	return result.Data.Docs
}
