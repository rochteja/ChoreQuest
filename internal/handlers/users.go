package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/middleware"
	"chorequest/internal/models"
)

func isFourDigitPIN(pin string) bool {
	return len(pin) == 4 && strings.Trim(pin, "0123456789") == ""
}

func readAccessPINs(w http.ResponseWriter) (site, admin string, ok bool) {
	for _, setting := range []struct {
		key string
		dst *string
	}{{"site_pin", &site}, {"admin_pin", &admin}} {
		value, err := db.GetSetting(setting.key)
		if err != nil {
			log.Printf("read %s setting: %v", setting.key, err)
			jsonErr(w, 500, "could not verify PIN")
			return "", "", false
		}
		*setting.dst = value
	}
	return site, admin, true
}

// POST /api/login
// UnifiedLogin accepts the configured site PIN, admin PIN, or an individual user PIN.
func UnifiedLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Pin string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Printf("login decode failed: %v", err)
		jsonErr(w, 400, "bad request")
		return
	}

	if !isFourDigitPIN(body.Pin) {
		jsonErr(w, 400, "PIN must be four digits")
		return
	}

	sitePIN, adminPIN, ok := readAccessPINs(w)
	if !ok {
		return
	}
	loginType := "guest"
	var user *models.User
	if body.Pin == adminPIN {
		loginType = "admin"
	} else if body.Pin != sitePIN {
		var err error
		user, err = db.GetUserByPin(body.Pin)
		if errors.Is(err, sql.ErrNoRows) {
			jsonErr(w, 401, "invalid pin")
			return
		}
		if err != nil {
			log.Printf("user PIN lookup failed: %v", err)
			jsonErr(w, 500, "could not verify PIN")
			return
		}
		loginType = "user"
	}

	siteToken := randToken()
	if siteToken == "" {
		jsonErr(w, 500, "could not create session")
		return
	}
	var identityToken string
	if loginType != "guest" {
		identityToken = randToken()
		if identityToken == "" {
			jsonErr(w, 500, "could not create session")
			return
		}
	}
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := middleware.CreateSiteSession(siteToken, expiresAt); err != nil {
		log.Printf("site session create failed: %v", err)
		jsonErr(w, 500, "could not create session")
		return
	}

	response := map[string]interface{}{
		"site_token": siteToken,
		"type":       loginType,
	}

	if user != nil {
		if err := db.CreateUserSession(identityToken, user.ID, expiresAt); err != nil {
			middleware.DeleteSiteSession(siteToken)
			log.Printf("user session create failed: %v", err)
			jsonErr(w, 500, "could not create session")
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "user_token",
			Value:    identityToken,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Expires:  expiresAt,
			MaxAge:   30 * 24 * 60 * 60,
		})

		response["user_token"] = identityToken
		response["user"] = user
	} else {
		http.SetCookie(w, &http.Cookie{Name: "user_token", Path: "/", HttpOnly: true, MaxAge: -1})
	}
	if loginType == "admin" {
		middleware.CreateSession(identityToken)
		http.SetCookie(w, &http.Cookie{Name: "admin_token", Value: identityToken, Path: "/", SameSite: http.SameSiteLaxMode})
		response["admin_token"] = identityToken
	} else {
		http.SetCookie(w, &http.Cookie{Name: "admin_token", Path: "/", MaxAge: -1})
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "site_token",
		Value:    siteToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   30 * 24 * 60 * 60,
	})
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

func requestUser(r *http.Request) (*models.User, error) {
	token := r.Header.Get("X-User-Token")
	if token == "" {
		if c, err := r.Cookie("user_token"); err == nil {
			token = c.Value
		}
	}

	if token == "" {
		return nil, nil
	}

	userID, err := middleware.GetUserIDFromToken(token)
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, db.ErrUserSessionExpired) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return db.GetUser(userID)
}

func creationAuthor(w http.ResponseWriter, r *http.Request) (models.ItemCreator, bool) {
	user, err := requestUser(r)
	if err != nil {
		log.Printf("resolve item creator: %v", err)
		jsonErr(w, 500, "could not identify item creator")
		return models.ItemCreator{}, false
	}
	if user == nil {
		return models.ItemCreator{}, true
	}
	return models.ItemCreator{CreatedByUserID: &user.ID, CreatedByName: user.Name}, true
}

// GET /api/users/check
// Check current user session
func UserCheck(w http.ResponseWriter, r *http.Request) {
	user, err := requestUser(r)
	if err != nil {
		log.Printf("check current user: %v", err)
		jsonErr(w, 500, "could not fetch user")
		return
	}
	if user == nil {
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

func validateUserPIN(w http.ResponseWriter, pin string) bool {
	if !isFourDigitPIN(pin) {
		jsonErr(w, 400, "PIN must be four digits")
		return false
	}
	sitePIN, adminPIN, ok := readAccessPINs(w)
	if !ok {
		return false
	}
	if pin == sitePIN || pin == adminPIN {
		jsonErr(w, 400, "Choose a PIN other than the site or admin PIN")
		return false
	}
	return true
}

func userWriteError(w http.ResponseWriter, err error) {
	if errors.Is(err, db.ErrUserPINInUse) {
		jsonErr(w, 409, "That PIN is already in use")
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		jsonErr(w, 404, "User not found")
		return
	}
	log.Printf("save user failed: %v", err)
	jsonErr(w, 500, "could not save user")
}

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

	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		jsonErr(w, 400, "name is required")
		return
	}
	if !validateUserPIN(w, body.Pin) {
		return
	}

	userID, err := db.CreateUser(body.Name, body.Pin, body.Icon, body.Color)
	if err != nil {
		userWriteError(w, err)
		return
	}

	writeSavedUser(w, userID)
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
		Name  string  `json:"name"`
		Pin   *string `json:"pin"`
		Icon  *string `json:"icon"`
		Color *string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}

	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		jsonErr(w, 400, "name is required")
		return
	}
	if body.Pin != nil && !validateUserPIN(w, *body.Pin) {
		return
	}
	if err := db.UpdateUser(userID, body.Name, body.Pin, body.Icon, body.Color); err != nil {
		userWriteError(w, err)
		return
	}

	writeSavedUser(w, userID)
}

func writeSavedUser(w http.ResponseWriter, userID int) {
	user, err := db.GetUser(userID)
	if err != nil {
		log.Printf("fetch saved user failed: %v", err)
		jsonErr(w, 500, "could not fetch saved user")
		return
	}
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
