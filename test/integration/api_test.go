//go:build integration

package integration

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPI(t *testing.T) {
	client := newAPI(t)

	client.form("register", "token=invalid&login=owner123&pswd=Strong1!", 401)
	client.form("register", "token=admin&login=short&pswd=Strong1!", 400)
	owner := client.register("owner123")
	guest := client.register("guest123")
	stranger := client.register("other123")
	client.form("register", "token=admin&login=owner123&pswd=Strong1!", 400)
	client.form("auth", "login=owner123&pswd=wrong", 401)

	require.Empty(t, client.list(owner, ""))
	client.upload(owner, `"name":"bad"`, "{", nil, 400)
	client.upload(owner, `"name":"missing","file":true`, "", nil, 400)
	require.JSONEq(t, `{"data":{"json":{"private":true}}}`, client.upload(owner, `"name":"z"`, `{"private":true}`, nil, 200))
	client.upload(owner, `"name":"a","public":true`, `[1,2]`, nil, 200)
	file := []byte{0, 255, 42}
	result := client.upload(owner, `"name":"test.bin","mime":"application/octet-stream","file":true,"grant":["guest123"]`, `{"v":1}`, file, 200)
	require.JSONEq(t, `{"data":{"file":"test.bin","json":{"v":1}}}`, result)

	docs := client.list(owner, "")
	require.Len(t, docs, 3)
	require.Equal(t, "a", docs[0].Name)
	require.Equal(t, "test.bin", docs[1].Name)
	require.True(t, docs[1].File)
	require.NotEmpty(t, docs[1].Created)
	require.Equal(t, []string{"guest123"}, docs[1].Grant)
	require.Equal(t, "z", docs[2].Name)
	require.Empty(t, client.list(guest, ""))
	require.Equal(t, docs[:2], client.list(guest, "&login=owner123"))
	require.Equal(t, docs[:1], client.list(stranger, "&login=owner123"))
	require.Equal(t, docs[:1], client.list(owner, "&limit=1"))
	for key, value := range map[string]string{
		"id": docs[1].ID.String(), "mime": docs[1].MIME, "name": "test.bin", "file": "true", "grant": "guest123",
	} {
		require.Equal(t, docs[1:2], client.list(owner, "&key="+key+"&value="+url.QueryEscape(value)))
	}
	require.Equal(t, docs[:1], client.list(owner, "&key=public&value=true"))
	client.request("GET", "docs?token="+owner+"&key=unknown&value=x", "", nil, 400)
	client.request("GET", "docs?token="+owner+"&limit=-1", "", nil, 400)
	client.request("PUT", "docs", "", nil, 405)
	client.request("HEAD", "docs?token="+owner, "", nil, 200)
	client.request("HEAD", "docs", "", nil, 401)

	path := func(i int, token string) string {
		return "docs/" + docs[i].ID.String() + "?token=" + token
	}
	w := client.request("GET", path(0, stranger), "", nil, 200)
	require.JSONEq(t, `{"data":[1,2]}`, w.Body.String())
	client.request("GET", path(2, owner), "", nil, 200)
	client.request("GET", path(2, guest), "", nil, 403)
	coldHead := client.request("HEAD", path(1, guest), "", nil, 200)
	client.request("HEAD", path(1, stranger), "", nil, 403)
	w = client.request("GET", path(1, guest), "", nil, 200)
	require.Equal(t, w.Header(), coldHead.Header())
	require.Equal(t, file, w.Body.Bytes())
	require.Equal(t, "application/octet-stream", w.Header().Get("Content-Type"))
	head := client.request("HEAD", path(1, guest), "", nil, 200)
	require.Equal(t, w.Header(), head.Header())
	client.request("HEAD", path(1, stranger), "", nil, 403)
	client.request("DELETE", path(1, guest), "", nil, 403)
	w = client.request("DELETE", path(1, owner), "", nil, 200)
	require.JSONEq(t, fmt.Sprintf(`{"response":{"%s":true}}`, docs[1].ID), w.Body.String())
	client.request("HEAD", path(1, guest), "", nil, 404)
	client.request("GET", path(1, owner), "", nil, 404)
	require.Equal(t, docs[:1], client.list(guest, "&login=owner123"))
	require.Len(t, client.list(owner, ""), 2)

	w = client.request("DELETE", "auth/"+owner, "", nil, 200)
	require.JSONEq(t, fmt.Sprintf(`{"response":{"%s":true}}`, owner), w.Body.String())
	client.request("GET", "docs?token="+owner, "", nil, 401)
	client.request("GET", path(2, owner), "", nil, 401)
	client.request("DELETE", "auth/"+owner, "", nil, 401)
}

