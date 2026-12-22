# DailyTribe Onboarding Screen — User Information Requirements

## Overview

After successful registration or login, users must complete onboarding before accessing the dashboard. This screen collects essential profile information to personalize the DailyTribe experience, recommend tribes, and configure verification settings.

## Required User Fields

### 1. Full Name
- **Purpose:** Display name throughout the app (tribe feed, pact posts, comments)
- **Validation:**
  - Minimum 2 characters
  - Maximum 50 characters
  - Must contain at least one non-whitespace character
  - Unicode supported (supports international names)
- **Error Message:** "Full name must be at least 2 characters"
- **Example:** "Alex Johnson", " María García", "山田 太郎"
- **Display:** Shown on user profile, tribe member lists, pact invitations

### 2. Username (Handle)
- **Purpose:** Unique identifier for mentions (@username), URL slug, and display in compact contexts
- **Validation:**
  - 3-30 characters
  - Lowercase letters, numbers, hyphens, underscores only
  - Must start with a letter
  - Must be unique in the system
  - No spaces allowed
- **Error Message:** "Username must be 3-30 characters, lowercase letters, numbers, hyphens, or underscores"
- **Unique Check:** Real-time validation against existing usernames
- **Example:** "alexj", "maria-g", "code_lover_123"
- **Display:** `@alexj` in mentions, `/u/alexj` in profile URL

### 3. Profile Picture (Avatar)
- **Purpose:** Visual identity in tribe feed, comments, profile page
- **Validation:**
  - File types: JPEG, PNG, WebP, GIF
  - Maximum file size: 2MB
  - Minimum dimensions: 200x200 pixels
  - Maximum dimensions: 2048x2048 pixels
  - Aspect ratio: 1:1 preferred
- **Error Message:** "Invalid image file. Please upload a JPEG, PNG, or WebP file under 2MB."
- **Processing:**
  - Resize to 512x512 pixels (square crop)
  - Generate thumbnail variants (128x128, 64x64) for performance
  - Apply slight circular mask for rounded display
  - Store both original and processed versions
- **Default Avatars (if user skips):**
  - Initials avatar (first letter of first + last name, color from design palette)
  - Generic silhouette placeholder
- **Example:** "users/alexj/avatar.png" with fallback to initials

### 4. Goal Interest (Primary Objective)
- **Purpose:** Personalize tribe recommendations, daily challenges, and content priority
- **Validation:** Required - must select one option
- **Options:**
  - **Coding & Development** - Software projects, GitHub contributions, code reviews
  - **Running & Fitness** - Running, gym workouts, outdoor activities, Strava integration
  - **Reading & Writing** - Books, articles, blog posts, knowledge sharing
  - **Languages & Culture** - Language learning, cultural exchange, practice partners
- **Error Message:** "Please select your primary goal interest"
- **Display:** Filters tribe suggestions, sets default challenge types, prioritizes verification methods

### 5. Tribe Selection (Optional)
- **Purpose:** Pre-join a community (can be done later)
- **Validation:** Optional - user can skip or select one
- **Options (3 tribes):**
  - **Coders Collective** - $2,500 stake, 42 members, 30-day challenges, GitHub proof
  - **Runners Tribe** - $1,200 stake, 28 members, 14-day challenges, Strava proof
  - **Polyglots** - $800 stake, 15 members, 21-day challenges, photo/translation proof
- **Default:** No tribe selected (user can join later from Dashboard)
- **Display:** Tribe badge on profile, suggestions on dashboard

### 6. Timezone (Optional)
- **Purpose:** Display "last seen" in local time, schedule tribe events
- **Validation:** Optional - can skip (defaults to UTC)
- **Format:** IANA timezone identifier (e.g., "America/New_York", "Europe/London", "Asia/Tokyo")
- **Examples:** "America/Los_Angeles", "UTC", "Asia/Shanghai"
- **Display:** Shown on profile, used for "active now" indicators

### 7. Consent & Preferences
- **Purpose:** Legal compliance and personalization
- **Required Selections:**
  - [ ] I agree to the Terms of Service
  - [ ] I agree to the Privacy Policy
  - [ ] Allow push notifications (optional toggle)
  - [ ] Share activity to tribe feed (optional toggle)

