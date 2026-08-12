# Message Board Application Specification

## Project Overview
- **Project Name**: Message Board
- **Type**: Full-stack Web Application
- **Core Functionality**: A message board system where users can register/login and send messages to other users
- **Target Users**: General users who want to communicate via private messages

## Technology Stack
- **Backend**: Node.js with Express
- **Database**: SQLite (file-based, simple setup)
- **Authentication**: Session-based with password hashing (bcrypt)
- **Frontend**: Vanilla HTML/CSS/JS (no framework)

## Feature List

### 1. User Authentication
- User registration with username and password
- User login with username and password
- User logout
- Session management to keep users logged in

### 2. User Management
- View list of all users
- View user profile (username, join date)

### 3. Messaging System
- Send message to a specific user
- View received messages
- View sent messages
- Delete messages

## Data Models

### User
| Field | Type | Description |
|-------|------|-------------|
| id | INTEGER | Primary key, auto-increment |
| username | TEXT | Unique username |
| password | TEXT | Hashed password |
| created_at | DATETIME | Account creation time |

### Message
| Field | Type | Description |
|-------|------|-------------|
| id | INTEGER | Primary key, auto-increment |
| sender_id | INTEGER | Foreign key to User.id |
| receiver_id | INTEGER | Foreign key to User.id |
| content | TEXT | Message content |
| created_at | DATETIME | Message sent time |

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user
- `POST /api/auth/logout` - Logout user
- `GET /api/auth/me` - Get current user info

### Users
- `GET /api/users` - Get all users
- `GET /api/users/:id` - Get user by ID

### Messages
- `POST /api/messages` - Send a message
- `GET /api/messages/received` - Get received messages
- `GET /api/messages/sent` - Get sent messages
- `DELETE /api/messages/:id` - Delete a message

## UI Pages

### 1. Login/Register Page
- Toggle between login and register forms
- Username and password fields
- Submit button

### 2. Dashboard (Main Page)
- Navigation bar with logout
- User list sidebar
- Message section showing received messages
- Form to send new message

### 3. User Profile
- Display username and join date
- List of user's sent messages

## Security Requirements
- Passwords must be hashed using bcrypt
- Sessions should expire after 24 hours
- Input validation on all endpoints
