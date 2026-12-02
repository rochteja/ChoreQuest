package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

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