## Form Layout (Mobile-First)

```
+------------------------------------------------------+
|          Welcome back, [Full Name]!                 |
|          Complete your profile                      |
+------------------------------------------------------+
|  1. Full Name                        [ input ]     |
|     ^ error msg (if invalid)                        |
+------------------------------------------------------+
|  2. Username                          [ input ]     |
|     ^ error msg (if invalid, real-time check)     |
+------------------------------------------------------+
|  3. Profile Picture          [ Browse ]            |
|     ^ error msg (if invalid file type/size)       |
+------------------------------------------------------+
|  4. Goal Interest              [ selection ]       |
|     □ Coding & Development                          |
|     □ Running & Fitness                             |
|     □ Reading & Writing                             |
|     □ Languages & Culture                           |
|     ^ error msg (if not selected)                  |
+------------------------------------------------------+
|  5. Join a Tribe (optional) [ select ]             |
|     □ Coders Collective  - $2,500 stake, 42 members  |
|     □ Runners Tribe    - $1,200 stake, 28 members  |
|     □ Polyglots        - $800 stake, 15 members    |
|     □ Skip for now                                 |
+------------------------------------------------------+
|  6. Timezone                                   [ select ]  |
|     □ UTC                      □ America/...       |
+------------------------------------------------------+
|                                       [ ] Allow push notifications |
|                                       [ ] Share activity to tribe feed |
+------------------------------------------------------+
|                          [ Complete Onboarding ]    |
+------------------------------------------------------+
|  Already have a profile? <a href="/dashboard">Skip</a> |
+------------------------------------------------------+
```

## Visual Design Specifications

### Color Usage
- **Primary actions:** bg-primary, text-white (Complete Onboarding button)
- **Input backgrounds:** bg-white, border-border
- **Error states:** border-red-500, bg-red-100, text-red-800
- **Success states:** border-green-500, bg-green-50
- **Disabled/optional:** text-muted-foreground, opacity-50

### Typography
- **Labels:** text-sm font-medium text-text (uppercase tracking-wide)
- **Input text:** text-base text-text
- **Placeholder text:** text-sm text-muted-foreground
- **Error messages:** text-sm text-red-800
- **Section dividers:** border-t border-border my-4

### Spacing & Sizing
- **Form container:** max-w-md, p-8, rounded-xl, shadow-sm
- **Input height:** h-12, px-3, py-1 (Tailwind v4)
- **Button height:** h-10, px-4, py-2
- **Gap between fields:** 6-8 units (Tailwind gap-6)
- **Max width:** Centered, no wider than 400px on desktop

### Touch Targets (Mobile)
- **Minimum 44px height** for all tap targets
- **Input padding:** at least 8px vertical
- **Button minimum:** 44x44px
- **Select minimum:** 44px height with dropdown arrow

## Input Component Specifications

### Full Name Input
```tsx
<input
  type="text"
  id="full_name"
  placeholder="Your full name"
  value={data.full_name || ""}
  onChange={(e) => setFullName(e.target.value)}
  required
  className="w-full rounded border border-border px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary"
/>
```

### Username Input (with real-time availability check)
```tsx
<input
  type="text"
  id="username"
  placeholder="choose a handle"
  value={data.username || ""}
  onChange={(e) => setUsername(e.target.value)}
  required
  className="w-full rounded border border-border px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary"
  maxLength={30}
  inputMode="username"
/>
```
- **Real-time validation:** Show "Checking..." while validating, "Username available" or "Username taken"
- **Debounced:** 500ms after user stops typing

