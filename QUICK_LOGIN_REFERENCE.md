# Quick Login Reference

## Single PIN Entry - That's It! 🔐

### Admin Access
```bash
PIN: 0000
→ Admin panel to manage users
```

### User Access
```bash
PIN: <custom PIN>
→ User app (shopping lists, todos, etc.)
```

## API Call

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"0000"}'  # or user PIN like "5678"
```

## Response

**Admin:**
```json
{
  "token": "a1b2c3d4...",
  "type": "admin"
}
```

**User:**
```json
{
  "token": "a1b2c3d4...",
  "type": "user",
  "user": {
    "id": 1,
    "name": "Jake",
    "icon": "user",
    "color": "#3b82f6"
  }
}
```

**Invalid:**
```json
{
  "error": "invalid pin"
}
```

## Use Token in Requests

```bash
# Admin
-H "X-Admin-Token: a1b2c3d4..."

# User
-H "X-User-Token: a1b2c3d4..."

# Or in cookies
Cookie: admin_token=a1b2c3d4...
Cookie: user_token=a1b2c3d4...
```

## Setup Example

```bash
# 1. Admin logs in
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"0000"}' \
  -c admin_cookies.txt

# Save the token from response
ADMIN_TOKEN="<token_from_response>"

# 2. Admin creates user
curl -X POST http://localhost:8080/api/admin/users \
  -H "X-Admin-Token: $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jake",
    "pin": "5678",
    "icon": "user",
    "color": "#3b82f6"
  }'

# 3. User logs in
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"5678"}' \
  -c user_cookies.txt

# 4. Use app with user token
curl http://localhost:8080/api/todos \
  -b user_cookies.txt
```

## Default Credentials

| Account | PIN | Type |
|---------|-----|------|
| Admin | `0000` | Full admin access |
| Any User | Custom | User-specific access |

## That's All!

- **One login screen** ✅
- **Admin PIN to manage** ✅
- **User PINs to access** ✅
- **Simple and clean** ✅
