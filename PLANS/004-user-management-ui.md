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
2. Click **Users** under **Manage** in the admin sidebar.

If you are already signed in with the site PIN or a user PIN, open **Admin** and enter the admin PIN.

### User Management

#### Create a User
1. Click "Add User" button
2. Enter a name and a four-digit access PIN, then click **Save**.
3. Use a unique PIN that is different from the site and admin PINs.

#### Edit a User
1. Click the ✏️ pencil icon on any user row
2. Update the name, enter a replacement PIN if needed, and click **Save**.
3. Existing PINs are not displayed. Leave the PIN field blank to keep it unchanged.

#### Delete a User
1. Click the 🗑️ trash icon on any user row
2. Confirm deletion in the confirmation dialog
3. User is permanently deleted

## User Login Flow

Once users are created, they can log in at the site lock screen by entering their PIN:

1. App shows "Enter Access PIN" screen
2. User enters their 4-digit PIN
3. User gains access and is identified as that user
4. The app displays the signed-in user's name in the header. New shopping items and to-dos show **Added by** with the creator's name, and addition notifications identify the creator when known. Existing items and unnamed sessions do not get attribution.

To switch users on the same device, select **Sign out of ChoreQuest** (the door-and-arrow button in the main header), then enter the other user's PIN. From Admin, choose **Back to App** to reach the main header.

### Alexa shopping additions

1. In **Admin → Users**, create a user named exactly `Alexa` with its own four-digit PIN.
2. Set the Alexa Lambda's `CHOREQUEST_PIN` to that user's PIN, not the shared site PIN or admin PIN.
3. Deploy the updated Lambda package. Shopping items added through the skill and their push notifications will show `Alexa` as the creator.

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
  name TEXT NOT NULL UNIQUE,
  pin TEXT NOT NULL,
  icon TEXT,
  color TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### User Identification
- New or updated user PINs are checked for duplicates.
- PIN is used as the site access PIN for that user
- When a user logs in with their PIN, the app identifies them
- Their ID can be used for assignment, notifications, etc.

## Admin PIN vs User PINs

| PIN | Access | Purpose |
|-----|--------|---------|
| `0000` | Site access | Guest access (not identified as specific user) |
| `1234` | Admin panel + Site access | Full admin capabilities |
| User PIN (e.g., `5678`) | Site access + User identification | That specific user logs in |

These are the initial site and admin PINs; configured replacements take precedence. Unrecognized PINs do not unlock the app.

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
