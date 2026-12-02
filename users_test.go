//go:build cgo

package main

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"chorequest/internal/db"
	"chorequest/internal/middleware"
)

func TestManageUsersAndSignIn(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "chorequest.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })
	server := httptest.NewServer(middleware.RequireSitePin(newAppMux()))
	defer server.Close()

	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Client{Jar: jar}
	}
	request := func(client *http.Client, method, path, body string, status int) string {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: got status %d, want %d", method, path, res.StatusCode, status)
		}
		return strings.TrimSpace(string(data))
	}

	guest := newClient()
	request(guest, "POST", "/api/site/login", `{"pin":"9999"}`, 401)
	request(guest, "GET", "/api/users", "", 401)
	request(guest, "POST", "/api/site/login", `{"pin":"0000"}`, 200)
	request(guest, "POST", "/api/admin/users", `{"name":"Guest","pin":"0234"}`, 401)
	request(guest, "POST", "/api/auth/login", `{"pin":"1234"}`, 200)
	request(guest, "GET", "/api/admin/dashboard", "", 200)

	admin := newClient()
	request(admin, "POST", "/api/site/login", `{"pin":"1234"}`, 200)
	request(admin, "GET", "/api/admin/dashboard", "", 200)
	if body := request(admin, "GET", "/api/users", "", 200); body != "[]" {
		t.Fatalf("want empty user array, got %q", body)
	}
	request(admin, "POST", "/api/admin/users", `{"name":"Reserved","pin":"0000"}`, 400)
	request(admin, "POST", "/api/admin/users", `{"name":"Sam","pin":"0234"}`, 200)
	request(admin, "POST", "/api/admin/users", `{"name":"Duplicate","pin":"0234"}`, 409)
	request(admin, "POST", "/api/admin/users", `{"name":"Lee","pin":"4567"}`, 200)
	request(admin, "PUT", "/api/admin/users/1", `{"name":"Sam","pin":"4567"}`, 409)
	request(admin, "PUT", "/api/admin/users/1", `{"name":"Sam's profile"}`, 200)
	if body := request(admin, "GET", "/api/users", "", 200); strings.Contains(body, `"pin"`) {
		t.Fatal("user list exposed the PIN")
	}

	user := newClient()
	request(user, "POST", "/api/site/login", `{"pin":"0234"}`, 200)
	if body := request(user, "GET", "/api/site/check", "", 200); body != `{"authorized":true}` {
		t.Fatal("expected the site session check to authorize the user")
	}
	if body := request(user, "GET", "/api/users/me", "", 200); !strings.Contains(body, `"name":"Sam's profile"`) {
		t.Fatal("user PIN did not identify the edited profile")
	}
	request(admin, "PUT", "/api/admin/users/1", `{"name":"Sam","pin":"6789"}`, 200)
	request(user, "POST", "/api/site/login", `{"pin":"0234"}`, 401)
	request(user, "POST", "/api/site/login", `{"pin":"6789"}`, 200)
	request(admin, "DELETE", "/api/admin/users/1", "", 200)
	request(user, "GET", "/api/users/me", "", 401)
	request(user, "POST", "/api/site/login", `{"pin":"6789"}`, 401)
}
