package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/chores
func GetChores(w http.ResponseWriter, r *http.Request) {
	db.ResetExpiredChores()
	rows, err := db.DB.Query(`SELECT id,name,description,icon,color,points,recurrence,reset_day,reset_time,assignment,assigned_kid,active FROM chores ORDER BY name`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	chores := []models.Chore{}
	for rows.Next() {
		var c models.Chore
		var resetDay sql.NullInt64
		var assignedKid sql.NullInt64
		var active int
		rows.Scan(&c.ID, &c.Name, &c.Description, &c.Icon, &c.Color, &c.Points, &c.Recurrence, &resetDay, &c.ResetTime, &c.Assignment, &assignedKid, &active)
		if resetDay.Valid {
			v := int(resetDay.Int64)
			c.ResetDay = &v
		}
		if assignedKid.Valid {
			v := int(assignedKid.Int64)
			c.AssignedKid = &v
		}
		c.Active = active == 1
		chores = append(chores, c)
	}
	jsonOK(w, chores)
}

// GET /api/chores/status  — returns chore completions for today/this week
func GetChoreStatus(w http.ResponseWriter, r *http.Request) {
	db.ResetExpiredChores()
	rows, err := db.DB.Query(`SELECT id,chore_id,kid_id,completed_at,points_earned FROM chore_completions ORDER BY completed_at DESC`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	completions := []models.ChoreCompletion{}
	for rows.Next() {
		var c models.ChoreCompletion
		rows.Scan(&c.ID, &c.ChoreID, &c.KidID, &c.CompletedAt, &c.PointsEarned)
		completions = append(completions, c)
	}
	jsonOK(w, completions)
}

// POST /api/chores/{id}/complete
func CompleteChore(w http.ResponseWriter, r *http.Request) {
	choreID, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		KidID int `json:"kid_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if choreID <= 0 || body.KidID <= 0 {
		jsonErr(w, 400, "invalid id")
		return
	}

	// Load chore
	var chore models.Chore
	var resetDay sql.NullInt64
	var assignedKid sql.NullInt64
	var active int
	err := db.DB.QueryRow(`SELECT id,name,points,recurrence,reset_day,assignment,assigned_kid,active FROM chores WHERE id=?`, choreID).
		Scan(&chore.ID, &chore.Name, &chore.Points, &chore.Recurrence, &resetDay, &chore.Assignment, &assignedKid, &active)
	if err != nil {
		jsonErr(w, 404, "chore not found")
		return
	}
	chore.Active = active == 1
	if !chore.Active {
		jsonErr(w, 400, "chore is not active")
		return
	}
	if chore.Assignment == "single" {
		var assigned sql.NullInt64
		db.DB.QueryRow(`SELECT assigned_kid FROM chores WHERE id=?`, choreID).Scan(&assigned)
		if !assigned.Valid || int(assigned.Int64) != body.KidID {
			jsonErr(w, 400, "chore is assigned to another kid")
			return
		}
	}
	var kidExists int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM kids WHERE id=?`, body.KidID).Scan(&kidExists); err != nil || kidExists != 1 {
		jsonErr(w, 404, "kid not found")
		return
	}

	// Check if already completed by this kid (for individual or first-complete)
	var existing int
	db.DB.QueryRow(`SELECT COUNT(*) FROM chore_completions WHERE chore_id=? AND kid_id=?`, choreID, body.KidID).Scan(&existing)
	if existing > 0 {
		jsonErr(w, 400, "already completed")
		return
	}

	// For all_first: check if anyone completed it already
	if chore.Assignment == "all_first" {
		var anyCompleted int
		db.DB.QueryRow(`SELECT COUNT(*) FROM chore_completions WHERE chore_id=?`, choreID).Scan(&anyCompleted)
		if anyCompleted > 0 {
			jsonErr(w, 400, "already completed by another kid")
			return
		}
	}

	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	// Record completion
	_, err = tx.Exec(`INSERT INTO chore_completions (chore_id,kid_id,points_earned) VALUES (?,?,?)`, choreID, body.KidID, chore.Points)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	// Award points
	_, err = tx.Exec(`UPDATE kids SET points=points+? WHERE id=?`, chore.Points, body.KidID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	// Record transaction
	_, err = tx.Exec(`INSERT INTO point_transactions (kid_id,delta,reason,source) VALUES (?,?,?,'chore')`,
		body.KidID, chore.Points, "Completed: "+chore.Name)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	// For one-time chores: deactivate
	if chore.Recurrence == "onetime" {
		_, err = tx.Exec(`UPDATE chores SET active=0 WHERE id=?`, choreID)
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
	}

	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	var points int
	db.DB.QueryRow(`SELECT points FROM kids WHERE id=?`, body.KidID).Scan(&points)
	jsonOK(w, map[string]any{"ok": true, "points": points, "points_earned": chore.Points})
}

// POST /api/admin/chores
func CreateChore(w http.ResponseWriter, r *http.Request) {
	var c models.Chore
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if c.Name == "" || c.Points < 0 {
		jsonErr(w, 400, "name required and points must not be negative")
		return
	}
	res, err := db.DB.Exec(`INSERT INTO chores (name,description,icon,color,points,recurrence,reset_day,reset_time,assignment,assigned_kid,active)
		VALUES (?,?,?,?,?,?,?,?,?,?,1)`,
		c.Name, c.Description, c.Icon, c.Color, c.Points, c.Recurrence, c.ResetDay, c.ResetTime, c.Assignment, c.AssignedKid)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	c.ID = int(id)
	c.Active = true
	jsonOK(w, c)
}

// PUT /api/admin/chores/{id}
func UpdateChore(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var c models.Chore
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if c.Name == "" || c.Points < 0 {
		jsonErr(w, 400, "name required and points must not be negative")
		return
	}
	_, err := db.DB.Exec(`UPDATE chores SET name=?,description=?,icon=?,color=?,points=?,recurrence=?,reset_day=?,reset_time=?,assignment=?,assigned_kid=? WHERE id=?`,
		c.Name, c.Description, c.Icon, c.Color, c.Points, c.Recurrence, c.ResetDay, c.ResetTime, c.Assignment, c.AssignedKid, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	c.ID = id
	jsonOK(w, c)
}

// DELETE /api/admin/chores/{id}
func DeleteChore(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM chores WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/admin/chores/{id}/reset — reactivate a one-time chore
func ResetChore(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE chores SET active=1 WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	affected, err := res.RowsAffected()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	if affected == 0 {
		jsonErr(w, 404, "chore not found")
		return
	}
	if _, err := tx.Exec(`DELETE FROM chore_completions WHERE chore_id=?`, id); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/admin/dashboard
func GetDashboard(w http.ResponseWriter, r *http.Request) {
	db.ResetExpiredChores()

	type KidSummary struct {
		models.Kid
		TodayCompletions int `json:"today_completions"`
		PendingClaims    int `json:"pending_claims"`
	}

	rows, err := db.DB.Query(`
		SELECT id,name,icon,color,points
		FROM kids
		ORDER BY name
	`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	var kids []KidSummary

	for rows.Next() {
		var ks KidSummary

		rows.Scan(
			&ks.ID,
			&ks.Name,
			&ks.Icon,
			&ks.Color,
			&ks.Points,
		)

		kids = append(kids, ks)
	}

	rows.Close()

	today := time.Now().Format("2006-01-02")

	for i := range kids {
		db.DB.QueryRow(
			`SELECT COUNT(*)
			 FROM chore_completions
			 WHERE kid_id=?
			 AND date(completed_at)=?`,
			kids[i].ID,
			today,
		).Scan(&kids[i].TodayCompletions)

		db.DB.QueryRow(
			`SELECT COUNT(*)
			 FROM reward_claims
			 WHERE kid_id=?
			 AND status='pending'`,
			kids[i].ID,
		).Scan(&kids[i].PendingClaims)
	}

	var totalChores, activeChores, totalRewards, pendingClaims int

	db.DB.QueryRow(`SELECT COUNT(*) FROM chores`).Scan(&totalChores)
	db.DB.QueryRow(`SELECT COUNT(*) FROM chores WHERE active=1`).Scan(&activeChores)
	db.DB.QueryRow(`SELECT COUNT(*) FROM rewards WHERE active=1`).Scan(&totalRewards)
	db.DB.QueryRow(`SELECT COUNT(*) FROM reward_claims WHERE status='pending'`).Scan(&pendingClaims)

	jsonOK(w, map[string]any{
		"kids":           kids,
		"total_chores":   totalChores,
		"active_chores":  activeChores,
		"total_rewards":  totalRewards,
		"pending_claims": pendingClaims,
	})
}