func TestListHeadMatchesGet(t *testing.T) {
	client := newAPI(t)
	owner := client.register("owner123")
	guest := client.register("guest123")
	path := "docs?token=" + guest + "&login=owner123&key=file&value=false&limit=1000"

	check := func() int {
		t.Helper()
		head := client.request("HEAD", path, "", nil, 200)
		get := client.request("GET", path, "", nil, 200)
		require.Equal(t, get.Header(), head.Header())
		require.Equal(t, strconv.Itoa(get.Body.Len()), head.Header().Get("Content-Length"))
		return get.Body.Len()
	}

	empty := check()
	client.upload(owner, `"name":"private"`, "{}", nil, 200)
	require.Equal(t, empty, check())
	client.upload(owner, `"name":"Отчёт <A&B>","grant":["guest123"]`, "{}", nil, 200)
	require.Greater(t, check(), empty)

	docs := client.list(owner, "&key=grant&value=guest123")
	require.Len(t, docs, 1)
	client.request("DELETE", "docs/"+docs[0].ID.String()+"?token="+owner, "", nil, 200)
	require.Equal(t, empty, check())
}

func TestGrantRequiresRegisteredUsers(t *testing.T) {
	client := newAPI(t)
	owner := client.register("owner123")
	guest := client.register("guest123")
	const meta = `"name":"note","grant":["guest123","future01"]`

	result := client.upload(owner, meta, `{"private":true}`, nil, 400)
	require.JSONEq(t, `{"error":{"code":400,"text":"grant contains an unregistered login"}}`, result)
	future := client.register("future01")
	require.Empty(t, client.list(owner, ""))
	require.Empty(t, client.list(future, "&login=owner123"))

	client.upload(owner, meta, `{"private":true}`, nil, 200)
	require.Len(t, client.list(guest, "&login=owner123"), 1)
	require.Len(t, client.list(future, "&login=owner123"), 1)
}

func TestEmptyFileAndJSONNull(t *testing.T) {
	client := newAPI(t)
	owner := client.register("owner123")
	result := client.upload(owner, `"name":"empty.bin","mime":"application/octet-stream","file":true`, "", []byte{}, 200)
	require.JSONEq(t, `{"data":{"file":"empty.bin"}}`, result)
	client.upload(owner, `"name":"null.json"`, "null", nil, 200)
	docs := client.list(owner, "")
	require.Len(t, docs, 2)
	require.True(t, docs[0].File)
	filePath := "docs/" + docs[0].ID.String() + "?token=" + owner
	head := client.request("HEAD", filePath, "", nil, 200)
	require.Equal(t, "0", head.Header().Get("Content-Length"))
	w := client.request("GET", filePath, "", nil, 200)
	require.Equal(t, w.Header(), head.Header())
	require.Empty(t, w.Body.Bytes())
	require.Equal(t, "application/octet-stream", w.Header().Get("Content-Type"))
	jsonPath := "docs/" + docs[1].ID.String() + "?token=" + owner
	head = client.request("HEAD", jsonPath, "", nil, 200)
	w = client.request("GET", jsonPath, "", nil, 200)
	require.Equal(t, w.Header(), head.Header())
	require.JSONEq(t, `{"data":null}`, w.Body.String())
}
