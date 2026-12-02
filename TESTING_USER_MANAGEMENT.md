# Testing User Management System

## Quick Start

The user management system has been fully implemented on the `dev` branch. Here's how to test it:

## Setup

1. **Build and run the application**
   ```bash
   docker compose up
   ```

2. **Access the app at http://localhost:8080**

## Testing Workflow

### Step 1: Create Users (Admin)

First, you need to log in as admin to create users.

1. Admin login (use admin PIN `1234`):
   ```bash
   curl -X POST http://localhost:8080/api/admin/users \
     -H "X-Admin-Token: <your_admin_token>" \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Jake",
       "pin": "5678",
       "icon": "user",
       "color": "#3b82f6"
     }'
   ```

2. Create another user:
   ```bash
   curl -X POST http://localhost:8080/api/admin/users \
     -H "X-Admin-Token: <your_admin_token>" \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Sarah",
       "pin": "9876",
       "icon": "user",
       "color": "#ec4899"
     }'
   ```

### Step 2: User Login Flow

1. **Site access** (family PIN `0000`):
   ```bash
   curl -X POST http://localhost:8080/api/site/login \
     -H "Content-Type: application/json" \
     -d '{"pin": "0000"}'
   ```
   Response will include a `site_token` cookie.

2. **List available users**:
   ```bash
   curl http://localhost:8080/api/users
   ```
   Returns:
   ```json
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

3. **User logs in** (Jake's PIN `5678`):
   ```bash
   curl -X POST http://localhost:8080/api/users/login \
     -H "Content-Type: application/json" \
     -d '{"user_id": 1, "pin": "5678"}'
   ```
   Response:
   ```json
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

### Step 3: Verify User Session

1. **Check if user is logged in**:
   ```bash
   curl -X GET http://localhost:8080/api/users/check \
     -H "X-User-Token: a1b2c3d4e5f6..."
   ```
   Response:
   ```json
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

2. **Get current user details**:
   ```bash
   curl -X GET http://localhost:8080/api/users/me \
     -H "X-User-Token: a1b2c3d4e5f6..."
   ```
   Response:
   ```json
   {
     "id": 1,
     "name": "Jake",
     "icon": "user",
     "color": "#3b82f6",
     "created_at": "2026-12-02T10:00:00Z"
   }
   ```

### Step 4: Admin User Management

1. **Update user** (change name and icon):
   ```bash
   curl -X PUT http://localhost:8080/api/admin/users/1 \
     -H "X-Admin-Token: <your_admin_token>" \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Jake Smith",
       "icon": "smile",
       "color": "#6366f1"
     }'
   ```

2. **Delete user**:
   ```bash
   curl -X DELETE http://localhost:8080/api/admin/users/2 \
     -H "X-Admin-Token: <your_admin_token>"
   ```

### Step 5: User Logout

1. **Log out**:
   ```bash
   curl -X POST http://localhost:8080/api/users/logout \
     -H "X-User-Token: a1b2c3d4e5f6..."
   ```
   Response:
   ```json
   {
     "ok": "true"
   }
   ```

## Key Features Implemented

✅ **User Creation** - Admin can create users with custom PIN, icon, and color
✅ **User Login** - Users can authenticate with their individual PIN
✅ **User Sessions** - Sessions stored in DB with 30-day expiry
✅ **Session Validation** - Check if a user session is valid
✅ **User Listing** - Get list of all users (for user selection UI)
✅ **User Updates** - Admin can update user profile (name, icon, color)
✅ **User Deletion** - Admin can delete users
✅ **Logout** - Users can log out and invalidate their session

## Database Changes

New tables created:
- `users` - User profiles with PIN, icon, color
- `user_sessions` - User session tokens with expiry

## Code Structure

**New Files:**
- `internal/handlers/users.go` - User API handlers
- `docs/USER_MANAGEMENT.md` - Full API documentation

**Modified Files:**
- `internal/db/db.go` - Added user CRUD and session functions
- `internal/models/models.go` - Added User model
- `internal/middleware/auth.go` - Added user auth middleware
- `main.go` - Added user API routes

## Next Steps (Future Work)

1. **Frontend Integration** - Update UI to show user selection after site PIN
2. **Action Tracking** - Add `created_by` column to shopping items, todos, etc.
3. **Push Notifications** - Include user name in notifications ("milk added by Jake")
4. **Todo Assignment** - Assign todo items to specific users
5. **Activity Log** - Track all user actions with timestamps

## Testing Notes

- PIN field is never exposed in API responses for security
- User IDs are public (needed for assignment features)
- Sessions automatically expire after 30 days
- User tokens should be sent as `X-User-Token` header or in `user_token` cookie
- Admin tokens are still required for user management endpoints
