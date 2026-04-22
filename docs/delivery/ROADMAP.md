# Forum Roadmap And Remaining Work

This document tracks:

- what is already built
- what appears built but still needs manual verification
- what is likely buggy or incomplete
- what is optional, bonus, or still a product decision

References:

- [01edu-forum-scope.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-scope.md)
- [01edu-forum-audit-checklist.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-audit-checklist.md)
- [integration-forum-baseline-audit.md](/home/uadmin/zone01/forum/docs/delivery/integration-forum-baseline-audit.md)

## How To Read This

- `Required`: needed for subject compliance, audit reliability, or core functionality
- `Bonus`: not required by the subject, but useful if time allows
- `Open question`: product or UX decision that should be settled before implementation changes

## Current Status Summary

### Base forum

- Implemented in code:
  - registration and login
  - sessions
  - posts and comments
  - categories
  - likes/dislikes
  - filters
  - SQLite persistence
  - Docker support
  - HTTP error handling paths
- Still needs manual verification:
  - some browser UX paths
  - like/dislike visual persistence
  - full end-to-end post/image behavior

### Authentication add-on

- Implemented in code:
  - Google OAuth
  - GitHub OAuth
  - optional provider enablement based on configured keys
- Still needs manual verification:
  - full provider callback flows
  - expected behavior of provider-created accounts

### Image upload add-on

- Implemented in code:
  - MIME restriction to JPEG/PNG/GIF
  - 20 MB limit
  - post image field and rendering
- Confirmed/fixed in repo setup:
  - `web/static/uploads/` now exists and runtime files are ignored there
- Still needs manual verification:
  - full browser upload lifecycle and later display after refresh/restart

### Moderation add-on

- Implemented in code:
  - guest/user/moderator/admin roles
  - moderator requests
  - reports
  - admin and moderator actions
- Still needs manual verification:
  - end-to-end browser/admin flows

### Security add-on

- Implemented in code:
  - HTTPS
  - TLS config
  - timeouts
  - rate limiting
  - password hashing
  - UUID session tokens
- Still needs manual verification:
  - browser trust expectations and final local-dev workflow
  - cookie/storage inspection in browser tools

### Advanced features add-on

- Implemented in code:
  - notifications
  - activity page
  - post/comment edit
  - post/comment delete
- Still needs manual verification:
  - activity and notification flows under real usage

## Requirements Coverage Snapshot

This is the higher-level answer to “have we checked the forum and all add-ons?”

### Confirmed in code or runtime

- Base forum structure exists
- Authentication add-on exists
- Image upload code exists
- Moderation code exists
- Security code exists
- Advanced features code exists
- Docker image build works
- Docker Compose startup works
- HTTPS endpoint responds
- first registered user becomes admin on a fresh DB
- initial categories are seeded

### Not fully confirmed yet

- every audit item in browser-driven flows
- every UI detail such as reaction color persistence
- full image-upload lifecycle behavior
- whether browser certificate recognition meets your expected addon interpretation

### Important distinction

- “Implemented in code” is not the same as “fully audited in real use”
- the roadmap below focuses only on what still needs work or confirmation

## Highest Priority

### 1. Re-verify image upload persistence after the uploads-folder fix

- Priority: High
- Type: Required
- Area: `forum-image-upload`
- Why it matters:
  - The subject requires uploaded images to be visible when the post is viewed later.
  - This add-on should be considered done only after a browser check confirms uploads still render after refresh and restart.
- Current status:
  - the missing uploads directory issue has been fixed by creating `web/static/uploads/`
  - runtime uploads are ignored in that folder via [web/static/uploads/.gitignore](/home/uadmin/zone01/forum/web/static/uploads/.gitignore)
- Remaining check:
  - confirm PNG, JPEG, and GIF uploads persist and render correctly in real use

### 2. Preserve post form values after create-post errors

- Priority: High
- Type: Required for usability, not explicitly a subject requirement
- Area: post creation UX
- Why it matters:
  - Current testing notes say title and content disappear after a failed post.
  - This makes validation and upload errors frustrating.
- Evidence:
  - [web/templates/create_post.html](/home/uadmin/zone01/forum/web/templates/create_post.html) does not repopulate `title`, `content`, or selected categories
  - [internal/post/handler.go](/home/uadmin/zone01/forum/internal/post/handler.go) returns error views without repopulating fields
- Suggested fix:
  - re-render the form with submitted values and selected categories

### 3. Add a proper bootstrap and mock-data workflow

- Priority: High
- Type: Bootstrap required, mock data bonus
- Area: initial setup
- Why it matters:
  - The forum should be easy to initialize from scratch.
  - You want both essential initial data and optional demo/mock content.
- Verified current behavior:
  - categories are seeded from [internal/db/migrations/schema.sql](/home/uadmin/zone01/forum/internal/db/migrations/schema.sql)
  - the first registered user becomes admin on a fresh DB
  - the current DB already shows this behavior (`local` user with role `admin`)
- Remaining work:
  - define a clean initial setup flow
  - decide whether the admin user should still be created via first registration, or via a dedicated bootstrap mechanism
  - add optional mock/demo data generation for users, posts, and comments

## Required Manual Verification Before Calling The Project Fully Done

### 4. Full OAuth callback verification

- Priority: High
- Type: Required if the authentication add-on is included
- Area: `forum/authentication`
- Why it matters:
  - Redirects are now correctly formed, but the full round-trip still needs browser verification.
- Check:
  - Google login completes successfully
  - GitHub login completes successfully
  - provider-created users can create posts/comments/react/logout
  - provider-created content remains visible

