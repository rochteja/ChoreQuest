# User Management Feature

## Overview
Added a complete user management page to the admin section. Admins (PIN 1234) can now:
- Create new users with custom PINs
- View all users in a table with creation dates
- Edit user information (name and PIN)
- Delete users

## How It Works

### Admin Access
1. Log in with PIN `1234` (admin PIN)
2. Click "⚙️ Settings" to access admin section
3. Click "Users" in the left navigation

### User Management

#### Create a User
1. Click "Add User" button
2. Enter user name in the prompt
3. Enter a 4-digit PIN for the user
4. User is created and appears in the list

#### Edit a User
1. Click the ✏️ pencil icon on any user row
2. Update the user name in the first prompt
3. Update the 4-digit PIN in the second prompt
4. Changes are saved

#### Delete a User
1. Click the 🗑️ trash icon on any user row
2. Confirm deletion in the confirmation dialog
3. User is permanently deleted

## User Login Flow

Once users are created, they can log in at the site lock screen by entering their PIN:

1. App shows "Enter Access PIN" screen
2. User enters their 4-digit PIN
3. User gains access and is identified as that user
4. User can be assigned to todos, chores, etc.
5. Push notifications can attribute actions to that user

## Technical Details

### Backend (Already Implemented)
- **GET /api/users** - List all users
- **POST /api/admin/users** - Create user (admin only)
- **PUT /api/admin/users/{id}** - Update user (admin only)
- **DELETE /api/admin/users/{id}** - Delete user (admin only)
- **GET /api/users/me** - Get current logged-in user

### Database Schema
```sql
CREATE TABLE users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  pin TEXT NOT NULL UNIQUE,
  icon TEXT,
  color TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### User Identification
- Each user has a unique PIN (1-9999)
- PIN is used as the site access PIN for that user
- When a user logs in with their PIN, the app identifies them
- Their ID can be used for assignment, notifications, etc.

## Admin PIN vs User PINs

| PIN | Access | Purpose |
|-----|--------|---------|
| `0000` | Site access | Guest access (not identified as specific user) |
| `1234` | Admin panel + Site access | Full admin capabilities |
| User PIN (e.g., `5678`) | Site access + User identification | That specific user logs in |

## Files Modified
- `templates/index.html` - Added Users nav button and page container
- `static/js/app.js` - Added loadAdminUsers to loaders
- `static/js/admin-users.js` - New file with user management UI

## Future Enhancements
- Add user role management (read-only, can assign, can manage users, etc.)
- Add activity log to track which user did what
- Add bulk import/export of users
- Add user deactivation (soft delete)
- Add password management for users
- Add user preferences (theme, notifications, etc.)
