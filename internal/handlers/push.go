package handlers

import (
	"context"
	"crypto/elliptic"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"chorequest/internal/db"

	webpush "github.com/SherClockHolmes/webpush-go"
)

var (
	pushPrivateKey  string
	pushPublicKey   string
	pushLocation    *time.Location
	deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	pushClient      = &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

func InitPush() error {
	var err error
	pushLocation, err = time.LoadLocation("America/Detroit")
	if err != nil {
		return fmt.Errorf("load reminder time zone: %w", err)
	}
	err = db.DB.QueryRow(`SELECT private_key,public_key FROM push_config WHERE id=1`).Scan(&pushPrivateKey, &pushPublicKey)
	if errors.Is(err, sql.ErrNoRows) {
		privateKey, publicKey, genErr := webpush.GenerateVAPIDKeys()
		if genErr != nil {
			return fmt.Errorf("generate push keys: %w", genErr)
		}
		if _, err := db.DB.Exec(`INSERT OR IGNORE INTO push_config (id,private_key,public_key) VALUES (1,?,?)`, privateKey, publicKey); err != nil {
			return fmt.Errorf("save push keys: %w", err)
		}
		err = db.DB.QueryRow(`SELECT private_key,public_key FROM push_config WHERE id=1`).Scan(&pushPrivateKey, &pushPublicKey)
	}
	if err != nil {
		return fmt.Errorf("load push keys: %w", err)
	}
	return nil
}

func PushPublicKey(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]string{"public_key": pushPublicKey})
}

func validPushSubscription(s webpush.Subscription) bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != "fcm.googleapis.com" && host != "updates.push.services.mozilla.com" && !strings.HasSuffix(host, ".push.apple.com") {
		return false
	}
	auth, err := base64.RawURLEncoding.DecodeString(s.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	key, err := base64.RawURLEncoding.DecodeString(s.Keys.P256dh)
	if err != nil {
		return false
	}
	x, y := elliptic.Unmarshal(elliptic.P256(), key)
	return x != nil && y != nil
}

func validPushSubject(subject string) bool {
	u, err := url.Parse(subject)
	return err == nil && len(subject) <= 2048 && u.Scheme == "https" && u.Hostname() != "" &&
		u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}

func SubscribePush(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID     string               `json:"device_id"`
		Subscription webpush.Subscription `json:"subscription"`
		Subject      string               `json:"subject"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !deviceIDPattern.MatchString(body.DeviceID) || !validPushSubscription(body.Subscription) || !validPushSubject(body.Subject) {
		jsonErr(w, 400, "invalid push subscription")
		return
	}
	tx, err := db.DB.Begin()
	if err != nil {
		jsonErr(w, 500, "could not save subscription")
		return
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM push_subscriptions WHERE endpoint=? AND device_id<>?`, body.Subscription.Endpoint, body.DeviceID); err == nil {
		_, err = tx.Exec(`INSERT INTO push_subscriptions (device_id,endpoint,auth,p256dh,subject) VALUES (?,?,?,?,?)
			ON CONFLICT(device_id) DO UPDATE SET endpoint=excluded.endpoint,auth=excluded.auth,p256dh=excluded.p256dh,subject=excluded.subject`,
			body.DeviceID, body.Subscription.Endpoint, body.Subscription.Keys.Auth, body.Subscription.Keys.P256dh, body.Subject)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Printf("save push subscription: %v", err)
		jsonErr(w, 500, "could not save subscription")
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}

