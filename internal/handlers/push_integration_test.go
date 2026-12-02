package handlers

import (
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"chorequest/internal/db"
)

type pushRoundTripper func(*http.Request) (*http.Response, error)

func (f pushRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func pushTestDB(t *testing.T) {
	t.Helper()
	oldDB, oldClient := db.DB, pushClient
	oldPublic, oldPrivate, oldLocation := pushPublicKey, pushPrivateKey, pushLocation
	err := db.Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		if db.DB != nil {
			db.DB.Close()
		}
		db.DB = oldDB
		if strings.Contains(err.Error(), "requires cgo") {
			t.Skip("SQLite integration tests require CGO and a C compiler")
		}
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.DB.Close()
		db.DB, pushClient = oldDB, oldClient
		pushPublicKey, pushPrivateKey, pushLocation = oldPublic, oldPrivate, oldLocation
	})
	if err := InitPush(); err != nil {
		t.Fatal(err)
	}
	_, x, y, err := elliptic.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	key := base64.RawURLEncoding.EncodeToString(elliptic.Marshal(elliptic.P256(), x, y))
	for _, id := range []string{strings.Repeat("a", 32), strings.Repeat("b", 32)} {
		if _, err := db.DB.Exec(`INSERT INTO push_subscriptions(device_id,endpoint,auth,p256dh,subject) VALUES (?,?,?,?,?)`,
			id, "https://fcm.googleapis.com/"+id, auth, key, "https://chorequest.example"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestShoppingPushExclusionAndRetry(t *testing.T) {
	pushTestDB(t)
	if _, err := db.DB.Exec(`INSERT INTO shopping_lists(id,name) VALUES (1,'Groceries')`); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/shopping/lists/1/items", strings.NewReader(`{"name":"Milk","quantity":"1"}`))
	req.SetPathValue("id", "1")
	req.Header.Set("X-Push-Device", strings.Repeat("a", 32))
	rec := httptest.NewRecorder()
	AddShoppingItem(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("add item: %d %s", rec.Code, rec.Body.String())
	}
	var device string
	if err := db.DB.QueryRow(`SELECT device_id FROM push_deliveries`).Scan(&device); err != nil || device != strings.Repeat("b", 32) {
		t.Fatalf("queued device = %q, err = %v", device, err)
	}
	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries`).Scan(&count)
	if count != 1 {
		t.Fatalf("queued %d notifications, want 1", count)
	}

	calls, status := 0, http.StatusServiceUnavailable
	pushClient = &http.Client{Transport: pushRoundTripper(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}
	now := time.Now()
	if err := deliverPushNotifications(now); err != nil {
		t.Fatal(err)
	}
	if err := deliverPushNotifications(now.Add(30 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("sent %d attempts before retry interval", calls)
	}
	status = http.StatusCreated
	if err := deliverPushNotifications(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("sent %d attempts, want 2", calls)
	}
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries WHERE sent_at IS NOT NULL`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("completed deliveries = %d, err = %v", count, err)
	}
}

func TestShoppingPushQueueFailureRollsBackItem(t *testing.T) {
	pushTestDB(t)
	if _, err := db.DB.Exec(`INSERT INTO shopping_lists(id,name) VALUES (1,'Groceries');
		CREATE TRIGGER reject_push BEFORE INSERT ON push_deliveries BEGIN SELECT RAISE(FAIL, 'test failure'); END;`); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/shopping/lists/1/items", strings.NewReader(`{"name":"Milk"}`))
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()
	AddShoppingItem(rec, req)
	var count int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM shopping_items`).Scan(&count); err != nil || rec.Code != http.StatusInternalServerError || count != 0 {
		t.Fatalf("status = %d, items = %d, err = %v", rec.Code, count, err)
	}
}

func TestReminderDeduplicationAndStaleItems(t *testing.T) {
	pushTestDB(t)
	if _, err := db.DB.Exec(`INSERT INTO todos(id,text,due_date,checked) VALUES (1,'Open','2026-07-02',0), (2,'Done','2026-07-02',1);
		INSERT INTO events(id,title,event_date,start_time,all_day,recurrence) VALUES (1,'Daily','2026-07-01','09:15',0,'daily')`); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 2, 9, 0, 0, 0, pushLocation)
	for i := 0; i < 2; i++ {
		if err := schedulePushReminders(now); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries`).Scan(&count); err != nil || count != 4 {
		t.Fatalf("queued deliveries = %d, want 4, err = %v", count, err)
	}
	if _, err := db.DB.Exec(`UPDATE todos SET checked=1 WHERE id=1; UPDATE events SET start_time='10:00' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	calls := 0
	pushClient = &http.Client{Transport: pushRoundTripper(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}
	if err := deliverPushNotifications(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("sent %d stale notifications", calls)
	}
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries WHERE sent_at IS NOT NULL`).Scan(&count); err != nil || count != 4 {
		t.Fatalf("discarded deliveries = %d, err = %v", count, err)
	}
}

func TestPushKeysPersistAndExpiredSubscriptionIsRemoved(t *testing.T) {
	pushTestDB(t)
	public, private := pushPublicKey, pushPrivateKey
	if err := InitPush(); err != nil || pushPublicKey != public || pushPrivateKey != private {
		t.Fatalf("push keys changed on reinitialization: %v", err)
	}
	now := time.Now()
	if err := enqueueMessages([]pushMessage{{key: "test", kind: "shopping", title: "Test", page: "shopping"}}, now); err != nil {
		t.Fatal(err)
	}
	pushClient = &http.Client{Transport: pushRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusGone, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}
	if err := deliverPushNotifications(now); err != nil {
		t.Fatal(err)
	}
	var subscriptions, deliveries int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_subscriptions`).Scan(&subscriptions); err != nil {
		t.Fatal(err)
	}
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM push_deliveries`).Scan(&deliveries); err != nil {
		t.Fatal(err)
	}
	if subscriptions != 0 || deliveries != 0 {
		t.Fatalf("expired subscriptions = %d, deliveries = %d", subscriptions, deliveries)
	}
}

func TestMonthlyTodoResetsWhenDueToday(t *testing.T) {
	pushTestDB(t)
	today := time.Now().Format("2006-01-02")
	current, err := time.Parse("2006-01-02", today)
	if err != nil {
		t.Fatal(err)
	}
	previous := current.AddDate(0, -1, 0)
	if previous.AddDate(0, 1, 0).Format("2006-01-02") != today {
		t.Skip("today has no corresponding day in the previous month")
	}
	if _, err := db.DB.Exec(`INSERT INTO todos(id,text,due_date,checked,recurrence) VALUES (1,'Monthly',?,1,'monthly')`, previous.Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	db.ResetExpiredTodos()
	var due string
	var checked int
	if err := db.DB.QueryRow(`SELECT due_date,checked FROM todos WHERE id=1`).Scan(&due, &checked); err != nil || due != today || checked != 0 {
		t.Fatalf("due = %q, checked = %d, err = %v; want due today and unchecked", due, checked, err)
	}
}
