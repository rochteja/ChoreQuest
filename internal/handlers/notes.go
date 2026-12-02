package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/notes
func GetNotes(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,title,content,folder,tags,created_at,updated_at FROM notes ORDER BY updated_at DESC`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	notes := []models.Note{}
	for rows.Next() {
		var n models.Note
		rows.Scan(&n.ID, &n.Title, &n.Content, &n.Folder, &n.Tags, &n.CreatedAt, &n.UpdatedAt)
		notes = append(notes, n)
	}
	jsonOK(w, notes)
}

// POST /api/notes
func AddNote(w http.ResponseWriter, r *http.Request) {
	var n models.Note
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if n.Title == "" {
		n.Title = "Untitled"
	}
	res, err := db.DB.Exec(`INSERT INTO notes (title,content,folder,tags) VALUES (?,?,?,?)`,
		n.Title, n.Content, n.Folder, n.Tags)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	n.ID = int(id)
	jsonOK(w, n)
}

// PUT /api/notes/{id}
func UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var n models.Note
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if n.Title == "" {
		n.Title = "Untitled"
	}
	_, err := db.DB.Exec(`UPDATE notes SET title=?,content=?,folder=?,tags=?,updated_at=? WHERE id=?`,
		n.Title, n.Content, n.Folder, n.Tags, time.Now(), id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	n.ID = id
	jsonOK(w, n)
}

// DELETE /api/notes/{id}
func DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM notes WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}