func UnsubscribePush(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID string `json:"device_id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !deviceIDPattern.MatchString(body.DeviceID) {
		jsonErr(w, 400, "invalid device")
		return
	}
	if _, err := db.DB.Exec(`DELETE FROM push_subscriptions WHERE device_id=?`, body.DeviceID); err != nil {
		log.Printf("remove push subscription: %v", err)
		jsonErr(w, 500, "could not remove subscription")
		return
	}
	jsonOK(w, map[string]bool{"ok": true})
}

type pushMessage struct {
	key, kind, occurrence, title, body, page string
	entityID                                 int
}

func pushBody(body string) string {
	if runes := []rune(body); len(runes) > 200 {
		return string(runes[:200]) + "..."
	}
	return body
}

func addedItemPushBody(creator, item, list string) string {
	if creator == "" {
		return item + " added to " + list
	}
	return creator + " added " + item + " to " + list
}

func enqueuePush(tx *sql.Tx, message pushMessage, exceptDevice string, now time.Time) error {
	message.body = pushBody(message.body)
	_, err := tx.Exec(`INSERT OR IGNORE INTO push_deliveries
		(device_id,notification_key,kind,entity_id,occurrence,title,body,page,created_at)
		SELECT device_id,?,?,?,?,?,?,?,? FROM push_subscriptions WHERE device_id<>?`,
		message.key, message.kind, message.entityID, message.occurrence, message.title,
		message.body, message.page, now.Unix(), exceptDevice)
	return err
}

func schedulePushReminders(now time.Time) error {
	localNow := now.In(pushLocation)
	today := localNow.Format("2006-01-02")
	if localNow.Hour() >= 9 {
		rows, err := db.DB.Query(`SELECT id,text FROM todos WHERE checked=0 AND due_date=?`, today)
		if err != nil {
			return err
		}
		var messages []pushMessage
		for rows.Next() {
			var id int
			var text string
			if err := rows.Scan(&id, &text); err != nil {
				rows.Close()
				return err
			}
			messages = append(messages, pushMessage{
				key: fmt.Sprintf("todo:%d:%s", id, today), kind: "todo", entityID: id,
				occurrence: today, title: "To-do due today", body: text, page: "todo",
			})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if err := enqueueMessages(messages, now); err != nil {
			return err
		}
	}

	start, err := time.Parse("2006-01-02", today)
	if err != nil {
		return err
	}
	occurrences, err := eventOccurrences(start, start.AddDate(0, 0, 1))
	if err != nil {
		return err
	}
	var messages []pushMessage
	for _, event := range occurrences {
		if !event.IsStart {
			continue
		}
		reminder, err := calendarReminder(event.SpanStart, event.StartTime, event.AllDay, pushLocation)
		if err != nil {
			log.Printf("invalid reminder time for event %d: %v", event.EventID, err)
			continue
		}
		if now.Before(reminder) || now.Sub(reminder) > 24*time.Hour {
			continue
		}
		messages = append(messages, pushMessage{
			key:  fmt.Sprintf("event:%d:%s:%d", event.EventID, event.SpanStart, reminder.Unix()),
			kind: "event", entityID: event.EventID, occurrence: event.SpanStart,
			title: "Calendar reminder", body: event.Title, page: "calendar",
		})
	}
	return enqueueMessages(messages, now)
}

func calendarReminder(date string, startTime *string, allDay bool, loc *time.Location) (time.Time, error) {
	clock := "09:00"
	if !allDay && startTime != nil && *startTime != "" {
		clock = *startTime
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", date+" "+clock, loc)
	if err != nil {
		return time.Time{}, err
	}
	if !allDay && startTime != nil && *startTime != "" {
		t = t.Add(-15 * time.Minute)
	}
	return t, nil
}

func enqueueMessages(messages []pushMessage, now time.Time) error {
	if len(messages) == 0 {
		return nil
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, message := range messages {
		if err := enqueuePush(tx, message, "", now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type pendingPush struct {
	id                                                          int64
	deviceID, key, kind, occurrence, title, body, page, subject string
	entityID                                                    int
	createdAt                                                   int64
	subscription                                                webpush.Subscription
}

func deliverPushNotifications(now time.Time) error {
	rows, err := db.DB.Query(`SELECT d.id,d.device_id,d.notification_key,d.kind,d.entity_id,d.occurrence,d.title,d.body,d.page,d.created_at,
		s.endpoint,s.auth,s.p256dh,s.subject FROM push_deliveries d JOIN push_subscriptions s ON s.device_id=d.device_id
		WHERE d.sent_at IS NULL AND d.attempt_after<=? ORDER BY d.id LIMIT 100`, now.Unix())
	if err != nil {
		return err
	}
	var pending []pendingPush
	for rows.Next() {
		var p pendingPush
		if err := rows.Scan(&p.id, &p.deviceID, &p.key, &p.kind, &p.entityID, &p.occurrence, &p.title, &p.body, &p.page, &p.createdAt,
			&p.subscription.Endpoint, &p.subscription.Keys.Auth, &p.subscription.Keys.P256dh, &p.subject); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, p := range pending {
		valid := now.Unix()-p.createdAt < 24*60*60
		if valid && p.kind == "todo" {
			var text string
			err := db.DB.QueryRow(`SELECT text FROM todos WHERE id=? AND checked=0 AND due_date=?`, p.entityID, p.occurrence).Scan(&text)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			valid = err == nil
			if valid {
				p.body = pushBody(text)
			}
		} else if valid && p.kind == "event" {
			date, err := time.Parse("2006-01-02", p.occurrence)
			if err != nil {
				return err
			}
			events, err := eventOccurrences(date, date)
			if err != nil {
				return err
			}
			valid = false
			for _, event := range events {
				if event.EventID != p.entityID || !event.IsStart {
					continue
				}
				reminder, err := calendarReminder(event.SpanStart, event.StartTime, event.AllDay, pushLocation)
				if err != nil {
					log.Printf("invalid reminder time for event %d: %v", event.EventID, err)
					continue
				}
				if p.key == fmt.Sprintf("event:%d:%s:%d", event.EventID, event.SpanStart, reminder.Unix()) {
					valid = true
					p.body = pushBody(event.Title)
				}
			}
		}
		if !valid {
			if _, err := db.DB.Exec(`UPDATE push_deliveries SET sent_at=? WHERE id=?`, now.Unix(), p.id); err != nil {
				return err
			}
			continue
		}
		payload, err := json.Marshal(map[string]string{"title": p.title, "body": p.body, "page": p.page})
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		resp, err := webpush.SendNotificationWithContext(ctx, payload, &p.subscription, &webpush.Options{
			HTTPClient: pushClient, Subscriber: p.subject, VAPIDPublicKey: pushPublicKey,
			VAPIDPrivateKey: pushPrivateKey, TTL: 3600,
		})
		cancel()
		if err != nil {
			log.Printf("push delivery %d failed (%T)", p.id, err)
		} else {
			resp.Body.Close()
			if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
				if _, err := db.DB.Exec(`DELETE FROM push_subscriptions WHERE device_id=? AND endpoint=?`, p.deviceID, p.subscription.Endpoint); err != nil {
					return err
				}
				continue
			}
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				if _, err := db.DB.Exec(`UPDATE push_deliveries SET sent_at=? WHERE id=?`, now.Unix(), p.id); err != nil {
					return err
				}
				continue
			}
			log.Printf("push delivery %d returned HTTP %d", p.id, resp.StatusCode)
		}
		if _, err := db.DB.Exec(`UPDATE push_deliveries SET attempt_after=? WHERE id=?`, now.Add(time.Minute).Unix(), p.id); err != nil {
			return err
		}
	}
	_, err = db.DB.Exec(`DELETE FROM push_deliveries WHERE sent_at IS NOT NULL AND sent_at<?`, now.AddDate(0, 0, -30).Unix())
	return err
}

func RunPushWorker() {
	for {
		now := time.Now()
		if err := schedulePushReminders(now); err != nil {
			log.Printf("schedule push reminders: %v", err)
		}
		if err := deliverPushNotifications(now); err != nil {
			log.Printf("deliver push notifications: %v", err)
		}
		time.Sleep(15 * time.Second)
	}
}
