package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/middleware"
)

// POST /api/login
// Unified login endpoint - single PIN entry
// 0000 = default site access (no specific user)
// 1234 = admin access
// User PIN = that user logged in
func UnifiedLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Pin string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Printf("login decode failed: %v", err)
		jsonErr(w, 400, "bad request")
		return
	}

	if body.Pin == "" {
		jsonErr(w, 400, "pin is required")
		return
	}

	// Always grant site access (this is the site PIN)
	siteToken := randToken()
	if siteToken == "" {
		jsonErr(w, 500, "could not create session")
		return
	}
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := middleware.CreateSiteSession(siteToken, expiresAt); err != nil {
		log.Printf("site session create failed: %v", err)
		jsonErr(w, 500, "could not create session")
		return
	}

	response := map[string]interface{}{
		"site_token": siteToken,
		"type":       "user",
	}

	// Check if it's the admin PIN (1234)
	if body.Pin == "1234" {
		adminToken := randToken()
		if adminToken == "" {
			jsonErr(w, 500, "could not create session")
			return
		}
		log.Printf("admin login success")
		middleware.CreateSession(adminToken)
		http.SetCookie(w, &http.Cookie{
			Name:     "admin_token",
			Value:    adminToken,
			Path:     "/",
			HttpOnly: false,
			SameSite: http.SameSiteLaxMode,
		})
		response["admin_token"] = adminToken
		response["type"] = "admin"
		jsonOK(w, response)
		return
	}

	// Check if it's a user PIN
	user, err := db.GetUserByPin(body.Pin)
	if err == nil {
		// User found
		userToken := randToken()
		if userToken == "" {
			jsonErr(w, 500, "could not create session")
			return
		}

		if err := db.CreateUserSession(userToken, user.ID, expiresAt); err != nil {
			log.Printf("user session create failed: %v", err)
			jsonErr(w, 500, "could not create session")
			return
		}

		log.Printf("user login success: user=%d (%s)", user.ID, user.Name)

		http.SetCookie(w, &http.Cookie{
			Name:     "user_token",
			Value:    userToken,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Expires:  expiresAt,
			MaxAge:   30 * 24 * 60 * 60,
		})

		response["user_token"] = userToken
		response["user"] = user
		response["type"] = "user"
		jsonOK(w, response)
		return
	}

	// PIN "0000" or unrecognized PIN = default site access
	log.Printf("default site access granted (PIN: %s)", body.Pin)
	http.SetCookie(w, &http.Cookie{
		Name:     "site_token",
		Value:    siteToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   30 * 24 * 60 * 60,
	})
	response["type"] = "guest"
	jsonOK(w, response)
}

// POST /api/users/login
// User login with PIN
func UserLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID int    `json:"user_id"`
		Pin    string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Printf("user login decode failed: %v", err)
		jsonErr(w, 400, "bad request")
		return
	}

	if !db.VerifyUserPin(body.UserID, body.Pin) {
		log.Printf("user login failed: invalid pin for user %d", body.UserID)
		jsonErr(w, 401, "invalid pin")
		return
	}

	token := randToken()
	if token == "" {
		jsonErr(w, 500, "could not create session")
		return
	}

	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := db.CreateUserSession(token, body.UserID, expiresAt); err != nil {
		log.Printf("user session create failed: %v", err)
		jsonErr(w, 500, "could not create session")
		return
	}

	log.Printf("user login success: user=%d token=%s", body.UserID, token[:8])

	http.SetCookie(w, &http.Cookie{
		Name:     "user_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   30 * 24 * 60 * 60,
	})

	user, err := db.GetUser(body.UserID)
	if err != nil {
		jsonErr(w, 500, "could not fetch user")
		return
	}

	jsonOK(w, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// POST /api/users/logout
// User logout
func UserLogout(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-User-Token")
	if token == "" {
		if c, err := r.Cookie("user_token"); err == nil {
			token = c.Value
		}
	}
	if token != "" {
		db.DeleteUserSession(token)
	}
	http.SetCookie(w, &http.Cookie{Name: "user_token", Value: "", Path: "/", MaxAge: -1})
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/users/check
// Check current user session
func UserCheck(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-User-Token")
	if token == "" {
		if c, err := r.Cookie("user_token"); err == nil {
			token = c.Value
		}
	}

	if token == "" {
		jsonOK(w, map[string]interface{}{"authorized": false})
		return
	}

	userID, err := middleware.GetUserIDFromToken(token)
	if err != nil {
		jsonOK(w, map[string]interface{}{"authorized": false})
		return
	}

	user, err := db.GetUser(userID)
	if err != nil {
		jsonOK(w, map[string]interface{}{"authorized": false})
		return
	}

	jsonOK(w, map[string]interface{}{
		"authorized": true,
		"user":       user,
	})
}

// GET /api/users/me
// Get current logged-in user
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-User-Token")
	if token == "" {
		if c, err := r.Cookie("user_token"); err == nil {
			token = c.Value
		}
	}

	if token == "" {
		jsonErr(w, 401, "not authenticated")
		return
	}

	userID, err := middleware.GetUserIDFromToken(token)
	if err != nil {
		jsonErr(w, 401, "invalid session")
		return
	}

	user, err := db.GetUser(userID)
	if err != nil {
		jsonErr(w, 500, "could not fetch user")
		return
	}

	jsonOK(w, user)
}

// GET /api/users
// List all users (public, for context)
func ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := db.ListUsers()
	if err != nil {
		log.Printf("list users failed: %v", err)
		jsonErr(w, 500, "could not fetch users")
		return
	}

	jsonOK(w, users)
}

// Admin endpoints

// POST /api/admin/users
// Create a new user
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Pin   string `json:"pin"`
		Icon  string `json:"icon"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}

	if body.Name == "" || body.Pin == "" {
		jsonErr(w, 400, "name and pin are required")
		return
	}

	userID, err := db.CreateUser(body.Name, body.Pin, body.Icon, body.Color)
	if err != nil {
		log.Printf("create user failed: %v", err)
		jsonErr(w, 500, "could not create user")
		return
	}

	user, _ := db.GetUser(userID)
	jsonOK(w, user)
}

// PUT /api/admin/users/{id}
// Update user
func UpdateUserAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		jsonErr(w, 400, "invalid user id")
		return
	}

	var body struct {
		Name  string `json:"name"`
		Icon  string `json:"icon"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}

	if err := db.UpdateUser(userID, body.Name, body.Icon, body.Color); err != nil {
		log.Printf("update user failed: %v", err)
		jsonErr(w, 500, "could not update user")
		return
	}

	user, _ := db.GetUser(userID)
	jsonOK(w, user)
}

// DELETE /api/admin/users/{id}
// Delete user
func DeleteUserAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		jsonErr(w, 400, "invalid user id")
		return
	}

	if err := db.DeleteUser(userID); err != nil {
		log.Printf("delete user failed: %v", err)
		jsonErr(w, 500, "could not delete user")
		return
	}

	jsonOK(w, map[string]string{"ok": "true"})
}