### Profile Picture Upload
```tsx
<div className="relative">
  <input
    type="file"
    id="profile_picture"
    accept="image/jpeg, image/png, image/webp"
    className="hidden"
    onChange={(e) => handleImageUpload(e.target.files[0])}
  />
  <button
    type="button"
    className="w-full h-48 rounded border-2 border-border hover:border-primary flex items-center justify-center cursor-pointer"
  >
    <span>Add profile picture</span>
    <svg className="absolute -top-1 -right-1 w-5 h-5" />
  </button>
  {previewUrl && (
    <img
      src={previewUrl}
      alt="Preview"
      className="w-full h-48 rounded object-cover"
    />
  )}
  {defaultAvatar && (
    <div className="absolute inset-0 flex items-center justify-center">
      <span className="text-2xl font-bold">{initials}</span>
    </div>
  )}
</div>
```
- **Preview:** Instant preview after file selection (using FileReader)
- **Drag & drop:** Supported (fallback to browse button)
- **Size display:** "2.3 MB" shown below preview if over 1MB
- **Default:** Initials avatar shown if user skips

### Goal Interest Buttons (Toggle Selection)
```tsx
<div className="grid grid-cols-2 gap-2">
  {interests.map(interest => (
    <button
      key={interest}
      type="button"
      onClick={() => setSelectedInterest(interest)}
      className={`w-full rounded border border-${
        selectedInterest === interest ? "primary" : "border"} px-4 py-2 text-sm font-medium ${
        selectedInterest === interest ? "bg-primary text-white" : "text-primary hover:bg-primary/10"`
      }`}
    >
      {interest}
    </button>
  ))}
</div>
```
- **Visual state:** Active button has bg-primary with white text
- **Keyboard accessible:** Focusable, Enter/Space to select
- **Lazy loading:** Only load interest options that user hasn't selected

### Tribe Select Dropdown
```tsx
<select
  value={selectedTribe || ""}
  onChange={(e) => setSelectedTribe(e.target.value)}
  className="w-full rounded border border-border px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary"
>
  <option value="">Skip for now</option>
  <option value="coders">Coders Collective - $2,500 stake, 42 members</option>
  <option value="runners">Runners Tribe - $1,200 stake, 28 members</option>
  <option value="polyglots">Polyglots - $800 stake, 15 members</option>
</select>
```

### Timezone Select
```tsx
<select
  value={timezone || "UTC"}
  onChange={(e) => setTimezone(e.target.value)}
  className="w-full rounded border border-border px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary"
>
  <option value="UTC">UTC</option>
  <option value="America/New_York">Eastern Time (US & Canada)</option>
  <option value="America/Los_Angeles">Pacific Time (US & Canada)</option>
  <option value="Europe/London">London</option>
  <option value="Europe/Paris">Paris</option>
  <option value="Asia/Tokyo">Tokyo</option>
  <option value="Asia/Shanghai">Beijing</option>
