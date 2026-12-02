package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"chorequest/internal/db"
)

// POST /api/admin/query
func RunQuery(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Sql string `json:"sql"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	query := strings.TrimSpace(body.Sql)
	if query == "" {
		jsonErr(w, 400, "empty query")
		return
	}

	firstWord := strings.ToUpper(strings.Fields(query)[0])
	isSelect := firstWord == "SELECT" || firstWord == "PRAGMA"

	if isSelect {
		rows, err := db.DB.Query(query)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}

		results := []map[string]any{}
		for rows.Next() {
			values := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range values {
				ptrs[i] = &values[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				jsonErr(w, 500, err.Error())
				return
			}
			row := map[string]any{}
			for i, col := range cols {
				v := values[i]
				if b, ok := v.([]byte); ok {
					row[col] = string(b)
				} else {
					row[col] = v
				}
			}
			results = append(results, row)
		}
		jsonOK(w, map[string]any{"columns": cols, "rows": results})
		return
	}

	res, err := db.DB.Exec(query)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	affected, _ := res.RowsAffected()
	jsonOK(w, map[string]any{"ok": true, "rows_affected": affected})
}
