package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"chorequest/internal/db"
)

// Tables excluded from backup even though they exist in the schema.
var backupExcludeTables = map[string]bool{
	"site_sessions":      true, // ephemeral session tokens, not app data
	"push_config":        true,
	"push_subscriptions": true,
	"push_deliveries":    true,
}

func getBackupTables() ([]string, error) {
	rows, err := db.DB.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if backupExcludeTables[name] {
			continue
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

// GET /api/admin/backup
func BackupDatabase(w http.ResponseWriter, r *http.Request) {
	tables, err := getBackupTables()
	if err != nil {
		jsonErr(w, 500, "failed to read schema: "+err.Error())
		return
	}

	var sb strings.Builder
	sb.WriteString("-- ChoreQuest backup generated " + time.Now().Format(time.RFC3339) + "\n")
	sb.WriteString("PRAGMA foreign_keys=OFF;\n")
	sb.WriteString("BEGIN TRANSACTION;\n")

	for _, table := range tables {
		if err := dumpTable(&sb, table); err != nil {
			jsonErr(w, 500, "backup failed on "+table+": "+err.Error())
			return
		}
	}

	sb.WriteString("COMMIT;\n")
	sb.WriteString("PRAGMA foreign_keys=ON;\n")

	filename := "chorequest-backup-" + time.Now().Format("2006-01-02") + ".sql"
	w.Header().Set("Content-Type", "application/sql")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Write([]byte(sb.String()))
}

func dumpTable(sb *strings.Builder, table string) error {
	rows, err := db.DB.Query("SELECT * FROM " + table)
	if err != nil {
		return err
	}
	cols, err := rows.Columns()
	if err != nil {
		rows.Close()
		return err
	}

	var lines []string
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			rows.Close()
			return err
		}
		formatted := make([]string, len(cols))
		for i, v := range values {
			formatted[i] = sqlLiteral(v)
		}
		lines = append(lines, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);",
			table, strings.Join(cols, ","), strings.Join(formatted, ",")))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	sb.WriteString(fmt.Sprintf("\n-- %s (%d rows)\n", table, len(lines)))
	sb.WriteString(fmt.Sprintf("DELETE FROM %s;\n", table))
	for _, l := range lines {
		sb.WriteString(l)
		sb.WriteString("\n")
	}
	return nil
}

func sqlLiteral(v any) string {
	switch val := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return quoteSQL(string(val))
	case string:
		return quoteSQL(val)
	case int64:
		return fmt.Sprintf("%d", val)
	case float64:
		return fmt.Sprintf("%v", val)
	case bool:
		if val {
			return "1"
		}
		return "0"
	case time.Time:
		return quoteSQL(val.Format("2006-01-02 15:04:05"))
	default:
		return quoteSQL(fmt.Sprintf("%v", val))
	}
}

func quoteSQL(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
