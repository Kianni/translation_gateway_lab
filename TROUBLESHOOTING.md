# Troubleshooting Guide

## Session Cookie Issues

### Problem: "securecookie: the value is too long" Error

**Symptoms:**
- Login fails with `session_save_failed` error
- Cannot access `localhost:8080` - stuck in redirect loop
- Browser shows error: `securecookie: the value is too long`

**Root Cause:**
The session cookie exceeds browser limits (~4KB). This happens when storing large JWT tokens in cookies.

**Solutions:**

#### Quick Fix: Clear Your Session

1. **Clear browser cookies:**
   - Open browser DevTools (F12)
   - Go to Application/Storage → Cookies
   - Delete all cookies for `localhost:8080`
   - Refresh the page

2. **Use the clear endpoint:**
   ```
   http://localhost:8080/ui/clear
   ```
   This will clear the session and redirect you to login.

3. **Manual cookie deletion:**
   - In browser console, run:
   ```javascript
   document.cookie.split(";").forEach(c => {
     document.cookie = c.replace(/^ +/, "").replace(/=.*/, "=;expires=" + new Date().toUTCString() + ";path=/");
   });
   ```

#### Permanent Fix (Already Applied)

The code has been updated to:
- **Not store refresh tokens** in the session (reduces cookie size)
- **Clear sessions on errors** to prevent corrupted state
- **Clear session before new login** attempts

### Rebuild After Code Changes

After code changes, rebuild the container:

```bash
# In WSL
cd ~/translation-gateway-lab
docker compose build translator-api
docker compose up -d translator-api
```

## Login Issues

### Problem: Login with translator1/translator1 doesn't work

**Check:**

1. **Keycloak is running:**
   ```bash
   docker compose ps
   ```
   Should show `keycloak` as `Up (healthy)`

2. **Keycloak is accessible:**
   ```bash
   curl http://localhost:18080/realms/demo/.well-known/openid-configuration
   ```
   Should return JSON configuration

3. **Check Keycloak logs:**
   ```bash
   docker compose logs keycloak | tail -50
   ```

4. **Verify user exists in Keycloak:**
   - Go to: http://localhost:18080
   - Login with admin/admin
   - Navigate to: Realm → demo → Users
   - Check if `translator1` user exists

5. **Check user credentials:**
   - In Keycloak admin, go to user `translator1`
   - Check "Credentials" tab
   - Reset password if needed: `translator1`

6. **Check user roles:**
   - User should have role `translator` in realm roles
   - Go to: Realm → demo → Users → translator1 → Role Mappings
   - Assign `translator` role if missing

### Common Login Errors

| Error | Meaning | Solution |
|-------|---------|----------|
| `session_save_failed` | Cookie too large | Clear cookies, use `/ui/clear` |
| `token_exchange_failed` | OAuth code invalid | Clear session, try again |
| `invalid_state` | OAuth state mismatch | Clear session, try again |
| `missing_code` | No auth code from Keycloak | Check Keycloak logs |
| `missing_verifier` | PKCE verifier missing | Clear session, try again |

## Debugging Steps

### 1. Check Service Health

```bash
# Check all services
docker compose ps

# Check specific service logs
docker compose logs translator-api --tail=100
docker compose logs keycloak --tail=100
docker compose logs nmt-service --tail=100
```

### 2. Test API Endpoints

```bash
# Health check
curl http://localhost:8080/api/health

# Keycloak health
curl http://localhost:18080/health/ready

# NMT service health
curl http://localhost:8001/health
```

### 3. Check Browser Network Tab

1. Open DevTools (F12)
2. Go to Network tab
3. Try to login
4. Check:
   - Status codes (should be 302 redirects, then 200)
   - Request/Response headers
   - Cookie sizes (should be < 4KB)

### 4. Clear Everything and Start Fresh

```bash
# Stop all services
docker compose down

# Remove volumes (WARNING: deletes Keycloak data)
docker compose down -v

# Rebuild and start
docker compose build
docker compose up -d

# Check logs
docker compose logs -f
```

## Session Management

### How Sessions Work

1. **Login Flow:**
   - User visits `/ui/login`
   - Redirected to Keycloak
   - After auth, redirected back to `/ui/callback`
   - Session stores: `access_token`, `user_roles`, `username`

2. **Session Storage:**
   - Uses cookie-based sessions (gin-contrib/sessions)
   - Cookie name: `translation_session`
   - Max age: 24 hours

3. **Session Contents:**
   - `access_token`: JWT token from Keycloak
   - `user_roles`: Array of user roles
   - `username`: User's preferred username
   - `user_logged_in`: Boolean flag

### Session Size Limits

- **Browser cookie limit:** ~4KB per cookie
- **JWT token size:** Typically 500-2000 characters
- **Solution:** Don't store refresh tokens, clear on errors

## Keycloak Configuration

### Check Realm Configuration

1. Access Keycloak Admin: http://localhost:18080
2. Login: `admin` / `admin`
3. Select realm: `demo`
4. Check:
   - **Clients:** `translator-ui` and `translator-api` exist
   - **Users:** `translator1` exists with password `translator1`
   - **Roles:** `translator` role exists in realm roles
   - **User Role Mappings:** `translator1` has `translator` role

### Reset Keycloak

If Keycloak configuration is corrupted:

```bash
# Stop services
docker compose down

# Remove Keycloak volume
docker volume rm translation-gateway-lab_postgres_data

# Restart (will re-import realm)
docker compose up -d
```

## Port Conflicts

If ports are already in use:

```bash
# Check what's using the ports
netstat -tulpn | grep -E ':(8080|18080|8001)'

# Or on Windows
netstat -ano | findstr :8080
netstat -ano | findstr :18080
netstat -ano | findstr :8001
```

Modify `docker-compose.yml` to use different ports if needed.

## Getting Help

1. **Check logs first:**
   ```bash
   docker compose logs --tail=100
   ```

2. **Check service status:**
   ```bash
   docker compose ps
   ```

3. **Clear session and try again:**
   - Visit: http://localhost:8080/ui/clear
   - Or clear browser cookies manually

4. **Restart services:**
   ```bash
   docker compose restart
   ```
