package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/todos
func GetTodos(w http.ResponseWriter, r *http.Request) {
	db.ResetExpiredTodos()
	rows, err := db.DB.Query(`SELECT id,text,priority,checked,due_date,recurrence,recur_day,created_at FROM todos ORDER BY checked,priority,created_at`)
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
		rows.Scan(&t.ID, &t.Text, &t.Priority, &checked, &dueDate, &t.Recurrence, &recurDay, &t.CreatedAt)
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
	res, err := db.DB.Exec(`INSERT INTO todos (text,priority,due_date,recurrence,recur_day) VALUES (?,?,?,?,?)`,
		t.Text, t.Priority, t.DueDate, t.Recurrence, t.RecurDay)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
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
