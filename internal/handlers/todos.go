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

// GET /api/todos
func GetTodos(w http.ResponseWriter, r *http.Request) {
	db.ResetExpiredTodos()
	rows, err := db.DB.Query(`SELECT id,text,priority,checked,due_date,recurrence,recur_day,created_at,created_by_user_id,created_by_name FROM todos ORDER BY checked,priority,created_at`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	todos := []models.Todo{}
	for rows.Next() {
		var t models.Todo
		var checked int
		var dueDate sql.NullString
		var recurDay sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Text, &t.Priority, &checked, &dueDate, &t.Recurrence, &recurDay, &t.CreatedAt, &t.CreatedByUserID, &t.CreatedByName); err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		t.Checked = checked == 1
		if dueDate.Valid {
			t.DueDate = &dueDate.String
		}
		if recurDay.Valid {
			v := int(recurDay.Int64)
			t.RecurDay = &v
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, todos)
}

// POST /api/todos
func AddTodo(w http.ResponseWriter, r *http.Request) {
	var t models.Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if t.Priority == 0 {
		t.Priority = 3
	}
	if t.Recurrence == "" {
		t.Recurrence = "none"
	}
	author, ok := creationAuthor(w, r)
	if !ok {
		return
	}
	t.ItemCreator = author
	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO todos (text,priority,due_date,recurrence,recur_day,created_by_user_id,created_by_name) VALUES (?,?,?,?,?,?,?)`,
		t.Text, t.Priority, t.DueDate, t.Recurrence, t.RecurDay, t.CreatedByUserID, t.CreatedByName)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	message := pushMessage{
		key: fmt.Sprintf("todo-added:%d", id), kind: "todo_added", entityID: int(id),
		title: "New to-do", body: addedItemPushBody(t.CreatedByName, t.Text, "To-Do"), page: "todo",
	}
	if err := enqueuePush(tx, message, r.Header.Get("X-Push-Device"), time.Now()); err != nil {
		log.Printf("queue to-do notification: %v", err)
		jsonErr(w, 500, "could not queue to-do notification")
		return
	}
	if err := tx.Commit(); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	t.ID = int(id)
	jsonOK(w, t)
}

// PUT /api/todos/{id}
func UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var t models.Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if t.Priority == 0 {
		t.Priority = 3
	}
	if t.Recurrence == "" {
		t.Recurrence = "none"
	}
	var checked int
	if t.Checked {
		checked = 1
	}
	_, err := db.DB.Exec(`UPDATE todos SET text=?,priority=?,checked=?,due_date=?,recurrence=?,recur_day=? WHERE id=?`,
		t.Text, t.Priority, checked, t.DueDate, t.Recurrence, t.RecurDay, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	t.ID = id
	t.ItemCreator = models.ItemCreator{}
	jsonOK(w, t)
}

// DELETE /api/todos/{id}
func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM todos WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// POST /api/todos/clear-checked
func ClearCheckedTodos(w http.ResponseWriter, r *http.Request) {
	_, err := db.DB.Exec(`DELETE FROM todos WHERE checked=1`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}
