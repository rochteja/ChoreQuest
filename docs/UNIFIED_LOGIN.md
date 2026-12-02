# Unified Login System

## Overview

The app now uses a **single PIN entry screen** for all authentication. The PIN serves as both the site access gate and user identification:

- **Admin PIN: `0000`** → Grants admin access to manage users
- **User PINs** → Authenticate individual users to use the app

This provides a cleaner UX with just one login screen instead of two.

## Architecture

### New Login Flow

```
Single PIN Entry Screen
        ↓
Is PIN == "0000"?
    ↓ YES              ↓ NO
  Admin Login       Find User by PIN
  Set admin_token     ↓
  Show Admin Panel  Found?
                     ↓ YES        ↓ NO
                  User Login    Invalid PIN
                  Set user_token Error Message
                  Show App
```

## API Endpoints

### Unified Login
```
POST /api/login
Content-Type: application/json

{
  "pin": "0000"
}

Response (Admin): 200 OK
{
  "token": "a1b2c3d4e5f6...",
  "type": "admin"
}

Response (User): 200 OK
{
  "token": "a1b2c3d4e5f6...",
  "type": "user",
  "user": {
    "id": 1,
    "name": "Jake",
    "icon": "user",
    "color": "#3b82f6",
    "created_at": "2026-12-02T10:00:00Z"
  }
}

Response (Invalid): 401 Unauthorized
{
  "error": "invalid pin"
}
```

### Admin Login (Legacy - Still Works)
```
POST /api/auth/login
{
  "pin": "1234"  // old admin PIN
}
```

### User Login (Legacy - Still Works)
```
POST /api/users/login
{
  "user_id": 1,
  "pin": "5678"
}
```

## Middleware Authorization

The app now accepts **either** admin or user authentication for protected routes:

```
Request to /api/todos
    ↓
Has valid admin_token?
    ↓ YES            ↓ NO
  Allow Request    Has valid user_token?
  (Full Admin         ↓ YES            ↓ NO
   Access)         Allow Request    Reject 401
                   (User Access)
```

## Setup Process

### For First-Time Setup

1. **Admin initializes users** (using admin PIN `0000`):
   ```bash
   curl -X POST http://localhost:8080/api/login \
     -H "Content-Type: application/json" \
     -d '{"pin": "0000"}'
   ```
   Response includes admin_token

2. **Admin creates users** (using admin token):
   ```bash
   curl -X POST http://localhost:8080/api/admin/users \
     -H "X-Admin-Token: <admin_token>" \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Jake",
       "pin": "5678",
       "icon": "user",
       "color": "#3b82f6"
     }'
   ```

### For Regular User Login

1. **User enters their PIN** at the unified login screen:
   ```bash
   curl -X POST http://localhost:8080/api/login \
     -H "Content-Type: application/json" \
     -d '{"pin": "5678"}'
   ```
   Response includes user_token and user info

2. **App stores user_token** in cookie or localStorage

3. **All subsequent requests** include the user_token

## Token Usage

### Admin Token
- Header: `X-Admin-Token: <token>`
- Cookie: `admin_token=<token>`
- Access: Admin endpoints (`/api/admin/*`)

### User Token
- Header: `X-User-Token: <token>`
- Cookie: `user_token=<token>`
- Access: User endpoints, shopping lists, todos, etc.

## Security

✅ **Single Entry Point** - Harder to guess second PIN
✅ **Admin PIN Distinct** - `0000` is clearly admin, easy to remember
✅ **User PINs Private** - Each user has their own PIN
✅ **Token-Based** - Sessions expire after 30 days
✅ **No PINs in API** - PIN field never exposed in responses
✅ **Tokens Non-Sequential** - Random 32-hex tokens

## Default Credentials

| Account | PIN | Type |
|---------|-----|------|
| Admin | `0000` | Full admin access |
| (Users created by admin) | (Custom) | User access |

## Migration from Old System

**Old Flow:**
1. Enter site PIN (0000) → site_sessions
2. Select user and enter PIN → user_sessions
3. Use app

**New Flow:**
1. Enter PIN (admin or user) → admin_sessions or user_sessions
2. Use app

The old `/api/site/login`, `/api/site/check`, `/api/site/logout` endpoints still work but are no longer needed.

## Frontend Integration

### Login Page
```javascript
async function login(pin) {
  const response = await fetch('/api/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pin })
  });
  
  if (!response.ok) {
    alert('Invalid PIN');
    return;
  }
  
  const data = await response.json();
  
  if (data.type === 'admin') {
    // Show admin panel
    localStorage.setItem('admin_token', data.token);
    window.location = '/admin';
  } else {
    // Show user app
    localStorage.setItem('user_token', data.token);
    localStorage.setItem('current_user', JSON.stringify(data.user));
    window.location = '/app';
  }
}
```

### API Requests
```javascript
async function apiCall(endpoint, options = {}) {
  const token = localStorage.getItem('admin_token') || 
                localStorage.getItem('user_token');
  
  const headers = {
    'Content-Type': 'application/json',
    'X-Admin-Token': localStorage.getItem('admin_token') || '',
    'X-User-Token': localStorage.getItem('user_token') || '',
    ...options.headers
  };
  
  return fetch(endpoint, {
    ...options,
    headers
  });
}
```

## Testing

### Admin Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"0000"}'
```

### User Login (after creating user with PIN "5678")
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"5678"}'
```

### Invalid PIN
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"9999"}'
# Returns 401 Unauthorized
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| "invalid pin" for admin | Use PIN `0000` |
| User PIN not working | Verify user PIN in `/api/admin/users` |
| Token not being sent | Check localStorage/cookies |
| 401 on API calls | Verify token header or cookie |

## Future Enhancements

1. **PIN Recovery** - Admin can reset user PINs
2. **PIN History** - Don't allow reuse of recent PINs
3. **Multi-Session** - Allow multiple users logged in simultaneously
4. **Biometric** - Add fingerprint/face recognition alongside PIN
5. **Temporary PIN** - Generate one-time PINs for guests