</select>
```

## Validation & Error Handling

### Field-Level Validation

| Field | Required | Rules | Error Message |
|-------|----------|-------|---------------|
| Full Name | ✅ | min:2, max:50 | "Full name must be at least 2 characters" |
| Username | ✅ | 3-30 chars, `/^[a-z][a-z0-9_-]*$/`, unique | "Username must be 3-30 characters, lowercase letters, numbers, hyphens, or underscores" |
| Profile Pic | ❌ | if provided: JPEG/PNG/WebP, <2MB, 200x200 min | "Invalid image file. Please upload a JPEG, PNG, or WebP file under 2MB." |
| Goal Interest | ✅ | one of: coding, running, reading, languages | "Please select your primary goal interest" |
| Timezone | ❌ | IANA format if provided | "Please enter a valid timezone" |

### Real-Time Validation

1. **Username:**
   - Show "⏳ Checking..." after user stops typing for 500ms
   - Show "✅ Username available" if not taken
   - Show "❌ Username taken" if already exists
   - Disable form submit until username is available

2. **Profile Picture:**
   - Show file size after selection
   - Show format validation immediately
   - Hide "Browse" button if file type invalid

### Form-Level Validation

- **Submit prevention:** `onSubmit` checks all fields valid before POST
- **Loading state:** Button shows "Completing Onboarding..." when posting
- **Error display:** Top-of-page banner + inline field errors
- **Focus management:** First invalid field focused on error display

### Success Response Handling

```json
{
  "status": "redirect",
  "redirect": "/dashboard"
}
```

- **Action:** `useNavigate('/dashboard')` immediately
- **State:** Clear all form state, show transient success message (3 seconds)
- **Persistence:** Keep username/full_name in localStorage for autofill next time

### Error Response Handling

```json
{
  "message": "Validation failed: [field] [reason]"
}
```

- **Action:** Set error state, scroll to first error
- **Display:** Banner: "⚠️ Please fix the errors below"
- **Field errors:** Inline under each invalid field
- **Focus:** Auto-focus first invalid input

## Accessibility (a11y)

### Keyboard Navigation
- **Tab order:** full_name → username → profile_picture → goal_interests → tribe → timezone → consent → submit
- **Skip links:** "Skip to main content" at top of page
- **Focus ring:** `focus:ring-2 focus:ring-primary` on all interactive elements
- **Button semantics:** `<button type="submit">` for form, not `<a>` disguised as button

### Screen Reader Support
- **Labels:** `<label htmlFor="field">` associated with each `<input id="field">`
- **Error announcements:** `aria-describedby` linking errors to inputs
- **Role:** `<form role="form">` or native `<form>`
- **Live region:** `<div role="alert" aria-live="polite">` for real-time validation messages

### Reduced Motion
- **Respect `prefers-reduced-motion`:** No automatic image transitions, no animated spinners
- **Static previews:** Profile picture preview updates instantly, no fade-in/out
- **Button transitions:** Only color changes, no width/height animations

### Contrast Ratios
- **Text vs background:** Minimum 4.5:1 (AA for normal text, AAA for large text)
- **Input border vs background:** 3:1 minimum (focus ring: 3:1 against disabled state)
- **Error text vs background:** 3:1 minimum (but color + icon pattern for distinction)

## Mobile Responsiveness

### Breakpoints
- **< 640px (sm):** Full name stacks above username, goal interest buttons switch to 1-column, tribe select full width, timezone hidden by default (use device timezone)
- **640px - 768px (md):** Two-column layout for goal interests (2 per row), profile picture preview smaller
- **> 768px (lg):** Full layout as designed, profile picture preview larger

### Touch Adjustments
- **Tap targets:** Minimum 48px height on mobile
- **Swipe gestures:** No swipe actions needed (form is linear)
- **Keyboard:** Auto-show on `<input focus` on mobile Safari
- **Dismiss:** "Done" key on keyboard submits form or moves to next field

### Portrait/Landscape (PWA)
- **Portrait (default):** Full form, vertical scroll if needed
- **Landscape:** Form scales down, may hide timezone/select if screen < 480px wide
- **Orientation lock:** App prefers portrait (configured in vite.config.ts), but onboarding works in either orientation

## Browser Support

| Browser | Minimum Version | Notes |
|---------|----------------|-------|
| Chrome | 100+ | Full features, File API, WebP support |
| Firefox | 100+ | Full features, some WebP fallback |
| Safari | 15+ | Full features, prefers-reduced-motion support |
| Edge | 100+ | Chrome compatibility mode |

## Internationalization (i18n)

### Supported Languages (initial launch)
- **English** (default)
- **Spanish** (es)
- **French** (fr)
- **Portuguese** (pt)
- **Chinese Simplified** (zh-CN)

### Translation Keys (example)
- `onboarding.full_name`: "Full Name"
- `onboarding.username`: "Username"
- `onboarding.profile_picture`: "Profile Picture"
- `onboarding.goal_interest`: "Goal Interest"
- `onboarding.tribe_selection`: "Join a Tribe (optional)"
- `onboarding.timezone`: "Timezone"
- `onboarding.consent`: "I agree to..."
- `onboarding.submit`: "Complete Onboarding"
- `onboarding.already_have`: "Already have a profile? Skip"

### Date/Time Formats
- **Relative:** "Active 2 hours ago", "Yesterday", "January 15"
- **Absolute:** "January 15, 2024, 2:30 PM" (user's local time)
- **Timezone conversion:** All timestamps stored UTC, displayed in user's timezone

## Privacy & Data Handling

### Data Collected (Stored in PostgreSQL)
- `full_name` - varchar(50), not null
- `username` - varchar(30), unique, not null
- `avatar_url` - varchar(255), nullable (path to processed image)
- `goal_interest` - varchar(20), not null (coding/running/reading/languages)
- `tribe_id` - bigint, nullable (FK to tribes table)
- `timezone` - varchar(50), default 'UTC'
- `updated_at` - timestamp, auto-updated

### Data Not Collected (Optional)
- Phone number (not required for MVP)
- Website URL (not required for MVP)
- Bio/description (added later in profile edit)
- Payment information (handled separately for stakes)

### Data Retention
- **Onboarding data:** Kept for active session + 30 days if user doesn't complete
- **Profile data:** Kept indefinitely, editable anytime from `/settings`
- **Analytics:** Anonymous usage tracking (opt-out via consent toggle)

### GDPR/CCPA Considerations
- **Consent checkboxes** must be unchecked by default (user opt-in)
- **Privacy link** accessible from footer on onboarding screen
- **Data export:** User can request their data from settings page
- **Data deletion:** User can reset profile (clear avatar, change goals) without account deletion

## Error Scenarios & Recovery

### Scenario: User leaves fields blank
- **Behavior:** Inline errors appear under empty required fields
- **Recovery:** User fills fields, form becomes submit-enabled
- **Message:** "Please fill in all required fields"

### Scenario: Username already taken
- **Behavior:** Real-time validation shows "Username taken", form disables submit
- **Recovery:** User chooses different username (3 attempts before cooldown)
- **Message:** "This username is already taken. Choose another."

### Scenario: Image too large
- **Behavior:** User prompted to select smaller image or compress
- **Recovery:** User re-selects image, preview updates
- **Message:** "Image must be under 2MB. Please select a different file."

### Scenario: Goal interest not selected
- **Behavior:** Submit button disabled, error banner shown
- **Recovery:** User selects one of 4 options, submit enables
- **Message:** "Please select your primary goal interest"

### Scenario: Network error during submit
- **Behavior:** Show "⚠️ Something went wrong. Please try again."
- **Recovery:** User can retry (no double-submit prevention needed if form state cleared)
- **Message:** "Network error. Retry" + "Retry" button

### Scenario: User closes browser during onboarding
- **Behavior:** Form state not persisted (session-only)
- **Recovery:** User starts over from login/register on next visit
- **Optional:** LocalStorage persistence (username only, with user permission)

## Related Documentation

- `docs/UI_SCREEN_FLOW_ARCHITECTURE.md` - Full screen flow overview
- `docs/auth-form-specifications.md` - Auth form field specs (login/register)
- `docs/color-palette.md` - Design token specifications
- `api/verify-service.go` - Verification microservice (goal interest affects verification method)
- `go/laravel-go/app/models/user.go` - User model with profile fields
- `frontend/src/components/` - Reusable UI components (Input, Button, Select, etc.)

## Acceptance Checklist

- [ ] Full name input accepts 2-50 characters, shows error if invalid
- [ ] Username input: 3-30 chars, lowercase + numbers + hyphens/underscores, real-time availability check
- [ ] Profile picture: upload JPEG/PNG/WebP, <2MB, 200x200 min, preview, default avatar if skipped
- [ ] Goal interest: 4 options, one must be selected, visual active state
- [ ] Tribe selection: 3 options + "Skip for now", optional
- [ ] Timezone: IANA format select, defaults to UTC if skipped
- [ ] Consent: ToS + Privacy Policy checkboxes, required
- [ ] Push notification consent: optional toggle
- [ ] Share to tribe feed: optional toggle
- [ ] Submit: disables during POST, shows loading state, redirects to `/dashboard` on success
- [ ] Error: inline field errors + top banner, focus to first error
- [ ] Accessibility: focus visible, screen reader labels, reduced motion respected, 4.5:1 contrast
- [ ] Mobile: touches 48px min, vertical stack <640px, horizontal layout >768px
- [ ] PWA: works in portrait/landscape, theme_color #CFF240 respected
- [ ] Browser: Chrome/Firefox/Safari/Edge last 2 versions
- [ ] i18n: English default, translation keys ready for ES/FR/PT/ZH