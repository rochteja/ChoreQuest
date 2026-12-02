package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/rewards
func GetRewards(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,name,description,icon,color,cost,active FROM rewards ORDER BY cost`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	rewards := []models.Reward{}
	for rows.Next() {
		var rw models.Reward
		var active int
		rows.Scan(&rw.ID, &rw.Name, &rw.Description, &rw.Icon, &rw.Color, &rw.Cost, &active)
		rw.Active = active == 1
		rewards = append(rewards, rw)
	}
	jsonOK(w, rewards)
}

// POST /api/rewards/{id}/claim
func ClaimReward(w http.ResponseWriter, r *http.Request) {
	rewardID, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		KidID int `json:"kid_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if rewardID <= 0 || body.KidID <= 0 {
		jsonErr(w, 400, "invalid id")
		return
	}

	var cost int
	var active int
	var name string
	err := db.DB.QueryRow(`SELECT cost,active,name FROM rewards WHERE id=?`, rewardID).Scan(&cost, &active, &name)
	if err != nil || active == 0 {
		jsonErr(w, 404, "reward not found or inactive")
		return
	}

	var points int
	if err := db.DB.QueryRow(`SELECT points FROM kids WHERE id=?`, body.KidID).Scan(&points); err != nil {
		jsonErr(w, 404, "kid not found")
		return
	}
	if points < cost {
		jsonErr(w, 400, "insufficient points")
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	// Deduct points immediately
	_, err = tx.Exec(`UPDATE kids SET points=points-? WHERE id=?`, cost, body.KidID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	_, err = tx.Exec(`INSERT INTO point_transactions (kid_id,delta,reason,source) VALUES (?,?,?,'reward')`,
		body.KidID, -cost, "Claimed: "+name)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	res, err := tx.Exec(`INSERT INTO reward_claims (reward_id,kid_id,status) VALUES (?,?,'pending')`, rewardID, body.KidID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	claimID, _ := res.LastInsertId()
	var newPoints int
	db.DB.QueryRow(`SELECT points FROM kids WHERE id=?`, body.KidID).Scan(&newPoints)
	jsonOK(w, map[string]any{"claim_id": claimID, "points": newPoints})
}

// GET /api/admin/claims
func GetClaims(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")
	query := `SELECT rc.id,rc.reward_id,rc.kid_id,rc.status,rc.claimed_at,rc.reviewed_at,rc.note,
		rw.name,rw.icon,rw.color,rw.cost,k.name
		FROM reward_claims rc
		JOIN rewards rw ON rw.id=rc.reward_id
		JOIN kids k ON k.id=rc.kid_id`
	args := []any{}
	if statusFilter != "" {
		query += ` WHERE rc.status=?`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY rc.claimed_at DESC`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	claims := []models.RewardClaim{}
	for rows.Next() {
		var c models.RewardClaim
		var reviewedAt sql.NullTime
		rows.Scan(&c.ID, &c.RewardID, &c.KidID, &c.Status, &c.ClaimedAt, &reviewedAt, &c.Note,
			&c.RewardName, &c.RewardIcon, &c.RewardColor, &c.RewardCost, &c.KidName)
		if reviewedAt.Valid {
			c.ReviewedAt = &reviewedAt.Time
		}
		claims = append(claims, c)
	}
	jsonOK(w, claims)
}

// POST /api/admin/claims/{id}/review
func ReviewClaim(w http.ResponseWriter, r *http.Request) {
	claimID, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		Action string `json:"action"` // approve or deny
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if body.Action != "approve" && body.Action != "deny" {
		jsonErr(w, 400, "action must be approve or deny")
		return
	}

	// Get claim info
	var claim models.RewardClaim
	err := db.DB.QueryRow(`SELECT rc.id,rc.kid_id,rc.status,rw.cost,rw.name FROM reward_claims rc JOIN rewards rw ON rw.id=rc.reward_id WHERE rc.id=?`, claimID).
		Scan(&claim.ID, &claim.KidID, &claim.Status, &claim.RewardCost, &claim.RewardName)
	if err != nil {
		jsonErr(w, 404, "claim not found")
		return
	}
	if claim.Status != "pending" {
		jsonErr(w, 400, "claim already reviewed")
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()

	status := "approved"
	if body.Action == "deny" {
		status = "denied"
		// Refund points
		_, err = tx.Exec(`UPDATE kids SET points=points+? WHERE id=?`, claim.RewardCost, claim.KidID)
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		_, err = tx.Exec(`INSERT INTO point_transactions (kid_id,delta,reason,source) VALUES (?,?,?,'refund')`,
			claim.KidID, claim.RewardCost, "Refund: "+claim.RewardName)
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
	}

	now := time.Now()
	_, err = tx.Exec(`UPDATE reward_claims SET status=?,reviewed_at=?,note=? WHERE id=?`, status, now, body.Note, claimID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}

	jsonOK(w, map[string]string{"ok": "true", "status": status})
}

// POST /api/admin/rewards
func CreateReward(w http.ResponseWriter, r *http.Request) {
	var rw models.Reward
	if err := json.NewDecoder(r.Body).Decode(&rw); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if rw.Name == "" || rw.Cost < 0 {
		jsonErr(w, 400, "name required and cost must not be negative")
		return
	}
	res, err := db.DB.Exec(`INSERT INTO rewards (name,description,icon,color,cost,active) VALUES (?,?,?,?,?,1)`,
		rw.Name, rw.Description, rw.Icon, rw.Color, rw.Cost)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	rw.ID = int(id)
	rw.Active = true
	jsonOK(w, rw)
}

// PUT /api/admin/rewards/{id}
func UpdateReward(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var rw models.Reward
	if err := json.NewDecoder(r.Body).Decode(&rw); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if rw.Name == "" || rw.Cost < 0 {
		jsonErr(w, 400, "name required and cost must not be negative")
		return
	}
	var active int
	if rw.Active {
		active = 1
	}
	_, err := db.DB.Exec(`UPDATE rewards SET name=?,description=?,icon=?,color=?,cost=?,active=? WHERE id=?`,
		rw.Name, rw.Description, rw.Icon, rw.Color, rw.Cost, active, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	rw.ID = id
	jsonOK(w, rw)
}

// DELETE /api/admin/rewards/{id}
func DeleteReward(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM rewards WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// --- Shopping ---

// GET /api/shopping/lists
func GetShoppingLists(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,name,icon,color FROM shopping_lists ORDER BY name`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	lists := []models.ShoppingList{}
	for rows.Next() {
		var sl models.ShoppingList
		rows.Scan(&sl.ID, &sl.Name, &sl.Icon, &sl.Color)
		lists = append(lists, sl)
	}
	jsonOK(w, lists)
}

// POST /api/admin/shopping/lists
func CreateShoppingList(w http.ResponseWriter, r *http.Request) {
	var sl models.ShoppingList
	if err := json.NewDecoder(r.Body).Decode(&sl); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	res, err := db.DB.Exec(`INSERT INTO shopping_lists (name,icon,color) VALUES (?,?,?)`, sl.Name, sl.Icon, sl.Color)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	sl.ID = int(id)
	jsonOK(w, sl)
}

// PUT /api/admin/shopping/lists/{id}
func UpdateShoppingList(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var sl models.ShoppingList
	if err := json.NewDecoder(r.Body).Decode(&sl); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	_, err := db.DB.Exec(`UPDATE shopping_lists SET name=?,icon=?,color=? WHERE id=?`, sl.Name, sl.Icon, sl.Color, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	sl.ID = id
	jsonOK(w, sl)
}

// DELETE /api/admin/shopping/lists/{id}
func DeleteShoppingList(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM shopping_lists WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/shopping/lists/{id}/items
func GetShoppingItems(w http.ResponseWriter, r *http.Request) {
	listID, _ := strconv.Atoi(r.PathValue("id"))
	rows, err := db.DB.Query(`SELECT id,list_id,name,category,quantity,checked,created_by_user_id,created_by_name FROM shopping_items WHERE list_id=? ORDER BY category,name`, listID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	items := []models.ShoppingItem{}
	defer rows.Close()
	for rows.Next() {
		var si models.ShoppingItem
		var checked int
		if err := rows.Scan(&si.ID, &si.ListID, &si.Name, &si.Category, &si.Quantity, &checked, &si.CreatedByUserID, &si.CreatedByName); err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		si.Checked = checked == 1
		items = append(items, si)
	}
	if err := rows.Err(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	rows.Close()

	catRows, err := db.DB.Query(`SELECT id,list_id,name,color,sort FROM shopping_categories WHERE list_id=? ORDER BY sort,name`, listID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	cats := []models.ShoppingCategory{}
	for catRows.Next() {
		var sc models.ShoppingCategory
		catRows.Scan(&sc.ID, &sc.ListID, &sc.Name, &sc.Color, &sc.Sort)
		cats = append(cats, sc)
	}
	catRows.Close()

	jsonOK(w, map[string]any{"items": items, "categories": cats})
}

// POST /api/shopping/lists/{id}/items
func AddShoppingItem(w http.ResponseWriter, r *http.Request) {
	listID, _ := strconv.Atoi(r.PathValue("id"))
	var si models.ShoppingItem
	if err := json.NewDecoder(r.Body).Decode(&si); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	si.ListID = listID
	author, ok := creationAuthor(w, r)
	if !ok {
		return
	}
	si.ItemCreator = author
	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO shopping_items (list_id,name,category,quantity,created_by_user_id,created_by_name) VALUES (?,?,?,?,?,?)`,
		listID, si.Name, si.Category, si.Quantity, si.CreatedByUserID, si.CreatedByName)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	var listName string
	if err := tx.QueryRow(`SELECT name FROM shopping_lists WHERE id=?`, listID).Scan(&listName); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	message := pushMessage{
		key: fmt.Sprintf("shopping:%d", id), kind: "shopping", entityID: int(id),
		title: "Shopping list updated", body: addedItemPushBody(si.CreatedByName, si.Name, listName), page: "shopping",
	}
	if err := enqueuePush(tx, message, r.Header.Get("X-Push-Device"), time.Now()); err != nil {
		log.Printf("queue shopping notification: %v", err)
		jsonErr(w, 500, "could not queue shopping notification")
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	si.ID = int(id)
	jsonOK(w, si)
}

// PUT /api/shopping/items/{id}
func UpdateShoppingItem(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var si models.ShoppingItem
	if err := json.NewDecoder(r.Body).Decode(&si); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	var checked int
	if si.Checked {
		checked = 1
	}
	_, err := db.DB.Exec(`UPDATE shopping_items SET name=?,category=?,quantity=?,checked=? WHERE id=?`,
		si.Name, si.Category, si.Quantity, checked, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	si.ID = id
	si.ItemCreator = models.ItemCreator{}
	jsonOK(w, si)
}

// DELETE /api/shopping/items/{id}
func DeleteShoppingItem(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM shopping_items WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/shopping/lists/{id}/clear-checked
func ClearCheckedItems(w http.ResponseWriter, r *http.Request) {
	listID, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM shopping_items WHERE list_id=? AND checked=1`, listID)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/admin/shopping/lists/{id}/categories
func CreateShoppingCategory(w http.ResponseWriter, r *http.Request) {
	listID, _ := strconv.Atoi(r.PathValue("id"))
	var sc models.ShoppingCategory
	if err := json.NewDecoder(r.Body).Decode(&sc); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	sc.ListID = listID
	res, err := db.DB.Exec(`INSERT INTO shopping_categories (list_id,name,color,sort) VALUES (?,?,?,?)`,
		listID, sc.Name, sc.Color, sc.Sort)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	sc.ID = int(id)
	jsonOK(w, sc)
}

// DELETE /api/admin/shopping/categories/{id}
func DeleteShoppingCategory(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	db.DB.Exec(`UPDATE shopping_items SET category='' WHERE category=(SELECT name FROM shopping_categories WHERE id=?)`, id)
	_, err := db.DB.Exec(`DELETE FROM shopping_categories WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}
