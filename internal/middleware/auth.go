package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"chorequest/internal/db"
)

var (
	sessions  = map[string]bool{}
	sessionMu sync.RWMutex
)

func CreateSession(token string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()

	sessions[token] = true
}

func DeleteSession(token string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()

	delete(sessions, token)
}

func IsValidSession(token string) bool {
	sessionMu.RLock()
	defer sessionMu.RUnlock()

	return sessions[token]
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Admin-Token")

		if token == "" {
			if c, err := r.Cookie("admin_token"); err == nil {
				token = c.Value
			}
		}

		if !IsValidSession(token) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)

			json.NewEncoder(w).Encode(
				map[string]string{
					"error": "unauthorized",
				},
			)

			return
		}

		next.ServeHTTP(w, r)
	})
}

func VerifyPin(pin string) bool {
	stored, err := db.GetSetting("admin_pin")
	if err != nil {
		return false
	}

	return pin == stored
}

func VerifySitePin(pin string) bool {
	stored, err := db.GetSetting("site_pin")
	if err != nil {
		return false
	}

	return pin == stored
}

func CreateSiteSession(token string, expiresAt time.Time) error {
	_, err := db.DB.Exec(`INSERT INTO site_sessions (token, expires_at) VALUES (?, ?)`, token, expiresAt)
	return err
}

func DeleteSiteSession(token string) {
	db.DB.Exec(`DELETE FROM site_sessions WHERE token=?`, token)
}

func IsValidSiteSession(token string) bool {
	if token == "" {
		return false
	}
	var expiresAt time.Time
	err := db.DB.QueryRow(`SELECT expires_at FROM site_sessions WHERE token=?`, token).Scan(&expiresAt)
	if err != nil {
		return false
	}
	if time.Now().After(expiresAt) {
		db.DB.Exec(`DELETE FROM site_sessions WHERE token=?`, token)
		return false
	}
	return true
}

func RequireSitePin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		isLoginRoute := path == "/api/login" || path == "/api/auth/login"
		isPublicRoute := path == "/api/site/login" || path == "/api/site/check" || path == "/api/site/logout"
		isApiRoute := strings.HasPrefix(path, "/api/")

		// Login endpoints and static assets are always public
		if isLoginRoute || isPublicRoute || !isApiRoute {
			next.ServeHTTP(w, r)
			return
		}

		// Check site access first (0000 PIN creates site_token)
		siteToken := ""
		if c, err := r.Cookie("site_token"); err == nil {
			siteToken = c.Value
		}
		if !IsValidSiteSession(siteToken) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "site_locked"})
			return
		}

		// Site access validated, now check user/admin auth for data access
		adminToken := r.Header.Get("X-Admin-Token")
		if adminToken == "" {
			if c, err := r.Cookie("admin_token"); err == nil {
				adminToken = c.Value
			}
		}
		if IsValidSession(adminToken) {
			next.ServeHTTP(w, r)
			return
		}

		userToken := r.Header.Get("X-User-Token")
		if userToken == "" {
			if c, err := r.Cookie("user_token"); err == nil {
				userToken = c.Value
			}
		}
		if IsValidUserSession(userToken) {
			next.ServeHTTP(w, r)
			return
		}

		// Not authenticated
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
	})
}

// User Session Management

// IsValidUserSession checks if a user session is valid
func IsValidUserSession(token string) bool {
	_, err := db.GetUserIDFromSession(token)
	return err == nil
}

// GetUserIDFromToken retrieves the user ID from a session token
func GetUserIDFromToken(token string) (int, error) {
	return db.GetUserIDFromSession(token)
}

// RequireUserAuth is middleware that requires user authentication
func RequireUserAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-User-Token")

		if token == "" {
			if c, err := r.Cookie("user_token"); err == nil {
				token = c.Value
			}
		}

		if !IsValidUserSession(token) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

