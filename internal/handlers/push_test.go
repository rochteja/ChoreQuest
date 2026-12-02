package handlers

import (
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func TestCalendarReminder(t *testing.T) {
	loc, err := time.LoadLocation("America/Detroit")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, date, clock, want string
		allDay                  bool
	}{
		{"all day", "2026-01-02", "", "2026-01-02T09:00:00-05:00", true},
		{"timed summer", "2026-07-02", "09:00", "2026-07-02T08:45:00-04:00", false},
		{"before midnight", "2026-07-02", "00:05", "2026-07-01T23:50:00-04:00", false},
		{"daylight saving transition", "2026-03-08", "03:05", "2026-03-08T01:50:00-05:00", false},
		{"missing time", "2026-07-02", "", "2026-07-02T09:00:00-04:00", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calendarReminder(tt.date, &tt.clock, tt.allDay, loc)
			if err != nil || got.Format(time.RFC3339) != tt.want {
				t.Fatalf("got %v, %v; want %s", got, err, tt.want)
			}
		})
	}
	bad := "25:90"
	if _, err := calendarReminder("2026-01-02", &bad, false, loc); err == nil {
		t.Fatal("invalid time accepted")
	}
}

func TestPushSubscriptionValidation(t *testing.T) {
	_, x, y, err := elliptic.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s := webpush.Subscription{Endpoint: "https://fcm.googleapis.com/fcm/send/example"}
	s.Keys.Auth = base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	s.Keys.P256dh = base64.RawURLEncoding.EncodeToString(elliptic.Marshal(elliptic.P256(), x, y))
	for endpoint, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/example":          true,
		"https://updates.push.services.mozilla.com/wpush/v2/x": true,
		"https://web.push.apple.com/Q/abc":                     true,
		"https://fcm.googleapis.com.attacker.test/x":           false,
		"https://push.apple.com.attacker.test/x":               false,
		"http://fcm.googleapis.com/x":                          false,
		"https://fcm.googleapis.com:444/x":                     false,
		"https://user@fcm.googleapis.com/x":                    false,
	} {
		s.Endpoint = endpoint
		if got := validPushSubscription(s); got != want {
			t.Errorf("%s: got %v, want %v", endpoint, got, want)
		}
	}
	s.Endpoint = "https://fcm.googleapis.com/x"
	s.Keys.Auth = "bad"
	if validPushSubscription(s) {
		t.Fatal("invalid encryption key accepted")
	}
}

func TestPushSubjectAndBody(t *testing.T) {
	for subject, want := range map[string]bool{
		"https://home.example.com":      true,
		"https://home.example.com:8443": true,
		"http://localhost":              false,
		"https://user@home.example.com": false,
		"https://home.example.com/path": false,
		"https://home.example.com/?x=1": false,
	} {
		if got := validPushSubject(subject); got != want {
			t.Errorf("%s: got %v, want %v", subject, got, want)
		}
	}
	if got := pushBody(strings.Repeat("😀", 201)); got != strings.Repeat("😀", 200)+"..." {
		t.Fatal("body was not truncated by Unicode character")
	}
}
