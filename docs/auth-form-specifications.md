# DailyTribe Authentication Forms — Detailed Specifications

## Authentication Modes Supported

### 1. Email/Password (Primary)
- **Flow:** Register → Verify email → Login
- **Fields:** 
  - Register: Full name, email, password, password confirmation
  - Login: email, password
- **Backend:** Laravel Go with Sanctum session authentication
- **Routes:** 
  - `POST /register` → Register controller
  - `POST /login` → Login controller
  - `POST /logout` → Auth logout

### 2. GitHub OAuth (For Developers)
- **Provider:** GitHub OAuth App
- **Scopes:** `read:user`, `user:email`
- **Flow:**
  1. User clicks "Continue with GitHub" on login/register
  2. Redirect to `https://github.com/login/oauth/authorize`
  3. User authorizes app
  4. GitHub redirects back with `code` parameter
  5. Backend exchanges code for access token
  6. Verify user email from GitHub response
  7. Create/login user account
  8. Set session and redirect to dashboard
- **Backend:** Laravel Go with socialiteprovider/github
- **Frontend:** Button with GitHub icon linking to `/auth/github`

### 3. Google OAuth (For All Users)
- **Provider:** Google OAuth 2.0
- **Scopes:** `profile`, `email`
- **Flow:** Same as GitHub OAuth
- **Backend:** Laravel Go with socialiteprovider/google
- **Frontend:** Button with Google icon

## Signup Form (/register)

### Form Fields
| Field | Type | Validation | Error Message |
|-------|------|------------|---------------|
| Full Name | text | required, min 2, max 50 | "Full name is required" |
| Email | email | required, email, unique | "Valid email required", "Email already taken" |
| Password | password | required, min 8, regex | "Password must be at least 8 characters" |
| Password Confirmation | password | required, same as password | "Passwords match" |
| Terms Agreement | checkbox | required | "You must agree to terms" |

### Form Layout
```
+------------------------------------------+
|          Create Account                  |
|------------------------------------------|
|  Full Name:    [ input ]                 |
|              ^ error msg (if invalid)  |
|------------------------------------------|
|  Email:          [ input ]               |
|              ^ error msg (if invalid)  |
|------------------------------------------|
|  Password:       [ input ]               |
|              ^ error msg (if invalid)  |
|------------------------------------------|
|  Confirm Password: [ input ]           |
|              ^ error msg (if invalid)  |
|------------------------------------------|
| [ ] I agree to the terms and conditions|
|              ^ error msg (if unchecked)|
|------------------------------------------|
|          [ Create Account ]              |
|------------------------------------------|
|  Or sign in                              |
|  Continue with GitHub  [icon]            |
|  Continue with Google  [icon]            |
+------------------------------------------+
```

### Form Behavior
- **Submit:** POST `/register` with Inertia `useForm`
- **On success:** Redirect to `/onboarding` with user profile setup
- **On error:** Display inline error messages
- **Social auth buttons:** GitHub and Google OAuth
- **Link to existing:** "Already have an account? Sign In"

### Validation Rules (Go/Laravel)
```go
// Register request validation
Validate(
    "full_name" => "required|min:2|max:50",
    "email" => "required|email|max:255|unique:users,email",
    "password" => "required|min:8|regex:/[A-Z]/", // requires uppercase
    "terms" => "required|accepted"
)
```

## Login Form (/login)

### Form Fields
| Field | Type | Validation | Error Message |
|-------|------|------------|---------------|
| Email | email | required, email | "Valid email required" |
| Password | password | required, min 8 | "Password is required" |

### Form Layout
```
+----------------------------------+
|          Sign In                 |
|----------------------------------|
|  Email:            [ input ]     |
|              ^ error msg (if)  |
|----------------------------------|
|  Password:         [ input ]     |
|              ^ error msg (if)   |
|----------------------------------|
|  [ ] Remember Me                 |
|----------------------------------|
|          [ Sign In ]             |
|----------------------------------|
|  Forgot Password?              |
|  Don't have an account? Sign Up|
|  Continue with GitHub  [icon]    |
|  Continue with Google  [icon]    |
+----------------------------------+
```

