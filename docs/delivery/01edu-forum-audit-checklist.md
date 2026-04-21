# 01 Edu Forum Audit Checklist

This checklist condenses the official audit prompts into a practical verification list for development and pre-audit review.

Canonical sources:

- [01edu-forum-sources.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-sources.md)

## Base Forum Audit

### Authentication

- Registration asks for email and password
- Duplicate email or username is rejected
- Wrong credentials are rejected
- Login without credentials shows an error
- Sessions exist
- A login in one browser does not magically authenticate another browser
- Only one active session per user is enforced if that is the chosen implementation
- New posts/comments become visible as expected after refresh

### SQLite

- The codebase includes `CREATE`, `INSERT`, and `SELECT`
- New users are persisted in the database
- New posts are persisted in the database
- New comments are persisted in the database

### Docker

- The project includes Dockerfiles
- Images build successfully
- Containers run successfully
- No obvious unused Docker objects remain from the project flow

### Core Functionality

- Guests cannot create posts
- Guests cannot create comments
- Guests cannot like/dislike posts or comments
- Registered users can create posts
- Empty posts are rejected
- Registered users can create comments
- Empty comments are rejected
- A post can have one category
- A post can have multiple categories
- Registered users can like/dislike posts
- Registered users can like/dislike comments
- Like/dislike counts update correctly
- The same post cannot be both liked and disliked by the same user at the same time
- The logged-in user can see their created posts
- The logged-in user can see their liked posts
- All users can see comment like/dislike counts
- Category filtering behaves correctly
- The server does not crash during normal use
- HTTP methods are appropriate
- Pages work without broken routing
- HTTP 400 is handled
- HTTP 500 is handled
- Only allowed packages are used

### Bonus / Quality Signals

- Passwords are encrypted in storage
- There is a build helper script
- Code quality and tests are present

## Authentication Add-on Audit

- GitHub login works
- Google login works
- OAuth-authenticated users can create posts and log out
- Their content remains visible afterwards
- Duplicate account creation is rejected
- Missing/invalid credentials show errors

## Image Upload Audit

- PNG upload works
- JPEG upload works
- GIF upload works
- Files over 20 MB are rejected with a clear message
- Uploaded images remain visible when revisiting posts

## Moderation Audit

- The project clearly exposes the 4 user roles
- Guests are read-only
- Users can create/comment/react
- Moderator request reaches admin
- Admin can approve moderator request
- Moderator can delete problematic content
- Moderator can report problematic content
- Admin receives moderator reports
- Admin can answer moderator requests/reports
- Admin can demote moderators

## Security Audit

- The forum is served over HTTPS
- TLS/cipher suite configuration is intentional
- Server read/write/idle timeouts are configured
- Rate limiting exists
- Passwords are encrypted in the database
- Session cookies use unique IDs such as UUIDs
- Certificate configuration is not hardcoded beyond recovery
- Only allowed packages are used

## Advanced Features Audit

- Liked posts appear on the activity page
- Disliked posts appear on the activity page
- User comments appear on the activity page with the associated posts
- New posts appear on the activity page
- Notifications appear when another user comments on a post
- Notifications appear when another user likes a post
- Notifications appear when another user dislikes a post
- Posts can be edited
- Comments can be edited
- Posts can be removed
- Comments can be removed

## How To Use This Checklist

- Use it before merging major branches
- Use it when comparing `sofianna`, `makisv2`, or any future baseline branch
- Use it to turn vague “looks done” judgments into explicit pass/fail review
- When a requirement is ambiguous, check the upstream source links first
