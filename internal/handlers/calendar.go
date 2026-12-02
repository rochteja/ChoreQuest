package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"chorequest/internal/db"
	"chorequest/internal/models"
)

// GET /api/events
func GetEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id,title,description,icon,color,event_date,end_date,start_time,end_time,all_day,recurrence,recur_day,recur_interval,recur_end_date,created_at FROM events ORDER BY event_date`)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	events := []models.Event{}
	for rows.Next() {
		var e models.Event
		var endDate, startTime, endTime, recurEndDate sql.NullString
		var recurDay sql.NullInt64
		var allDay int
		rows.Scan(&e.ID, &e.Title, &e.Description, &e.Icon, &e.Color, &e.EventDate, &endDate, &startTime, &endTime, &allDay, &e.Recurrence, &recurDay, &e.RecurInterval, &recurEndDate, &e.CreatedAt)
		e.AllDay = allDay == 1
		if e.RecurInterval < 1 {
			e.RecurInterval = 1
		}
		if endDate.Valid {
			e.EndDate = &endDate.String
		}
		if startTime.Valid {
			e.StartTime = &startTime.String
		}
		if endTime.Valid {
			e.EndTime = &endTime.String
		}
		if recurDay.Valid {
			v := int(recurDay.Int64)
			e.RecurDay = &v
		}
		if recurEndDate.Valid {
			e.RecurEndDate = &recurEndDate.String
		}
		e.KidIDs = []int{}
		events = append(events, e)
	}
	rows.Close()

	for i := range events {
		kidRows, err := db.DB.Query(`SELECT kid_id FROM event_kids WHERE event_id=?`, events[i].ID)
		if err != nil {
			continue
		}
		for kidRows.Next() {
			var kid int
			kidRows.Scan(&kid)
			events[i].KidIDs = append(events[i].KidIDs, kid)
		}
		kidRows.Close()
	}

	jsonOK(w, events)
}

// POST /api/events
func CreateEvent(w http.ResponseWriter, r *http.Request) {
	var e models.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if e.Title == "" || e.EventDate == "" {
		jsonErr(w, 400, "title and event_date required")
		return
	}
	if e.Recurrence == "" {
		e.Recurrence = "none"
	}
	if e.EndDate != nil && *e.EndDate < e.EventDate {
		jsonErr(w, 400, "end date must not be before start date")
		return
	}
	if e.RecurInterval < 1 {
		e.RecurInterval = 1
	}
	var allDay int
	if e.AllDay {
		allDay = 1
	}
	res, err := db.DB.Exec(`INSERT INTO events (title,description,icon,color,event_date,end_date,start_time,end_time,all_day,recurrence,recur_day,recur_interval,recur_end_date)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		e.Title, e.Description, e.Icon, e.Color, e.EventDate, e.EndDate, e.StartTime, e.EndTime, allDay, e.Recurrence, e.RecurDay, e.RecurInterval, e.RecurEndDate)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	e.ID = int(id)
	for _, kidID := range e.KidIDs {
		db.DB.Exec(`INSERT INTO event_kids (event_id,kid_id) VALUES (?,?)`, e.ID, kidID)
	}
	jsonOK(w, e)
}

// PUT /api/events/{id}
func UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var e models.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		jsonErr(w, 400, "bad request")
		return
	}
	if e.Title == "" || e.EventDate == "" {
		jsonErr(w, 400, "title and event_date required")
		return
	}
	if e.Recurrence == "" {
		e.Recurrence = "none"
	}
	if e.EndDate != nil && *e.EndDate < e.EventDate {
		jsonErr(w, 400, "end date must not be before start date")
		return
	}
	if e.RecurInterval < 1 {
		e.RecurInterval = 1
	}
	var allDay int
	if e.AllDay {
		allDay = 1
	}
	_, err := db.DB.Exec(`UPDATE events SET title=?,description=?,icon=?,color=?,event_date=?,end_date=?,start_time=?,end_time=?,all_day=?,recurrence=?,recur_day=?,recur_interval=?,recur_end_date=? WHERE id=?`,
		e.Title, e.Description, e.Icon, e.Color, e.EventDate, e.EndDate, e.StartTime, e.EndTime, allDay, e.Recurrence, e.RecurDay, e.RecurInterval, e.RecurEndDate, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	db.DB.Exec(`DELETE FROM event_kids WHERE event_id=?`, id)
	for _, kidID := range e.KidIDs {
		db.DB.Exec(`INSERT INTO event_kids (event_id,kid_id) VALUES (?,?)`, id, kidID)
	}
	e.ID = id
	jsonOK(w, e)
}

