# 01 Edu Forum Delivery Scope

This is a project-facing summary of the official 01 Edu forum requirements and extensions.

Canonical sources:

- [01edu-forum-sources.md](/home/uadmin/zone01/forum/docs/delivery/01edu-forum-sources.md)

## Base Forum

The core forum delivery must include:

- user registration and login
- session management with cookies
- posts and comments
- categories on posts
- likes and dislikes on posts and comments
- filtering by category
- filtering by the logged-in user's created posts
- filtering by the logged-in user's liked posts
- SQLite persistence
- Dockerized project setup
- HTTP error handling and technical error handling

## Base Technical Constraints

The base subject expects:

- Go backend
- SQLite storage
- at least one `CREATE`, one `INSERT`, and one `SELECT` query
- no frontend frameworks such as React, Angular, or Vue
- good-practices-compliant code
- Docker support

Project-specific repo constraint:

- SQLite must remain `github.com/mattn/go-sqlite3`
- See [docs/adr/0001-keep-mattn-sqlite3.md](/home/uadmin/zone01/forum/docs/adr/0001-keep-mattn-sqlite3.md)

## Authentication Add-on

Expected additions:

- third-party login support
- at least Google authentication
- at least GitHub authentication
- forum access and posting behavior should still work correctly for those users

## Image Upload Add-on

Expected additions:

- registered users can create posts with images
- supported image types must include PNG, JPEG, and GIF
- uploaded image size must be capped at 20 MB
- oversized uploads must produce a clear error
- images must remain visible when the post is viewed later

## Moderation Add-on

Expected additions:

- 4 user roles:
  - guest
  - user
  - moderator
  - administrator
- moderator request flow
- moderator abilities to monitor content, delete content, or report to admin
- admin abilities to promote/demote moderators
- admin handling of moderator reports
- admin category management
- admin deletion of posts and comments

## Security Add-on

Expected additions:

- HTTPS support
- certificate configuration or generation strategy
- sensible TLS configuration
- rate limiting
- encrypted passwords
- unique session cookie identifiers
- session handling designed to resist tampering

## Advanced Features Add-on

Expected additions:

- notifications for likes/dislikes/comments on a user's posts
- activity page for the logged-in user
- activity page should show:
  - created posts
  - liked/disliked posts
  - comments and the associated posts
- editing and removing posts
- editing and removing comments

## Recommended Delivery Order

To keep scope under control, build and verify in this order:

1. Base forum
2. Security baseline needed by the subject stack
3. Authentication add-on
4. Image upload
5. Advanced features
6. Moderation

## Definition Of Done

A branch should not be treated as a serious release candidate unless:

- the base forum requirements are all demonstrably present
- each selected add-on has a matching implementation and test/verification path
- the team can walk through the official auditor questions without improvising
- Docker, SQLite, and auth behavior are reproducible in a fresh environment
