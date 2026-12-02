# User Management Implementation Plan

## Overview
Add individual user accounts to the ChoreQuest app. Users will log in with a PIN to identify themselves for:
1. Push notifications (e.g., "milk added to general by Jake")
2. Assigning todo items
3. Tracking who performed actions (future feature)

## Current Architecture
- **Site Access Layer**: Global PIN (`site_pin`) gates access to the entire app
- **Admin Access Layer**: Admin PIN (`admin_pin`) for administrative features
- **Sessions**: 
  - Admin sessions stored in-memory (`sessions` map in middleware)
  - Site sessions stored in DB (`site_sessions` table)

## Proposed Changes

### 1. Database Schema
Add a new `users` table:
```sql
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    pin TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT 'user',
    color TEXT NOT NULL DEFAULT '#3b82f6',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
    token TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

### 2. Models
Add `User` and `UserSession` models in `internal/models/models.go`:
```go
type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Pin       string    `json:"-"` // Don't expose PIN
    Icon      string    `json:"icon"`
    Color     string    `json:"color"`
    CreatedAt time.Time `json:"created_at"`
}

type UserSession struct {
    Token     string
    UserID    int
    ExpiresAt time.Time
}
```

### 3. Database Functions (`internal/db/db.go`)
- `CreateUser(name, pin, icon, color)` - Create a new user
- `GetUser(id)` - Get user by ID
- `GetUserByName(name)` - Get user by name
- `ListUsers()` - List all users
- `UpdateUser(id, name, icon, color)` - Update user (but NOT pin initially)
- `DeleteUser(id)` - Delete user
- `VerifyUserPin(userID, pin)` - Verify a user's PIN

### 4. Middleware Updates (`internal/middleware/auth.go`)
- `CreateUserSession(token, userID, expiresAt)` - Create user session in DB
- `DeleteUserSession(token)` - Delete user session from DB
- `IsValidUserSession(token)` - Check if user session is valid
- `GetUserIDFromToken(token)` - Get user ID from token
- `RequireUserAuth` - Middleware to require user authentication

### 5. API Endpoints

#### New User Management Endpoints
```
POST   /api/users/login          - User login with PIN
GET    /api/users/check          - Check current user session
POST   /api/users/logout         - User logout
GET    /api/users/me             - Get current logged-in user
GET    /api/users                - List all users (public, for context)

POST   /api/admin/users          - Create new user (admin only)
PUT    /api/admin/users/{id}     - Update user (admin only)
DELETE /api/admin/users/{id}     - Delete user (admin only)
```

#### Updated Existing Endpoints
Shopping, TODO, and other action endpoints should track `created_by` or `modified_by`:
- Add `created_by` INT FOREIGN KEY to: `shopping_items`, `todos`, `notes`, `events`
- Add `updated_by` INT FOREIGN KEY to same tables

### 6. Implementation Steps

1. **Database Migration**
   - Add `users` table
   - Add `user_sessions` table
   - Add `created_by`/`updated_by` columns to relevant tables

2. **Models & DB Functions**
   - Define User model
   - Implement CRUD operations for users
   - Implement user session management

3. **Middleware**
   - Add `RequireUserAuth` middleware
   - Add session management functions
   - Add helper to get current user from request

4. **API Handlers**
   - User login/logout/check endpoints
   - User management endpoints (admin)
   - Update existing handlers to capture user context

5. **Frontend Integration** (later)
   - Update login flow to show user selection after site PIN
   - Store current user in localStorage
   - Update requests to send user auth token
   - Display "action by user" in notifications/history

## Notes
- Initial PIN entry gates access (site_pin) - no changes needed
- After site access, users select their account with their own PIN
- User PINs are stored plain-text in DB (like admin_pin) for now
- User sessions expire after 30 days (same as site sessions)
- Current admin_token stays separate for admin functions
