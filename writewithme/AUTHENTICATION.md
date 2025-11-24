# Authentication System Documentation

## Overview
The authentication system protects all pages except login and signup, requiring users to authenticate before accessing the application.

## How It Works

### 1. **Authentication Middleware** (`pkg/middleware.go`)
- Checks for `session_user` cookie on protected routes
- Verifies the user exists in the system
- Redirects unauthenticated users to login page
- Sets user information in request context for handlers

### 2. **Protected vs Public Routes** (`pkg/routes.go`)
```go
// Public routes (no auth required)
- GET  /login
- POST /login
- GET  /signup
- POST /signup

// Protected routes (auth required)
- GET  /           (home)
- GET  /about
- GET  /logout
```

### 3. **Session Management**
- Sessions stored in secure HTTP-only cookies
- Cookie name: `session_user`
- Expiration: 1 hour (3600 seconds)
- Cleared on logout

### 4. **User Flow**

#### First Visit (Not Logged In)
1. User visits `/writewithme/api/v1/`
2. Middleware detects no session cookie
3. Redirects to `/writewithme/api/v1/login`

#### Login
1. User fills login form
2. POST to `/login` with username and password
3. Server validates credentials with bcrypt
4. On success: Sets session cookie and redirects to home
5. On failure: Redirects back to login with error message

#### Signup
1. User fills signup form
2. POST to `/signup` with user details
3. Server validates and creates user account
4. Password hashed with bcrypt
5. On success: Sets session cookie and redirects to home
6. On failure: Redirects back to signup with error message

#### Logout
1. User clicks logout link
2. GET `/logout`
3. Server clears session cookie
4. Redirects to login page

### 5. **Navigation Bar Behavior**
The navbar dynamically changes based on authentication status:

**Not Logged In:**
- Home (hidden - redirects to login)
- About (hidden - redirects to login)
- Login (visible)
- Sign Up (visible)

**Logged In:**
- Home (visible)
- About (visible)
- Welcome, {username} (displayed)
- Logout (visible)

### 6. **Helper Functions**

```go
// Get current user from context
user, ok := getCurrentUser(c)

// Get current username from context
username, ok := getCurrentUsername(c)
```

## Security Features

✅ **HTTP-Only Cookies** - JavaScript cannot access session cookies
✅ **Password Hashing** - Bcrypt with default cost (10)
✅ **Session Validation** - Checks user existence on every request
✅ **Automatic Redirect** - Logged-in users can't access login/signup
✅ **Clean Logout** - Proper cookie cleanup

## Future Enhancements

🔲 Database-backed sessions (instead of in-memory)
🔲 Session expiration tracking
🔲 Remember me functionality
🔲 CSRF protection
🔲 Rate limiting on login attempts
🔲 Password reset via email
🔲 Two-factor authentication (2FA)
🔲 OAuth integration (Google, GitHub)
🔲 Session management dashboard
🔲 Secure cookies in production (HTTPS)

## Testing the Authentication

### 1. Start the server
```bash
cd cmd
go run .
```

### 2. Test Flow
1. Visit `http://localhost:8080/writewithme/api/v1/`
   - Should redirect to login page

2. Try to access about page
   - Visit `http://localhost:8080/writewithme/api/v1/about`
   - Should redirect to login page

3. Create an account
   - Go to signup page
   - Fill in form and submit
   - Should redirect to home page with navbar showing username

4. Navigate around
   - Click on About - should work
   - Click on Home - should work
   - Navbar shows "Welcome, {username}" and Logout

5. Logout
   - Click Logout link
   - Should redirect to login with success message
   - Try accessing home - should redirect to login

6. Login again
   - Use the credentials you created
   - Should redirect to home page

### 3. Test Edge Cases
- Try accessing protected pages without login
- Try accessing login page while logged in (should redirect to home)
- Clear cookies manually and try to access pages
- Use invalid credentials

## Configuration

In production, update `config.json` to enable secure cookies:

```json
{
  "is_production": true
}
```

And update the cookie settings in handlers:
```go
// In production, set Secure flag to true
c.SetCookie("session_user", username, 3600, "/", "", true, true)
//                                                      ^^^^
//                                                    Secure flag
```

## Troubleshooting

### Issue: "Cannot access any pages"
- Check if you created an account
- Check browser cookies (should have `session_user`)
- Check logs for errors

### Issue: "Redirect loop"
- Clear browser cookies
- Check if middleware is properly configured

### Issue: "Session expires too quickly"
- Increase cookie expiration time (currently 3600 seconds = 1 hour)

### Issue: "Password incorrect but I know it's right"
- Check for extra spaces in username/password
- Usernames and passwords are case-sensitive
