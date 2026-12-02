# User Management Test Guide

## Setup & Testing Steps

### 1. Initial Login
```
PIN Screen → Enter PIN: 1234
→ Access admin dashboard
```

### 2. Navigate to Users Page
```
Admin Sidebar → Click "Users"
→ See "User Management" page
→ Shows option to "Add User"
```

### 3. Create Test Users
**User 1:**
- Name: `Jake`
- PIN: `5678`

**User 2:**
- Name: `Emma`
- PIN: `9012`

### 4. Verify Users Created
- Table should show both users with:
  - User icon (👤) and avatar color
  - Name
  - PIN in code format
  - Creation date
  - Edit and Delete buttons

### 5. Test User Login (New Shell/Incognito)
```
Clear cookies or use incognito window
PIN Screen → Enter: 5678
→ Should identify as "Jake"
→ Access to app
```

### 6. Test Admin Functions

**Edit User:**
- Click pencil icon next to Jake
- Change name to "Jacob"
- Change PIN to "5679"
- Verify table updates

**Delete User:**
- Click trash icon next to Emma
- Confirm deletion
- Verify Emma no longer appears in table

### 7. Test PIN Variants

| PIN | Expected | Actual |
|-----|----------|--------|
| `0000` | Guest access | ✓ |
| `1234` | Admin access | ✓ |
| `5679` (Jake's new PIN) | Jake login | ✓ |
| `9999` | Guest access | ✓ |

## API Endpoints (Developer Reference)

### List Users
```bash
GET /api/users
Authorization: Bearer <user_token>
Response: [{"id": 1, "name": "Jake", "pin": "5678", "icon": "👤", "color": "#..."}]
```

### Create User (Admin Only)
```bash
POST /api/admin/users
Authorization: Bearer <admin_token>
Body: {"name": "Jake", "pin": "5678", "icon": "👤", "color": "#..."}
Response: {"id": 1, "name": "Jake", ...}
```

### Update User (Admin Only)
```bash
PUT /api/admin/users/1
Authorization: Bearer <admin_token>
Body: {"name": "Jacob", "pin": "5679"}
Response: {"id": 1, "name": "Jacob", ...}
```

### Delete User (Admin Only)
```bash
DELETE /api/admin/users/1
Authorization: Bearer <admin_token>
Response: {"success": true}
```

## Troubleshooting

### "Users" button not appearing
- Clear browser cache (Ctrl+Shift+Delete)
- Reload page (Ctrl+R or Cmd+R)
- Verify logged in as admin (PIN 1234)

### Can't create user
- Verify PIN is exactly 4 digits (0-9)
- Verify name is not empty
- Check browser console for errors (F12)
- Verify admin token is valid

### User not appearing after creation
- Try refreshing the page
- Check browser console (F12) for API errors
- Verify admin permissions (PIN 1234)

### Can't log in with created user PIN
- Verify PIN was saved (edit user to see PIN)
- Try on fresh browser/incognito window
- Check site lock screen is working (test with 0000 first)
- Verify no leading/trailing spaces in PIN

## Expected Behavior Summary

| Action | Before | After |
|--------|--------|-------|
| Admin login | ✓ Works | ✓ Works |
| Guest login | ✓ Works | ✓ Works |
| Access admin | ✓ Works | ✓ Works |
| **User management** | ❌ Not available | ✓ Available |
| **Create user** | ❌ Not possible | ✓ Possible |
| **User login** | ✓ Partial (no UI) | ✓ Full UI + Table |
| **Edit user** | ❌ Not possible | ✓ Possible |
| **Delete user** | ❌ Not possible | ✓ Possible |

## Notes
- All user changes are saved to database immediately
- Deleted users cannot be recovered
- PINs must be unique (error if duplicate attempted)
- User icons and colors are assigned randomly on creation
- Admin PIN (1234) is hardcoded, cannot be changed
