# Login Fix - Unified Login Endpoint Registration

## Problem
The frontend's site lock screen was calling `/api/site/login` to submit the initial PIN entry, but this endpoint was not registered in the main router. This caused the PIN submission to fail with a 404 error, making it impossible to log in.

## Root Cause
- **Frontend**: Was calling `/api/site/login` for the initial PIN screen
- **Backend**: 
  - New `UnifiedLogin` handler was created at `/api/login`
  - Old `SiteLogin` handler existed but was not registered
  - Route registration in `main.go` was incomplete

The `SiteLogin` handler was implemented but never added to the route handler registration, so when the frontend tried to POST to `/api/site/login`, it got a 404 response instead of the expected site_token.

## Solution
Registered `/api/site/login` in `main.go` to point to the same `UnifiedLogin` handler as `/api/login`. This provides backward compatibility with the frontend while using the new unified login logic.

### Changes Made
**File**: `main.go`

Added one line after the `/api/login` route:
```go
// Site lock screen (frontend uses this for initial PIN entry)
mux.HandleFunc("POST /api/site/login", handlers.UnifiedLogin)
```

## Login Flow (After Fix)

### 1. User enters PIN at initial screen
- POST to `/api/site/login` with `{"pin": "0000"}` (or any PIN)
- Calls `UnifiedLogin` handler

### 2. UnifiedLogin Handler Logic
```
IF pin == "1234":
    → Grant admin access (site_token + admin_token)
    → Return {"site_token": "...", "admin_token": "...", "type": "admin"}
ELSE IF pin is a valid user PIN in database:
    → Grant user access (site_token + user_token)
    → Return {"site_token": "...", "user_token": "...", "user": {...}, "type": "user"}
ELSE (pin is "0000" or unrecognized):
    → Grant guest access (site_token only)
    → Return {"site_token": "...", "type": "guest"}
```

### 3. Site Lock
- All tokens set as HttpOnly cookies
- `site_token` with 30-day expiration
- Stored in `site_sessions` table in database

### 4. Protected API Calls
- `RequireSitePin` middleware checks for valid `site_token`
- Allows all subsequent API calls once site PIN is validated
- No need to check individual user/admin tokens for general access

## PIN Meanings
| PIN | Result | Tokens |
|-----|--------|--------|
| `0000` | Guest access | `site_token` |
| `1234` | Admin login | `site_token` + `admin_token` |
| User PIN (e.g., `5678`) | That user logged in | `site_token` + `user_token` |

## Testing

### Manual Test
```bash
# Guest access
curl -X POST http://localhost:8080/api/site/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"0000"}'
# Expected: site_token in response and Set-Cookie header

# Admin access
curl -X POST http://localhost:8080/api/site/login \
  -H "Content-Type: application/json" \
  -d '{"pin":"1234"}'
# Expected: site_token + admin_token in response

# Then access protected endpoint
curl -X GET http://localhost:8080/api/todos \
  -H "Cookie: site_token=<token_from_above>"
# Expected: todos list (or error if no data, but NOT 401 unauthorized)
```

### Why This Fixes It
1. Frontend can now successfully POST to `/api/site/login`
2. Receives `site_token` in response and cookie header
3. Browser stores cookie
4. Subsequent requests include cookie automatically
5. `RequireSitePin` middleware validates cookie
6. User can access the app

## Related Code
- `internal/handlers/users.go`: `UnifiedLogin` function (lines 14-120)
- `internal/middleware/auth.go`: `RequireSitePin` middleware
- `internal/db/db.go`: Site session management functions

## Verification
The fix is verified by:
1. ✅ Code builds successfully
2. ✅ `/api/site/login` endpoint is registered
3. ✅ Both `/api/login` and `/api/site/login` use the same handler
4. ✅ `site_token` is created and stored before response is sent
5. ✅ Cookie is set with correct flags (HttpOnly, SameSite=Lax, 30-day expiration)

## Future Considerations
- The old `SiteLogin` function in `api.go` is no longer used and can be removed
- The old `VerifySitePin` function in middleware is no longer used and can be removed
- Frontend could be simplified to use `/api/login` instead of `/api/site/login`
