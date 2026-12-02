# User Management System

## Overview

The user management system allows individual family members to log in with their own PIN to identify themselves in the app. This enables action tracking, push notifications with user attribution, and future assignment of tasks to specific users.

## Architecture

### Two-Layer Authentication

1. **Site Access Layer** (Global PIN)
   - Endpoint: `POST /api/site/login`
   - PIN: `0000` (default)
   - Purpose: Gates access to the entire application for all family members
   - Duration: 30-day session

2. **User Authentication Layer** (Individual PIN)
   - Endpoint: `POST /api/users/login`
   - PIN: User-specific (e.g., parent PIN: `1234`, child PIN: `5678`)
   - Purpose: Identifies which family member is using the app
   - Duration: 30-day session per user

### Session Management

- **Site Sessions**: Stored in `site_sessions` table
  - Single token per family
  - Valid for 30 days
  - Gates access to all API routes

- **User Sessions**: Stored in `user_sessions` table
  - One token per logged-in user
  - Linked to user ID via foreign key
  - Expires after 30 days
  - Used to track who performed actions

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    pin TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT 'user',
    color TEXT NOT NULL DEFAULT '#3b82f6',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### User Sessions Table

```sql
CREATE TABLE user_sessions (
    token TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

## API Endpoints

### Public User Endpoints

#### User Login
```
POST /api/users/login
Content-Type: application/json

{
  "user_id": 1,
  "pin": "5678"
}

Response: 200 OK
{
  "token": "a1b2c3d4e5f6...",
  "user": {
    "id": 1,
    "name": "Jake",
    "icon": "user",
    "color": "#3b82f6",
    "created_at": "2026-12-02T10:00:00Z"
  }
}
```

#### User Logout
```
POST /api/users/logout
X-User-Token: a1b2c3d4e5f6...

Response: 200 OK
{
  "ok": "true"
}
```

#### Check Current User Session
```
GET /api/users/check
Cookie: user_token=a1b2c3d4e5f6...

Response: 200 OK
{
  "authorized": true,
  "user": {
    "id": 1,
    "name": "Jake",
    "icon": "user",
    "color": "#3b82f6",
    "created_at": "2026-12-02T10:00:00Z"
  }
}
```

#### Get Current User Details
```
GET /api/users/me
X-User-Token: a1b2c3d4e5f6...

Response: 200 OK
{
  "id": 1,
  "name": "Jake",
  "icon": "user",
  "color": "#3b82f6",
  "created_at": "2026-12-02T10:00:00Z"
}
```

#### List All Users
```
GET /api/users

Response: 200 OK
[
  {
    "id": 1,
    "name": "Jake",
    "icon": "user",
    "color": "#3b82f6",
    "created_at": "2026-12-02T10:00:00Z"
  },
  {
    "id": 2,
    "name": "Sarah",
    "icon": "user",
    "color": "#ec4899",
    "created_at": "2026-12-02T10:05:00Z"
  }
]
```

### Admin User Management Endpoints

#### Create User
```
POST /api/admin/users
X-Admin-Token: admin_token_here
Content-Type: application/json

{
  "name": "Jake",
  "pin": "5678",
  "icon": "user",
  "color": "#3b82f6"
}

Response: 200 OK
{
  "id": 1,
  "name": "Jake",
  "icon": "user",
  "color": "#3b82f6",
  "created_at": "2026-12-02T10:00:00Z"
}
```

#### Update User
```
PUT /api/admin/users/{id}
X-Admin-Token: admin_token_here
Content-Type: application/json

{
  "name": "Jake Smith",
  "icon": "smile",
  "color": "#6366f1"
}

Response: 200 OK
{
  "id": 1,
  "name": "Jake Smith",
  "icon": "smile",
  "color": "#6366f1",
  "created_at": "2026-12-02T10:00:00Z"
}
```

#### Delete User
```
DELETE /api/admin/users/{id}
X-Admin-Token: admin_token_here

Response: 200 OK
{
  "ok": "true"
}
```

## User Model

```go
type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Pin       string    `json:"-"`  // Not exposed in API
    Icon      string    `json:"icon"`
    Color     string    `json:"color"`
    CreatedAt time.Time `json:"created_at"`
}
```

## Database Functions (internal/db/db.go)

### User CRUD Operations

- `CreateUser(name, pin, icon, color)` - Create a new user
- `GetUser(id)` - Retrieve user by ID
- `GetUserByName(name)` - Retrieve user by name
- `ListUsers()` - List all users (sorted by name)
- `UpdateUser(id, name, icon, color)` - Update user profile (not PIN)
- `DeleteUser(id)` - Delete a user

### User Session Management

- `CreateUserSession(token, userID, expiresAt)` - Create a user session
- `DeleteUserSession(token)` - Delete a user session
- `GetUserIDFromSession(token)` - Get user ID from token (validates expiry)
- `VerifyUserPin(userID, pin)` - Verify a user's PIN

## Middleware Functions (internal/middleware/auth.go)

- `IsValidUserSession(token)` - Check if a user session is valid
- `GetUserIDFromToken(token)` - Get user ID from token
- `RequireUserAuth` - Middleware to require user authentication

## User Flow

### First Time Setup

1. **Admin creates users**
   ```
   POST /api/admin/users
   {
     "name": "Jake",
     "pin": "5678",
     "icon": "user",
     "color": "#3b82f6"
   }
   ```

2. **User logs in with site PIN**
   ```
   POST /api/site/login
   {
     "pin": "0000"
   }
   ```

3. **Frontend fetches available users**
   ```
   GET /api/users
   ```

4. **User selects their account and enters PIN**
   ```
   POST /api/users/login
   {
     "user_id": 1,
     "pin": "5678"
   }
   ```

5. **User is now authenticated and can perform actions**
   - Frontend stores `user_token` in localStorage or cookie
   - Frontend includes `X-User-Token` header or cookie with API requests

### Subsequent Usage

1. User opens app
2. Check site access: `GET /api/site/check`
3. Check user session: `GET /api/users/check`
4. If both valid, show app; otherwise, prompt for login
5. User logs out: `POST /api/users/logout`

## Security Notes

- User PINs are stored in plain-text in the database (like admin_pin)
- Sessions expire automatically after 30 days
- Tokens are stored in HTTP-only cookies by default
- PIN field is never exposed in API responses (`json:"-"`)
- User IDs are public (shown in user list) for assignment purposes
- PINs are sensitive and should not be shared

## Future Enhancements

1. **Action Tracking**
   - Add `created_by` column to: `shopping_items`, `todos`, `notes`, `events`
   - Track who created/modified each item

2. **Push Notifications with Attribution**
   - Send notifications like "milk added to general by Jake"
   - Use user context to personalize notifications

3. **Todo Assignment**
   - Add `assigned_to` column to `todos` table
   - Assign tasks to specific users
   - Track completion by user

4. **Activity Log**
   - Create `activity_log` table
   - Log all user actions with timestamp and details

5. **User Preferences**
   - Store per-user settings (notifications, theme, etc.)
   - Create `user_preferences` table

6. **Admin Dashboard**
   - Show active user sessions
   - View per-user activity
   - Manage user permissions/roles

## Default Settings

- Site PIN: `0000`
- Admin PIN: `1234`
- Default User Icon: `user`
- Default User Color: `#3b82f6` (indigo)