### Form Behavior
- **Submit:** POST `/login` with Inertia `useForm`
- **On success:** Redirect to `/onboarding` then `/dashboard`
- **On error:** Display error message banner
- **Remember Me:** Remember session cookie for 30 days
- **Forgot Password:** Link to `/forgot-password`

### Validation Rules
```go
// Login request validation
Validate(
    "email" => "required|email",
    "password" => "required|min:8"
)
```

## OAuth Button Component (Shared)

### GitHub Button
```tsx
<a href="/auth/github" className="flex items-center gap-2 px-4 py-2 bg-white border border-border rounded hover:bg-gray-50 transition-colors">
  <GitHub/> Continue with GitHub
</a>
```

### Google Button
```tsx
<a href="/auth/google" className="flex items-center gap-2 px-4 py-2 bg-white border border-rounded hover:bg-gray-200 transition-colors">
  <Google/> Continue with Google
</a>
```

### Styling (Tailwind)
- **Primary buttons:** bg-primary, text-white
- **Social buttons:** bg-white, border-border, hover:bg-gray-50/200
- **Size:** px-4 py-2, rounded-md
- **Icons:** Lucide-Vue GitHub, Google

## Password Reset Flow

### Forgot Password (/forgot-password)
- **Field:** email
- **Action:** POST `/forgot-password`
- **Behavior:** Send reset link if email exists
- **Message:** "Check your email for password reset instructions"

### Reset Password (/reset-password/{token})
- **Fields:** password, password_confirmation
- **Action:** POST `/reset-password/{token}`
- **Behavior:** Reset password and login user
- **Message:** "Password reset successful! Please sign in."

## Session & Security

### Session Management
- **Driver:** Cookie-based (Sanctum)
- **Duration:** 30 days (configurable)
- **API:** Token-based for mobile/SPA
- **Logout:** `POST /logout` invalidates session

### CSRF Protection
- **Automatic:** Inertia.js adds X-CSRF-Token header
- **Meta tag:** `<meta name="csrf-token" content="{{ csrf_token() }}">`

### Rate Limiting
- **Login:** 10 attempts per minute per IP
- **Register:** 5 attempts per minute per IP
- **Forgot password:** 3 attempts per hour per IP

## Error Messages (User-Facing)

| Scenario | Message |
|----------|---------|
| Email taken | "This email is already registered. Sign in instead." |
| Weak password | "Password must be at least 8 characters and include an uppercase letter." |
| Invalid email | "Please enter a valid email address." |
| Password mismatch | "Password and confirmation do not match." |
| Terms not accepted | "You must agree to the terms and conditions to continue." |
| Login failed | "Invalid email or password. Try again or reset your password." |
| Account locked | "Too many failed attempts. Try again in 5 minutes." |

## Form States

### Loading State
- Button text: "Creating Account..." or "Signing In..."
- Disable submit during form save
- Show spinner icon

### Success State
- Redirect immediately on successful POST
- No success message retained (handled by redirect)

### Error State
- Inline field errors with specific messages
- Top-of-page error banner for server-side errors
- Focus first invalid field on mount

## Accessibility (a11y)

- **Label association:** `<label htmlFor="field">` linked to `<input id="field">`
- **Focus visible:** `focus:ring-2 focus:ring-primary`
- **Reduced motion:** Respect `prefers-reduced-motion` media query
- **Error identification:** Programmatically associated errors with form fields
- **Keyboard navigation:** Tab order logical (name → email → password → confirm → terms → button)
- **Contrast:** Minimum 4.5:1 ratio for text vs background

## Browser Support
- Chrome 100+ (last 2 versions)
- Firefox 100+ (last 2 versions) 
- Safari 15+ (last 2 versions)
- Edge 100+ (last 2 versions)

## Mobile Responsiveness
- Form stacks vertically on <640px (sm screen)
- Buttons full-width on mobile
- Touch targets minimum 44px height
- Keyboard dismisses on submit
- Portrait orientation preferred (PWA config)