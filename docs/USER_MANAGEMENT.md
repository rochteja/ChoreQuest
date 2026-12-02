# User Management System

## Overview

The user management system allows individual family members to log in with their own PIN to identify themselves in the app. The app uses a **unified login screen** where:

- **PIN `0000`** = Admin access (manage users)
- **Custom PINs** = Individual user login

This enables action tracking, push notifications with user attribution, and task assignment.

## Architecture

### Single Entry Point Authentication

```
Single PIN Entry Screen
        ↓
Admin PIN (0000)?  ──YES──> Admin Session
        │                   • Admin Panel Access
       NO                   • Manage Users
        │
User PIN?  ──YES──> User Session
        │          • App Access
       NO           • Track Actions
        │
   Error Response
```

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

### Unified Login

#### Login (Admin or User)
```
POST /api/login
Content-Type: application/json

{
  "pin": "0000"  or user PIN "5678"
}

Response: 200 OK
{
  "token": "a1b2c3d4e5f6...",
  "type": "admin" or "user",
  "user": {... only for user login}
}
```

### User Endpoints

#### Logout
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
  "user": {...}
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
  ...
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

1. **Admin logs in** with admin PIN to access admin panel:
   ```
   POST /api/login
   {
     "pin": "0000"
   }
   ```
   Response includes admin_token

2. **Admin creates users**:
   ```
   POST /api/admin/users
   {
     "name": "Jake",
     "pin": "5678",
     "icon": "user",
     "color": "#3b82f6"
   }
   ```

### Regular User Login

1. **User enters their PIN** at login screen:
   ```
   POST /api/login
   {
     "pin": "5678"
   }
   ```
   Response includes user_token and user info

2. **Frontend stores user_token** in localStorage or cookie

3. **All API requests** include the user_token

### Logout

1. **User logs out**:
   ```
   POST /api/users/logout
   X-User-Token: <token>
   ```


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
