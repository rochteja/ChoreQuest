//go:build cgo

package main

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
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

	if _, err := db.DB.Exec(`INSERT INTO shopping_lists(id,name) VALUES (1,'General');
		INSERT INTO push_subscriptions(device_id,endpoint,auth,p256dh,subject)
		VALUES ('test-device','https://example.test/push','test','test','https://example.test');`); err != nil {
		t.Fatal(err)
	}
	request(user, "POST", "/api/shopping/lists/1/items", `{"name":"Milk","created_by_name":"Fake"}`, 200)
	request(user, "POST", "/api/todos", `{"text":"Buy bread","created_by_name":"Fake"}`, 200)
	for _, path := range []string{"/api/shopping/lists/1/items", "/api/todos"} {
		if body := request(user, "GET", path, "", 200); !strings.Contains(body, `"created_by_name":"Sam's profile"`) || !strings.Contains(body, `"created_by_user_id":1`) {
			t.Fatalf("%s did not persist the signed-in creator", path)
		}
	}
	for _, want := range []string{"Sam's profile added Milk to General", "Sam's profile added Buy bread to To-Do"} {
		var count int
		if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries WHERE body=?`, want).Scan(&count); err != nil || count != 1 {
			t.Fatalf("expected one notification with body %q, got %d (%v)", want, count, err)
		}
	}

	request(user, "POST", "/api/auth/login", `{"pin":"1234"}`, 200)
	origin, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	tokens := make(map[string]string)
	for _, cookie := range user.Jar.Cookies(origin) {
		tokens[cookie.Name] = cookie.Value
	}
	if tokens["site_token"] == "" || tokens["user_token"] == "" || tokens["admin_token"] == "" {
		t.Fatal("expected site, user, and admin cookies before logout")
	}
	request(user, "POST", "/api/site/logout", "", 200)
	if len(user.Jar.Cookies(origin)) != 0 {
		t.Fatal("site logout did not clear the session cookies")
	}
	if middleware.IsValidSiteSession(tokens["site_token"]) || middleware.IsValidSession(tokens["admin_token"]) {
		t.Fatal("site or admin session remained valid after logout")
	}
	if _, err := db.GetUserIDFromSession(tokens["user_token"]); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected the old user session to be deleted, got %v", err)
	}
	request(user, "GET", "/api/users/me", "", 401)
	request(user, "POST", "/api/site/logout", "", 200)
	request(user, "POST", "/api/site/login", `{"pin":"4567"}`, 200)
	if body := request(user, "GET", "/api/users/me", "", 200); !strings.Contains(body, `"name":"Lee"`) {
		t.Fatal("signing back in did not switch the user")
	}
	request(user, "GET", "/api/admin/dashboard", "", 401)

	request(admin, "PUT", "/api/admin/users/1", `{"name":"Sam","pin":"6789"}`, 200)
	request(user, "POST", "/api/site/login", `{"pin":"0234"}`, 401)
	request(user, "POST", "/api/site/login", `{"pin":"6789"}`, 200)
	request(admin, "DELETE", "/api/admin/users/1", "", 200)
	request(user, "GET", "/api/users/me", "", 401)
	request(user, "POST", "/api/site/login", `{"pin":"6789"}`, 401)
}
