package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"chorequest/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(path string) error {
	var err error
	DB, err = sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	DB.SetMaxOpenConns(1)
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	return migrate()
}

func migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS kids (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	icon       TEXT NOT NULL DEFAULT 'star',
	color      TEXT NOT NULL DEFAULT '#6366f1',
	points     INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS chores (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	name          TEXT NOT NULL,
	description   TEXT NOT NULL DEFAULT '',
	icon          TEXT NOT NULL DEFAULT 'check-circle',
	color         TEXT NOT NULL DEFAULT '#10b981',
	points        INTEGER NOT NULL DEFAULT 10,
	recurrence    TEXT NOT NULL DEFAULT 'daily',
	reset_day     INTEGER,
	reset_time    TEXT NOT NULL DEFAULT '00:00',
	assignment    TEXT NOT NULL DEFAULT 'all_individual',
	assigned_kid  INTEGER,
	active        INTEGER NOT NULL DEFAULT 1,
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(assigned_kid) REFERENCES kids(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS chore_completions (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	chore_id     INTEGER NOT NULL,
	kid_id       INTEGER NOT NULL,
	completed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	points_earned INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY(chore_id) REFERENCES chores(id) ON DELETE CASCADE,
	FOREIGN KEY(kid_id) REFERENCES kids(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS rewards (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	icon        TEXT NOT NULL DEFAULT 'gift',
	color       TEXT NOT NULL DEFAULT '#f59e0b',
	cost        INTEGER NOT NULL DEFAULT 50,
	active      INTEGER NOT NULL DEFAULT 1,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS reward_claims (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	reward_id   INTEGER NOT NULL,
	kid_id      INTEGER NOT NULL,
	status      TEXT NOT NULL DEFAULT 'pending',
	claimed_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	reviewed_at DATETIME,
	note        TEXT NOT NULL DEFAULT '',
	FOREIGN KEY(reward_id) REFERENCES rewards(id) ON DELETE CASCADE,
	FOREIGN KEY(kid_id) REFERENCES kids(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS point_transactions (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	kid_id       INTEGER NOT NULL,
	delta        INTEGER NOT NULL,
	reason       TEXT NOT NULL,
	source       TEXT NOT NULL DEFAULT 'admin',
	created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(kid_id) REFERENCES kids(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS shopping_lists (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	icon       TEXT NOT NULL DEFAULT 'shopping-cart',
	color      TEXT NOT NULL DEFAULT '#3b82f6',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS shopping_items (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	list_id          INTEGER NOT NULL,
	name             TEXT NOT NULL,
	category         TEXT NOT NULL DEFAULT '',
	quantity         TEXT NOT NULL DEFAULT '1',
	checked          INTEGER NOT NULL DEFAULT 0,
	created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(list_id) REFERENCES shopping_lists(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS shopping_categories (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	list_id INTEGER NOT NULL,
	name    TEXT NOT NULL,
	color   TEXT NOT NULL DEFAULT '#6366f1',
	sort    INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY(list_id) REFERENCES shopping_lists(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS todos (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	text       TEXT NOT NULL,
	priority   INTEGER NOT NULL DEFAULT 3,
	checked    INTEGER NOT NULL DEFAULT 0,
	due_date   TEXT,
	recurrence TEXT NOT NULL DEFAULT 'none',
	recur_day  INTEGER,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS events (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	title          TEXT NOT NULL,
	description    TEXT NOT NULL DEFAULT '',
	icon           TEXT NOT NULL DEFAULT '📅',
	color          TEXT NOT NULL DEFAULT '#6366f1',
	event_date     TEXT NOT NULL,
	end_date       TEXT,
	start_time     TEXT,
	end_time       TEXT,
	all_day        INTEGER NOT NULL DEFAULT 1,
	recurrence     TEXT NOT NULL DEFAULT 'none',
	recur_day      INTEGER,
	recur_interval INTEGER NOT NULL DEFAULT 1,
	recur_end_date TEXT,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS event_kids (
	event_id INTEGER NOT NULL,
	kid_id   INTEGER NOT NULL,
	PRIMARY KEY (event_id, kid_id),
	FOREIGN KEY(event_id) REFERENCES events(id) ON DELETE CASCADE,
	FOREIGN KEY(kid_id) REFERENCES kids(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS wheel_profiles (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	name         TEXT NOT NULL,
	options_json TEXT NOT NULL DEFAULT '[]',
	colors_json  TEXT NOT NULL DEFAULT '[]',
	created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS site_sessions (
	token      TEXT PRIMARY KEY,
	expires_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS push_config (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	private_key TEXT NOT NULL,
	public_key TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS push_subscriptions (
	device_id TEXT PRIMARY KEY,
	endpoint TEXT NOT NULL UNIQUE,
	auth TEXT NOT NULL,
	p256dh TEXT NOT NULL,
	subject TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS push_deliveries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	device_id TEXT NOT NULL,
	notification_key TEXT NOT NULL,
	kind TEXT NOT NULL,
	entity_id INTEGER NOT NULL,
	occurrence TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	body TEXT NOT NULL,
	page TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	attempt_after INTEGER NOT NULL DEFAULT 0,
	sent_at INTEGER,
	UNIQUE(device_id, notification_key),
	FOREIGN KEY(device_id) REFERENCES push_subscriptions(device_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS notes (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	title      TEXT NOT NULL DEFAULT 'Untitled',
	content    TEXT NOT NULL DEFAULT '',
	folder     TEXT NOT NULL DEFAULT '',
	tags       TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL UNIQUE,
	pin        TEXT NOT NULL,
	icon       TEXT NOT NULL DEFAULT 'user',
	color      TEXT NOT NULL DEFAULT '#3b82f6',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL,
	expires_at DATETIME NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);

INSERT OR IGNORE INTO settings (key, value) VALUES ('admin_pin', '1234');
INSERT OR IGNORE INTO settings (key, value) VALUES ('site_pin', '0000');
INSERT OR IGNORE INTO settings (key, value) VALUES ('app_name', 'ChoreQuest');
INSERT OR IGNORE INTO settings (key, value) VALUES ('theme', 'light');
`
	if _, err := DB.Exec(schema); err != nil {
		return err
	}

	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"shopping_items", "todos"} {
		for _, column := range []struct{ name, definition string }{
			{"created_by_user_id", "INTEGER"},
			{"created_by_name", "TEXT NOT NULL DEFAULT ''"},
		} {
			var exists bool
			if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM pragma_table_info(?) WHERE name = ?)`, table, column.name).Scan(&exists); err != nil {
				return fmt.Errorf("check %s.%s: %w", table, column.name, err)
			}
			if !exists {
				if _, err := tx.Exec("ALTER TABLE " + table + " ADD COLUMN " + column.name + " " + column.definition); err != nil {
					return fmt.Errorf("add %s.%s: %w", table, column.name, err)
				}
			}
		}
	}
	return tx.Commit()
}

// GetSetting returns a setting value.
func GetSetting(key string) (string, error) {
	var val string
	err := DB.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	return val, err
}

// SetSetting upserts a setting.
func SetSetting(key, value string) error {
	_, err := DB.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// ResetExpiredTodos resets recurring todos that were checked off before their due date passed.
func ResetExpiredTodos() {
	today := time.Now().Format("2006-01-02")

	rows, err := DB.Query(`SELECT id, recurrence, recur_day, due_date FROM todos WHERE checked=1 AND recurrence != 'none' AND due_date IS NOT NULL AND due_date < ?`, today)
	if err != nil {
		log.Printf("query recurring todos: %v", err)
		return
	}
	type recurTodo struct {
		id         int
		recurrence string
		recurDay   sql.NullInt64
		dueDate    string
	}
	var todos []recurTodo
	for rows.Next() {
		var t recurTodo
		if err := rows.Scan(&t.id, &t.recurrence, &t.recurDay, &t.dueDate); err != nil {
			continue
		}
		todos = append(todos, t)
	}
	rows.Close()

	now := time.Now()
	for _, t := range todos {
		var newDue string
		switch t.recurrence {
		case "daily":
			newDue = today
		case "weekly":
			if t.recurDay.Valid {
				target := int(t.recurDay.Int64)
				weekday := int(now.Weekday())
				daysAhead := (target - weekday + 7) % 7
				newDue = now.AddDate(0, 0, daysAhead).Format("2006-01-02")
			} else {
				newDue = today
			}
		case "monthly":
			oldDue, err := time.Parse("2006-01-02", t.dueDate)
			if err != nil {
				newDue = today
				break
			}
			nextDue := oldDue.AddDate(0, 1, 0)
			for nextDue.Format("2006-01-02") < today {
				nextDue = nextDue.AddDate(0, 1, 0)
			}
			newDue = nextDue.Format("2006-01-02")
		default:
			newDue = today
		}
		_, err := DB.Exec(`UPDATE todos SET checked=0, due_date=? WHERE id=?`, newDue, t.id)
		if err != nil {
			log.Printf("reset todo %d: %v", t.id, err)
		}
	}
}

// ResetExpiredChores resets daily/weekly chores that have passed their reset window.
func ResetExpiredChores() {
	now := time.Now()

	// Daily chores: reset at their configured reset_time
	rows, err := DB.Query(`SELECT id, reset_time FROM chores WHERE recurrence='daily'`)
	if err != nil {
		log.Printf("query daily chores: %v", err)
		return
	}
	var dailyChores []struct {
		id        int
		resetTime string
	}
	for rows.Next() {
		var id int
		var resetTime string
		if err := rows.Scan(&id, &resetTime); err != nil {
			continue
		}
		dailyChores = append(dailyChores, struct {
			id        int
			resetTime string
		}{id, resetTime})
	}
	rows.Close()

	for _, c := range dailyChores {
		hour, min := 0, 0
		fmt.Sscanf(c.resetTime, "%d:%d", &hour, &min)
		resetMoment := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, now.Location())
		if now.Before(resetMoment) {
			// Reset moment hasn't passed today yet — use yesterday's
			resetMoment = resetMoment.AddDate(0, 0, -1)
		}
		_, err = DB.Exec(`DELETE FROM chore_completions WHERE chore_id=? AND completed_at < ?`, c.id, resetMoment)
		if err != nil {
			log.Printf("reset daily chore %d: %v", c.id, err)
		}
	}

	// Weekly chores: delete completions older than the most recent occurrence of reset_day at reset_time
	weeklyRows, err := DB.Query(`SELECT id, reset_day, reset_time FROM chores WHERE recurrence='weekly' AND reset_day IS NOT NULL`)
	if err != nil {
		log.Printf("query weekly chores: %v", err)
		return
	}
	var weeklyChores []struct {
		id        int
		resetDay  int
		resetTime string
	}
	for weeklyRows.Next() {
		var id, resetDay int
		var resetTime string
		if err := weeklyRows.Scan(&id, &resetDay, &resetTime); err != nil {
			continue
		}
		weeklyChores = append(weeklyChores, struct {
			id        int
			resetDay  int
			resetTime string
		}{id, resetDay, resetTime})
	}
	weeklyRows.Close()

	for _, c := range weeklyChores {
		hour, min := 0, 0
		fmt.Sscanf(c.resetTime, "%d:%d", &hour, &min)
		weekday := int(now.Weekday())
		daysAgo := (weekday - c.resetDay + 7) % 7
		resetMoment := time.Date(now.Year(), now.Month(), now.Day()-daysAgo, hour, min, 0, 0, now.Location())
		if now.Before(resetMoment) {
			resetMoment = resetMoment.AddDate(0, 0, -7)
		}
		_, err = DB.Exec(`DELETE FROM chore_completions WHERE chore_id=? AND completed_at < ?`, c.id, resetMoment)
		if err != nil {
			log.Printf("reset weekly chore %d: %v", c.id, err)
		}
	}
}

// User Management Functions

var ErrUserPINInUse = errors.New("user PIN already in use")
var ErrUserSessionExpired = errors.New("user session expired")

// CreateUser creates a new user
func CreateUser(name, pin, icon, color string) (int, error) {
	result, err := DB.Exec(
		`INSERT INTO users (name, pin, icon, color)
		 SELECT ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM users WHERE pin = ?)`,
		name, pin, icon, color, pin,
	)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil {
		return 0, err
	} else if n == 0 {
		return 0, ErrUserPINInUse
	}
	id, err := result.LastInsertId()
	return int(id), err
}

// GetUser retrieves a user by ID
func GetUser(id int) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, name, pin, icon, color, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Name, &user.Pin, &user.Icon, &user.Color, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

// GetUserByName retrieves a user by name
func GetUserByName(name string) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, name, pin, icon, color, created_at FROM users WHERE name = ?`,
		name,
	).Scan(&user.ID, &user.Name, &user.Pin, &user.Icon, &user.Color, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get user by name: %w", err)
	}
	return user, nil
}

// ListUsers retrieves all users
func ListUsers() ([]models.User, error) {
	rows, err := DB.Query(
		`SELECT id, name, pin, icon, color, created_at FROM users ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Pin, &user.Icon, &user.Color, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// UpdateUser preserves optional fields that are not supplied.
func UpdateUser(id int, name string, pin, icon, color *string) error {
	result, err := DB.Exec(
		`UPDATE users SET name = ?, pin = COALESCE(?, pin), icon = COALESCE(?, icon), color = COALESCE(?, color)
		 WHERE id = ? AND NOT EXISTS (SELECT 1 FROM users WHERE pin = ? AND id != ?)`,
		name, pin, icon, color, id, pin, id,
	)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		var exists bool
		if err := DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = ?)`, id).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrUserPINInUse
		}
		return sql.ErrNoRows
	}
	return nil
}

// DeleteUser deletes a user
func DeleteUser(id int) error {
	_, err := DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

// VerifyUserPin verifies a user's PIN
func VerifyUserPin(userID int, pin string) bool {
	var stored string
	err := DB.QueryRow(`SELECT pin FROM users WHERE id = ?`, userID).Scan(&stored)
	if err != nil {
		return false
	}
	return pin == stored
}

// GetUserByPin retrieves a user by their PIN
func GetUserByPin(pin string) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, name, pin, icon, color, created_at FROM users WHERE pin = ?
		 AND (SELECT COUNT(*) FROM users WHERE pin = ?) = 1`,
		pin, pin,
	).Scan(&user.ID, &user.Name, &user.Pin, &user.Icon, &user.Color, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get user by pin: %w", err)
	}
	return user, nil
}

// CreateUserSession creates a user session
func CreateUserSession(token string, userID int, expiresAt time.Time) error {
	_, err := DB.Exec(
		`INSERT INTO user_sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, expiresAt,
	)
	return err
}

// DeleteUserSession deletes a user session
func DeleteUserSession(token string) error {
	_, err := DB.Exec(`DELETE FROM user_sessions WHERE token = ?`, token)
	return err
}

// DeleteAccessSessions revokes the browser's site and user sessions together.
func DeleteAccessSessions(ctx context.Context, siteToken, userToken string) error {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM site_sessions WHERE token = ?`, siteToken); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE token = ?`, userToken); err != nil {
		return err
	}
	return tx.Commit()
}

// GetUserIDFromSession retrieves the user ID from a session token
func GetUserIDFromSession(token string) (int, error) {
	var userID int
	var expiresAt time.Time
	err := DB.QueryRow(
		`SELECT user_id, expires_at FROM user_sessions WHERE token = ?`,
		token,
	).Scan(&userID, &expiresAt)
	if err != nil {
		return 0, fmt.Errorf("get user session: %w", err)
	}
	if time.Now().After(expiresAt) {
		if err := DeleteUserSession(token); err != nil {
			return 0, fmt.Errorf("delete expired user session: %w", err)
		}
		return 0, ErrUserSessionExpired
	}
	return userID, nil
}
