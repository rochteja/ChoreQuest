package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/wheel/profiles
func GetWheelProfiles(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,name,options_json,colors_json,created_at FROM wheel_profiles ORDER BY name`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	profiles := []models.WheelProfile{}
	for rows.Next() {
		var p models.WheelProfile
		var optionsJSON, colorsJSON string
		rows.Scan(&p.ID, &p.Name, &optionsJSON, &colorsJSON, &p.CreatedAt)
		json.Unmarshal([]byte(optionsJSON), &p.Options)
		json.Unmarshal([]byte(colorsJSON), &p.Colors)
		profiles = append(profiles, p)
	}
	jsonOK(w, profiles)
}

// POST /api/wheel/profiles
func CreateWheelProfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string   `json:"name"`
		Options []string `json:"options"`
		Colors  []string `json:"colors"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	optionsJSON, _ := json.Marshal(body.Options)
	colorsJSON, _ := json.Marshal(body.Colors)
	res, err := db.DB.Exec(`INSERT INTO wheel_profiles (name,options_json,colors_json) VALUES (?,?,?)`, body.Name, string(optionsJSON), string(colorsJSON))
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	jsonOK(w, models.WheelProfile{ID: int(id), Name: body.Name, Options: body.Options, Colors: body.Colors})
}

// PUT /api/wheel/profiles/{id}
func UpdateWheelProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		Name    string   `json:"name"`
		Options []string `json:"options"`
		Colors  []string `json:"colors"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	optionsJSON, _ := json.Marshal(body.Options)
	colorsJSON, _ := json.Marshal(body.Colors)
	_, err := db.DB.Exec(`UPDATE wheel_profiles SET name=?,options_json=?,colors_json=? WHERE id=?`, body.Name, string(optionsJSON), string(colorsJSON), id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, models.WheelProfile{ID: id, Name: body.Name, Options: body.Options, Colors: body.Colors})
}

// DELETE /api/wheel/profiles/{id}
func DeleteWheelProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM wheel_profiles WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}