// DELETE /api/events/{id}
func DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	_, err := db.DB.Exec(`DELETE FROM events WHERE id=?`, id)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"ok": "true"})
}

// GET /api/events/occurrences?start=YYYY-MM-DD&end=YYYY-MM-DD
// Expands recurring events into concrete date occurrences within the range.
// Multi-day events (end_date set) emit one occurrence per calendar day they
// span, so each day cell in the range can show the event.
func GetEventOccurrences(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")
	if startStr == "" || endStr == "" {
		jsonErr(w, 400, "start and end required")
		return
	}
	rangeStart, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		jsonErr(w, 400, "bad start date")
		return
	}
	rangeEnd, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		jsonErr(w, 400, "bad end date")
		return
	}
	occurrences, err := eventOccurrences(rangeStart, rangeEnd)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, occurrences)
}

func eventOccurrences(rangeStart, rangeEnd time.Time) ([]models.EventOccurrence, error) {
	rows, err := db.DB.Query(`SELECT id,title,description,icon,color,event_date,end_date,start_time,end_time,all_day,recurrence,recur_day,recur_interval,recur_end_date FROM events`)
	if err != nil {
		return nil, err
	}
	type rawEvent struct {
		id                                      int
		title, description, icon, color, evDate string
		endDate                                 sql.NullString
		startTime, endTime, recurEndDate        sql.NullString
		allDay                                  int
		recurrence                              string
		recurDay                                sql.NullInt64
		recurInterval                           int
	}
	var raws []rawEvent
	for rows.Next() {
		var e rawEvent
		if err := rows.Scan(&e.id, &e.title, &e.description, &e.icon, &e.color, &e.evDate, &e.endDate, &e.startTime, &e.endTime, &e.allDay, &e.recurrence, &e.recurDay, &e.recurInterval, &e.recurEndDate); err != nil {
			rows.Close()
			return nil, err
		}
		if e.recurInterval < 1 {
			e.recurInterval = 1
		}
		raws = append(raws, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	kidsByEvent := map[int][]int{}
	for _, e := range raws {
		kidRows, err := db.DB.Query(`SELECT kid_id FROM event_kids WHERE event_id=?`, e.id)
		if err != nil {
			return nil, err
		}
		var ids []int
		for kidRows.Next() {
			var kid int
			if err := kidRows.Scan(&kid); err != nil {
				kidRows.Close()
				return nil, err
			}
			ids = append(ids, kid)
		}
		if err := kidRows.Err(); err != nil {
			kidRows.Close()
			return nil, err
		}
		kidRows.Close()
		kidsByEvent[e.id] = ids
	}

	occurrences := []models.EventOccurrence{}

	for _, e := range raws {
		baseDate, err := time.Parse("2006-01-02", e.evDate)
		if err != nil {
			continue
		}

		spanDays := 0
		if e.endDate.Valid {
			if endD, err := time.Parse("2006-01-02", e.endDate.String); err == nil {
				diff := int(endD.Sub(baseDate).Hours() / 24)
				if diff > 0 {
					spanDays = diff
				}
			}
		}

		var recurEnd *time.Time
		if e.recurEndDate.Valid {
			if t, err := time.Parse("2006-01-02", e.recurEndDate.String); err == nil {
				recurEnd = &t
			}
		}

		// addSpan emits one occurrence per calendar day of [spanStart, spanStart+spanDays]
		// that overlaps the requested range.
		addSpan := func(spanStart time.Time) {
			if recurEnd != nil && spanStart.After(*recurEnd) {
				return
			}
			spanEnd := spanStart.AddDate(0, 0, spanDays)
			visStart := spanStart
			if visStart.Before(rangeStart) {
				visStart = rangeStart
			}
			visEnd := spanEnd
			if visEnd.After(rangeEnd) {
				visEnd = rangeEnd
			}
			for d := visStart; !d.After(visEnd); d = d.AddDate(0, 0, 1) {
				occ := models.EventOccurrence{
					EventID:     e.id,
					Title:       e.title,
					Description: e.description,
					Icon:        e.icon,
					Color:       e.color,
					Date:        d.Format("2006-01-02"),
					SpanStart:   spanStart.Format("2006-01-02"),
					SpanEnd:     spanEnd.Format("2006-01-02"),
					IsStart:     d.Format("2006-01-02") == spanStart.Format("2006-01-02"),
					IsEnd:       d.Format("2006-01-02") == spanEnd.Format("2006-01-02"),
					AllDay:      e.allDay == 1,
					Recurrence:  e.recurrence,
					KidIDs:      kidsByEvent[e.id],
				}
				if e.startTime.Valid {
					occ.StartTime = &e.startTime.String
				}
				if e.endTime.Valid {
					occ.EndTime = &e.endTime.String
				}
				occurrences = append(occurrences, occ)
			}
		}

		// Shift the search window earlier by spanDays so a long event that
		// started before the visible range but still overlaps it isn't missed.
		searchFrom := rangeStart.AddDate(0, 0, -spanDays)
		if searchFrom.Before(baseDate) {
			searchFrom = baseDate
		}

		interval := e.recurInterval

		switch e.recurrence {
		case "daily":
			// Walk day-by-day but only emit occurrences that land on a multiple
			// of `interval` days since the anchor date, so "every 3 days" skips
			// the days in between instead of firing daily.
			d := searchFrom
			for !d.After(rangeEnd) {
				if !d.Before(baseDate) {
					daysSince := int(d.Sub(baseDate).Hours() / 24)
					if daysSince%interval == 0 {
						addSpan(d)
					}
				}
				d = d.AddDate(0, 0, 1)
			}
		case "weekly":
			if !e.recurDay.Valid {
				continue
			}
			target := int(e.recurDay.Int64)
			if target < 0 || target > 6 {
				continue
			}
			// Anchor on the first occurrence of the target weekday on/after
			// the start date, then only emit every `interval`-th week from there.
			anchor := baseDate
			for int(anchor.Weekday()) != target {
				anchor = anchor.AddDate(0, 0, 1)
			}
			d := searchFrom
			for !d.After(rangeEnd) {
				if int(d.Weekday()) == target && !d.Before(anchor) {
					weeksSince := int(d.Sub(anchor).Hours() / 24 / 7)
					if weeksSince%interval == 0 {
						addSpan(d)
					}
				}
				d = d.AddDate(0, 0, 1)
			}
		case "monthly":
			day := baseDate.Day()
			baseMonthIndex := baseDate.Year()*12 + int(baseDate.Month())
			cursor := time.Date(searchFrom.Year(), searchFrom.Month(), 1, 0, 0, 0, 0, time.UTC)
			endCursor := time.Date(rangeEnd.Year(), rangeEnd.Month(), 1, 0, 0, 0, 0, time.UTC)
			for !cursor.After(endCursor) {
				cursorMonthIndex := cursor.Year()*12 + int(cursor.Month())
				monthsSince := cursorMonthIndex - baseMonthIndex
				if monthsSince >= 0 && monthsSince%interval == 0 {
					lastDay := time.Date(cursor.Year(), cursor.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
					useDay := day
					if useDay > lastDay {
						useDay = lastDay
					}
					occDate := time.Date(cursor.Year(), cursor.Month(), useDay, 0, 0, 0, 0, time.UTC)
					if !occDate.Before(baseDate) {
						addSpan(occDate)
					}
				}
				cursor = cursor.AddDate(0, 1, 0)
			}
		default: // "none"
			addSpan(baseDate)
		}
	}

	return occurrences, nil
}