### 5. Full image upload verification in browser

- Priority: High
- Type: Required if the image-upload add-on is included
- Area: `forum/image-upload`
- Check:
  - PNG upload works
  - JPEG upload works
  - GIF upload works
  - files above 20 MB show a clear error
  - uploaded images remain visible after refresh/navigation/restart

### 6. Moderation flow verification

- Priority: High
- Type: Required if the moderation add-on is included
- Area: `forum/moderation`
- Check:
  - moderator request reaches admin
  - admin can approve moderator
  - moderator can delete and report content
  - admin receives and responds to reports
  - admin can demote moderator

### 7. Security/browser verification

- Priority: High
- Type: Required if the security add-on is included
- Area: `forum/security`
- Check:
  - browser sees HTTPS correctly
  - session cookie behavior is correct
  - rate limiting can be observed in practice
- Note:
  - HTTPS itself is working
  - browser trust is a separate concern from “HTTPS exists”

## Confirmed Or Likely UX Bugs

### 8. Reaction color state does not persist after refresh

- Priority: Medium
- Type: Required for UI correctness if the current interaction design is kept
- Area: reactions UI
- Status: Not yet confirmed by code inspection alone, but your testing note is credible
- Why this is still on the list:
  - I have not personally confirmed the exact color behavior in-browser
  - code review suggests the state is only applied after a click, not on initial render

- Priority: Medium
- Type: Required for polish, not explicitly a subject requirement
- Area: reactions
- Your note:
  - like/dislike color is correct on interaction, but resets to neutral on refresh/page load
- Likely cause:
  - [web/static/js/app.js](/home/uadmin/zone01/forum/web/static/js/app.js) only updates button state after a click
  - initial page render does not seem to include the logged-in user's current reaction state
- Suggested fix:
  - include per-user reaction state in the rendered post/comment view
  - set initial `liked` / `disliked` classes server-side or hydrate them on load

### 9. Missing message on forced logout

- Priority: Medium
- Type: Bonus / UX improvement
- Area: sessions/auth
- Your note:
  - user may be silently logged out when another session replaces theirs
- Why it might help:
  - better explains why a user suddenly loses permissions
- Suggested fix:
  - redirect to login with a session-expired or logged-out-elsewhere message

## Dev Experience / Operational Improvements

### 10. Browser-trusted certificate workflow

- Priority: Medium
- Type: Bonus
- Area: local HTTPS development
- Your note:
  - browsers do not recognize the cert
- Verified current behavior:
  - HTTPS works
  - the custom certificate files are served correctly
  - browsers still may not trust the certificate automatically
- Root cause found:
  - the current `certs/cert.pem` is self-signed, so browsers do not trust it by default
  - the current certificate also has no `subjectAltName` extension, which modern browsers expect for localhost certificates
- Clarification:
  - the security add-on requires HTTPS and certificate handling
  - the current issue is browser trust/recognition, not missing HTTPS
- Current local-dev behavior:
  - when cert files exist, the app redirects HTTP to HTTPS
  - when cert files are missing, the app can now start in HTTP-only mode for local development
- Important note:
  - if your addon interpretation or school audit practice expects a browser-recognized cert in local usage, this may effectively become a required task for your context even if HTTPS technically works already
- Suggested improvement:
  - document browser trust steps clearly
  - generate localhost certs with SANs for `localhost`, `127.0.0.1`, and `::1`
  - adopt a trusted local-dev certificate workflow such as `mkcert`

## Open Product Questions

### 11. Provider username strategy

- Priority: Medium
- Type: Requested behavior change / open decision
- Area: OAuth user creation
- Your note:
  - “On provider login shouldn't username be equal to email?”
- Current behavior:
  - provider users are created from provider display/login data
  - Google currently prefers `given_name`, then full name
  - GitHub currently prefers GitHub login
  - current live data confirms a Google-created user with first-name-style username
  - see [internal/user/repository.go](/home/uadmin/zone01/forum/internal/user/repository.go)
- Suggested change:
  - if this is the desired product behavior, change provider-created usernames to be derived from email instead of first name/login
- Decision still needed:
  - should the username be the full email
  - the email local-part
  - or email-derived only when provider display name is unsuitable
- Recommendation:
  - decide this explicitly before changing user identity behavior

## Lower-Priority Follow-up

### 12. Decide whether upload-directory creation should also be enforced in code

- Priority: Medium
- Type: Required if image upload remains enabled
- Area: repo structure
- Current status:
  - `web/static/uploads/` exists and runtime uploads are ignored there
- Suggested follow-up:
  - optionally create the directory automatically in code as a defensive fallback

### 14. Refresh audit docs after the latest verification passes

- Priority: Low
- Type: Required for project clarity
- Area: delivery docs
- Suggested change:
  - update [integration-forum-baseline-audit.md](/home/uadmin/zone01/forum/docs/delivery/integration-forum-baseline-audit.md)
  - mark completed manual checks as verified

## Suggested Execution Order

1. Fix image upload save path and tracked uploads folder
2. Fix post form value persistence on validation/upload error
3. Define bootstrap/mock-data approach
4. Run full OAuth callback checks
5. Run full image upload browser checks
6. Run moderation flow checks
7. Improve browser-trusted cert workflow if desired
8. Decide and implement provider username behavior

## What This Document Is Not

This roadmap is not claiming that every forum/addon requirement is missing.

Instead:

- the official requirement set is captured in the scope and audit docs
- this roadmap lists the gaps, risks, pending confirmations, and likely fixes that remain after the integration work
