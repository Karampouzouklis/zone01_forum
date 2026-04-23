# Integration Forum Baseline Audit

Reference checklist: [01edu-forum-audit-checklist.md](01edu-forum-audit-checklist.md)

## Overall Assessment

The project is feature-complete and has passed manual browser verification. It is ready for submission.

## Verified From Code And Manual Testing

### Base forum

- registration asks for email and password ✓
- duplicate email and username are rejected ✓
- invalid credentials are rejected ✓
- empty credentials show an error ✓
- passwords are hashed with bcrypt ✓
- sessions exist and are stored in SQLite ✓
- one active session per user is enforced on login ✓
- guests are blocked from creating posts, comments, and reactions ✓
- empty posts and comments are rejected ✓
- posts support one or more categories ✓
- reactions are toggle-safe (cannot like and dislike simultaneously) ✓
- category, created-post, and liked-post filters work correctly ✓
- activity page shows created posts, liked posts, and comments ✓
- HTTP error handling for 400/403/404/500 flows ✓
- SQLite schema with CREATE, INSERT, and SELECT queries ✓
- Docker build succeeds ✓
- Container boots, database initializes, admin bootstraps from env vars ✓
- HTTP redirects to HTTPS inside container ✓
- HTTPS serves correctly inside container ✓

### Authentication add-on

- Google OAuth login implemented ✓
- GitHub OAuth login implemented ✓
- OAuth-created users can create posts, comment, react, and logout ✓
- duplicate OAuth account creation is handled ✓

### Image upload add-on

- PNG, JPEG, GIF uploads supported ✓
- files over 20 MB are rejected with a clear error ✓
- uploaded images persist after navigation and server restart ✓
- post form values are preserved on upload/validation errors ✓

### Moderation add-on

- four roles: guest, user, moderator, admin ✓
- user can request moderator role; admin receives notification ✓
- admin can approve or reject requests; user receives notification ✓
- admin can promote user directly to moderator; user receives notification ✓
- admin can demote moderator; user receives notification ✓
- demoted user can re-request moderator role ✓
- moderator can delete posts and comments ✓
- moderator can report posts and comments; admin receives notification ✓
- admin receives and replies to reports; moderator receives notification ✓
- admin can delete posts and comments ✓
- admin can manage categories ✓

### Security add-on

- HTTPS with TLS 1.2+ and strong cipher suites ✓
- HTTP redirects to HTTPS when certificates are present ✓
- HTTP-only fallback when certificates are absent ✓
- server read/write/idle timeouts configured ✓
- rate limiting: token bucket, 20 req/s, burst 50, per IP ✓
- rate limiting verified: 429 responses observed under concurrent load ✓
- session cookies use UUID tokens ✓
- passwords encrypted with bcrypt ✓

### Advanced features add-on

- notifications for likes, dislikes, and comments on user's content ✓
- real-time notifications via SSE with polling fallback ✓
- activity page: created posts, liked/disliked posts, comments ✓
- posts can be edited and deleted by their author ✓
- comments can be edited and deleted by their author ✓

## Remaining Manual Verification Recommended

- None. All items verified.
