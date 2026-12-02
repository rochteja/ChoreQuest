package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Pin       string    `json:"-"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type Kid struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	Points    int       `json:"points"`
	CreatedAt time.Time `json:"created_at"`
}

type Chore struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	Points      int    `json:"points"`
	Recurrence  string `json:"recurrence"`
	ResetDay    *int   `json:"reset_day"`
	ResetTime   string `json:"reset_time"`
	Assignment  string `json:"assignment"`
	AssignedKid *int   `json:"assigned_kid"`
	Active      bool   `json:"active"`
}

type ChoreCompletion struct {
	ID           int       `json:"id"`
	ChoreID      int       `json:"chore_id"`
	KidID        int       `json:"kid_id"`
	CompletedAt  time.Time `json:"completed_at"`
	PointsEarned int       `json:"points_earned"`
}

type Reward struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	Cost        int    `json:"cost"`
	Active      bool   `json:"active"`
}

type RewardClaim struct {
	ID         int        `json:"id"`
	RewardID   int        `json:"reward_id"`
	KidID      int        `json:"kid_id"`
	Status     string     `json:"status"` // pending, approved, denied
	ClaimedAt  time.Time  `json:"claimed_at"`
	ReviewedAt *time.Time `json:"reviewed_at"`
	Note       string     `json:"note"`
	// Joined fields
	RewardName  string `json:"reward_name,omitempty"`
	RewardIcon  string `json:"reward_icon,omitempty"`
	RewardColor string `json:"reward_color,omitempty"`
	RewardCost  int    `json:"reward_cost,omitempty"`
	KidName     string `json:"kid_name,omitempty"`
}

type PointTransaction struct {
	ID        int       `json:"id"`
	KidID     int       `json:"kid_id"`
	Delta     int       `json:"delta"`
	Reason    string    `json:"reason"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

type ShoppingList struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type ItemCreator struct {
	CreatedByUserID *int   `json:"created_by_user_id,omitempty"`
	CreatedByName   string `json:"created_by_name,omitempty"`
}

type ShoppingItem struct {
	ItemCreator
	ID       int    `json:"id"`
	ListID   int    `json:"list_id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Quantity string `json:"quantity"`
	Checked  bool   `json:"checked"`
}

type ShoppingCategory struct {
	ID     int    `json:"id"`
	ListID int    `json:"list_id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
	Sort   int    `json:"sort"`
}

type Todo struct {
	ItemCreator
	ID         int       `json:"id"`
	Text       string    `json:"text"`
	Priority   int       `json:"priority"`
	Checked    bool      `json:"checked"`
	DueDate    *string   `json:"due_date"`
	Recurrence string    `json:"recurrence"`
	RecurDay   *int      `json:"recur_day"`
	CreatedAt  time.Time `json:"created_at"`
}

type Event struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Icon          string    `json:"icon"`
	Color         string    `json:"color"`
	EventDate     string    `json:"event_date"`
	EndDate       *string   `json:"end_date"`
	StartTime     *string   `json:"start_time"`
	EndTime       *string   `json:"end_time"`
	AllDay        bool      `json:"all_day"`
	Recurrence    string    `json:"recurrence"`
	RecurDay      *int      `json:"recur_day"`
	RecurInterval int       `json:"recur_interval"`
	RecurEndDate  *string   `json:"recur_end_date"`
	KidIDs        []int     `json:"kid_ids"`
	CreatedAt     time.Time `json:"created_at"`
}

type EventOccurrence struct {
	EventID     int     `json:"event_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	Color       string  `json:"color"`
	Date        string  `json:"date"`
	SpanStart   string  `json:"span_start"`
	SpanEnd     string  `json:"span_end"`
	IsStart     bool    `json:"is_start"`
	IsEnd       bool    `json:"is_end"`
	StartTime   *string `json:"start_time"`
	EndTime     *string `json:"end_time"`
	AllDay      bool    `json:"all_day"`
	Recurrence  string  `json:"recurrence"`
	KidIDs      []int   `json:"kid_ids"`
}

type WheelProfile struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Options   []string  `json:"options"`
	Colors    []string  `json:"colors"`
	CreatedAt time.Time `json:"created_at"`
}

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Folder    string    `json:"folder"`
	Tags      string    `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
