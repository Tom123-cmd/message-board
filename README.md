# Message Board

A community message board platform with user registration, login, private messaging, comments, likes, announcements, notifications, and an admin panel. Built with a Go + Gin backend, SQLite storage, and a vanilla HTML/CSS/JS frontend with dark/light themes.

## Features

- Register and login accounts
- Send public and private messages
- Comments and like/dislike reactions
- Announcements and notifications
- Admin panel (user/feedback management)
- Slider captcha and optional AI content moderation
- Dark/light themes with saved preferences

## Tech Stack

- Backend: Go + Gin, SQLite (mattn/go-sqlite3)
- Captcha: tianai-captcha-go (slider captcha)
- Frontend: HTML5 + CSS3 + JavaScript (vanilla)
- AI moderation: Volcengine ARK API (optional)

## Quick Start

### Requirements

- Go 1.18+
- The `public/` directory must sit next to the working directory (or run from the repo root).

### 1. Build & Run

```bash
cd go-backend
go build -o message-board .
./message-board
```

The server listens on `http://0.0.0.0:3251` and the frontend is served from the repo root `public/` directory, so run the binary from the repository root:

```bash
cd ..            # repo root
./go-backend/message-board
```

Open `http://127.0.0.1:3251` in your browser.

### 2. Default Account

The database is created automatically on first run, including a bootstrap admin account:

| Account Type | Username | Password |
|-------------|----------|----------|
| Admin | admin | admin123 |

> **Security:** change the admin password immediately after your first login.

### 3. Register Account

1. Click "Register"
2. Enter username (at least 3 characters)
3. Enter password (at least 3 characters)
4. Click "Register" button

### 3. Login

1. Enter username and password
2. Click "Login" button
3. After successful login, you will enter the main interface

---

## Features

### Send Message

1. Click "Send Message" button
2. Select recipient from popup window
3. Enter message content
4. Click "Send Message" button

### View Messages

- Received Messages: Messages sent to you by other users
- Sent Messages: Messages you sent to other users

Switch: Click the "Received" or "Sent" tab

### Delete Message

1. Find "Delete" button on the message card
2. Click to confirm deletion
3. Message will be permanently deleted

### Switch Theme

1. Click the theme toggle button in the upper right corner
2. Dark mode: Dark background with light text
3. Light mode: Light background with dark text
4. Theme preference is automatically saved in browser

---

## Admin Functions

After logging in with admin account, you can use the following management functions:

### Enter Admin Panel

1. Login with admin account
2. Click "Admin Panel" button in the upper right corner

### User Management

In the admin panel, administrators can:

| Function | Description |
|----------|-------------|
| Create User | Click "Create User" button, enter username and password |
| Edit User | Modify username or password |
| Deactivate User | Disable user login, deactivated users cannot login or receive messages |
| Activate User | Re-enable deactivated users |
| Delete User | Permanently delete user account and all messages (irreversible) |

### Notes

- Admin account cannot be deactivated or deleted
- Deleting a user will also delete all their messages
- Please execute these operations with caution

---

## FAQ

Q: What if I forgot my password?

A: Please contact system administrator to reset password.

Q: Why can't I login?

A: Possible reasons:
- Incorrect username or password
- Account has been deactivated by administrator
- Account has been deleted

Q: Why can't I receive messages?

A: Possible reasons:
- Recipient selected another user
- Recipient account has been deactivated
- Message has been deleted by recipient

Q: Dark mode doesn't work?

A: Please ensure browser supports localStorage and is not using private/incognito mode.

Q: How to contact administrator?

A: Please contact system administrator through other means.

---

## Technical Information

- Backend: Go (Gin framework)
- Database: SQLite
- Frontend: HTML5 + CSS3 + JavaScript
- Captcha: tianai-captcha-go slider captcha
- Theme: Supports dark/light mode

## Configuration

All configuration is read from environment variables (see `.env.example`):

| Variable | Description | Default |
|----------|-------------|---------|
| `MESSAGE_BOARD_PORT` | HTTP port to listen on | `3251` |
| `MESSAGE_BOARD_SECRET` | JWT/session signing secret | `dev-secret-change-me` |
| `MESSAGE_BOARD_COOKIE` | Session cookie name (use a distinct name for multiple instances on one hostname) | `user_id` |
| `MESSAGE_BOARD_DB` | SQLite database path | `instance/message-board.db` |
| `ARK_API_KEY` | Volcengine ARK API key (AI moderation) | *(empty)* |
| `ARK_MODEL` | ARK model endpoint ID | `doubao-seedream-4-0` |
| `NOTIFICATION_EMAIL` | Contact email for feedback notifications | *(empty)* |
| `TIANAI_CAPTCHA_ENABLED` | Set to `false` to disable slider captcha | enabled |

> **Note:** The frontend TAC content-security SDK (`public/tac/`) is proprietary and is not
> included in this repository. It is only required for the Tencent content-security captcha
> feature and can be dropped in manually if needed.

## License

MIT License — see [LICENSE](LICENSE).

---

Last updated: August 2026
