package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/middleware"
	"chorequest/internal/models"
)

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func randToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// POST /api/auth/login
func Login(w http.ResponseWriter, r *http.Request) {
	log.Printf("login attempt")
	var body struct {
		Pin string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Printf("login decode failed: %v", err)
		jsonErr(w, 400, "bad request")
		return
	}
	if !middleware.VerifyPin(body.Pin) {
		log.Printf("login failed: invalid pin")
		jsonErr(w, 401, "invalid pin")
		return
	}
	token := randToken()
	if token == "" {
		jsonErr(w, 500, "could not create session")
		return
	}
	log.Printf("login success token=%s", token[:8])
	middleware.CreateSession(token)
	http.SetCookie(w, &http.Cookie{
		Name:     "admin_token",
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
	})
	jsonOK(w, map[string]string{
		"token": token,
	})
}

// POST /api/auth/logout
func Logout(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-Admin-Token")
	if token == "" {
		if c, err := r.Cookie("admin_token"); err == nil {
			token = c.Value
		}
	}
	middleware.DeleteSession(token)
	http.SetCookie(w, &http.Cookie{Name: "admin_token", Value: "", Path: "/", MaxAge: -1})
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/site/login
func SiteLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Pin string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if !middleware.VerifySitePin(body.Pin) {
		jsonErr(w, 401, "invalid pin")
		return
	}
	token := randToken()
	if token == "" {
		jsonErr(w, 500, "could not create session")
		return
	}
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := middleware.CreateSiteSession(token, expiresAt); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "site_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   30 * 24 * 60 * 60,
	})
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/site/check
func SiteCheck(w http.ResponseWriter, r *http.Request) {
	token := ""
	if c, err := r.Cookie("site_token"); err == nil {
		token = c.Value
	}
	jsonOK(w, map[string]bool{"authorized": middleware.IsValidSiteSession(token)})
}

// POST /api/site/logout
func SiteLogout(w http.ResponseWriter, r *http.Request) {
	cookieToken := func(name string) string {
		if c, err := r.Cookie(name); err == nil {
			return c.Value
		}
		return ""
	}
	siteToken, userToken := cookieToken("site_token"), cookieToken("user_token")
	if siteToken != "" || userToken != "" {
		if err := db.DeleteAccessSessions(r.Context(), siteToken, userToken); err != nil {
			log.Printf("site logout failed: %v", err)
			jsonErr(w, 500, "could not sign out")
			return
		}
	}
	middleware.DeleteSession(cookieToken("admin_token"))
	middleware.DeleteSession(r.Header.Get("X-Admin-Token"))
	for _, name := range []string{"site_token", "user_token", "admin_token"} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Path:     "/",
			HttpOnly: name != "admin_token",
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/settings
func GetSettings(w http.ResponseWriter, r *http.Request) {
	keys := []string{"app_name", "theme", "family_message", "family_message_end_date", "hidden_tabs", "landing_page"}
	out := map[string]string{}
	for _, k := range keys {
		v, _ := db.GetSetting(k)
		out[k] = v
	}
	jsonOK(w, out)
}

// POST /api/admin/settings
func UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	allowed := map[string]bool{"app_name": true, "theme": true, "admin_pin": true, "site_pin": true, "family_message": true, "family_message_end_date": true, "hidden_tabs": true, "landing_page": true}
	for k, v := range body {
		if !allowed[k] {
			continue
		}
		if err := db.SetSetting(k, v); err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/kids
func GetKids(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,name,icon,color,points,created_at FROM kids ORDER BY name`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	kids := []models.Kid{}
	for rows.Next() {
		var k models.Kid
		rows.Scan(&k.ID, &k.Name, &k.Icon, &k.Color, &k.Points, &k.CreatedAt)
		kids = append(kids, k)
	}
	jsonOK(w, kids)
}

// POST /api/admin/kids
func CreateKid(w http.ResponseWriter, r *http.Request) {
	var k models.Kid
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	res, err := db.DB.Exec(`INSERT INTO kids (name,icon,color) VALUES (?,?,?)`, k.Name, k.Icon, k.Color)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	k.ID = int(id)
	jsonOK(w, k)
}

// PUT /api/admin/kids/{id}
func UpdateKid(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var k models.Kid
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	_, err := db.DB.Exec(`UPDATE kids SET name=?,icon=?,color=? WHERE id=?`, k.Name, k.Icon, k.Color, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	k.ID = id
	jsonOK(w, k)
}

// DELETE /api/admin/kids/{id}
func DeleteKid(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM kids WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/admin/kids/{id}/points
func AdjustPoints(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		Delta  int    `json:"delta"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if id <= 0 {
		jsonErr(w, 400, "invalid id")
		return
	}
	var kidExists int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM kids WHERE id=?`, id).Scan(&kidExists); err != nil || kidExists != 1 {
		jsonErr(w, 404, "kid not found")
		return
	}
	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE kids SET points = points + ? WHERE id=?`, body.Delta, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	_, err = tx.Exec(`INSERT INTO point_transactions (kid_id,delta,reason,source) VALUES (?,?,?,'admin')`, id, body.Delta, body.Reason)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	var points int
	db.DB.QueryRow(`SELECT points FROM kids WHERE id=?`, id).Scan(&points)
	jsonOK(w, map[string]int{"points": points})
}

// GET /api/admin/kids/{id}/transactions
func GetTransactions(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	rows, err := db.DB.Query(`SELECT id,kid_id,delta,reason,source,created_at FROM point_transactions WHERE kid_id=? ORDER BY created_at DESC LIMIT 50`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	txns := []models.PointTransaction{}
	for rows.Next() {
		var t models.PointTransaction
		rows.Scan(&t.ID, &t.KidID, &t.Delta, &t.Reason, &t.Source, &t.CreatedAt)
		txns = append(txns, t)
	}
	jsonOK(w, txns)
}
