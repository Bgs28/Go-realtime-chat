# Realtime Chat App

A realtime direct message application built with Go and React. Features persistent WebSocket connections, JWT authentication, and full message history stored in MySQL.

---

## What I Learned

**Backend**
- WebSocket protocol and persistent bidirectional connections
- Hub pattern for managing multiple concurrent WebSocket clients
- Goroutine per client using ReadPump and WritePump pattern
- Channel-based communication between goroutines
- CORS middleware implementation
- JWT authentication via query parameter for WebSocket handshake
- Clean Architecture (Handler, Service, Repository)

**Frontend**
- React with Vite for fast development
- useState, useEffect, and useRef hooks
- Axios for HTTP requests
- WebSocket API in the browser
- Auto scroll to latest message using useRef
- Cleanup function in useEffect to close stale connections
- Conditional rendering and lifting state up

**Business Process**
- Online presence management
- Message routing between clients via a central Hub
- Message persistence for conversation history
- Real-time communication without polling

---

## Tech Stack

| Category   | Tools                              |
|------------|------------------------------------|
| Backend    | Go, net/http, gorilla/websocket    |
| Auth       | JWT, bcrypt                        |
| Database   | MySQL, database/sql                |
| Frontend   | React, Vite, Axios                 |
| Config     | godotenv                           |

---

## Project Structure

```
09-realtime-chat/
├── cmd/
│   └── main.go
├── internal/
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── chat_handler.go
│   │   └── middleware.go
│   ├── hub/
│   │   ├── hub.go
│   │   └── client.go
│   ├── service/
│   │   ├── auth_service.go
│   │   └── chat_service.go
│   ├── repository/
│   │   ├── user_repository.go
│   │   └── message_repository.go
│   └── model/
│       └── model.go
├── chat-frontend/
│   ├── src/
│   │   ├── pages/
│   │   │   ├── Auth.jsx
│   │   │   └── Chat.jsx
│   │   ├── components/
│   │   │   ├── UserList.jsx
│   │   │   └── MessageBox.jsx
│   │   ├── App.jsx
│   │   ├── App.css
│   │   └── index.css
│   └── package.json
├── .env.example
├── .gitignore
└── README.md
```

---

## How It Works

### WebSocket Flow

```
User opens browser
        |
        v
React sends GET /ws?token=JWT
        |
        v
Go upgrades HTTP to WebSocket connection
        |
        v
Hub registers the client
        |
        v
ReadPump goroutine  <-- listens for incoming messages from browser
WritePump goroutine --> sends outgoing messages to browser
```

### Message Flow

```
User A types a message and hits Enter
        |
        v
WebSocket sends JSON { type, sender_id, receiver_id, content }
        |
        v
Hub receives message via Broadcast channel
        |
        v
Hub saves message to MySQL
        |
        v
Hub looks up receiver in active Clients map
        |
        v
Message pushed to receiver Send channel
        |
        v
WritePump delivers message to User B browser in realtime
```

### History Flow

```
User selects a contact in sidebar
        |
        v
React sends GET /messages?with=userID
        |
        v
Repository queries last 50 messages between both users
        |
        v
Messages rendered in chat area, auto-scrolled to bottom
```

---

## Database Schema

```sql
CREATE DATABASE realtime_chat;

USE realtime_chat;

CREATE TABLE users (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    username   VARCHAR(50) UNIQUE NOT NULL,
    password   VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    sender_id   INT NOT NULL,
    receiver_id INT NOT NULL,
    content     TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sender_id) REFERENCES users(id),
    FOREIGN KEY (receiver_id) REFERENCES users(id)
);
```

---

## Endpoints

```
POST   /register             Register a new user
POST   /login                Login and receive JWT token
GET    /users                Get list of all users except self
GET    /messages?with=:id    Get conversation history with a user
GET    /ws?token=:jwt        Upgrade to WebSocket connection
```

---

## How to Run

### Backend

**1. Navigate into the project:**
```bash
cd 09-realtime-chat
```

**2. Copy and fill in the environment file:**
```bash
cp .env.example .env
```

**3. Fill in `.env`:**
```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=realtime_chat
APP_PORT=8080
JWT_SECRET=your_jwt_secret_here
```

**4. Create the database and tables:**
```sql
CREATE DATABASE realtime_chat;
USE realtime_chat;

CREATE TABLE users (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    username   VARCHAR(50) UNIQUE NOT NULL,
    password   VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    sender_id   INT NOT NULL,
    receiver_id INT NOT NULL,
    content     TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sender_id) REFERENCES users(id),
    FOREIGN KEY (receiver_id) REFERENCES users(id)
);
```

**5. Run the Go server:**
```bash
go run cmd/main.go
```

### Frontend

**1. Navigate into the frontend folder:**
```bash
cd chat-frontend
```

**2. Install dependencies:**
```bash
npm install
```

**3. Run the development server:**
```bash
npm run dev
```

**4. Open in browser:**
```
http://localhost:5173
```

---

## Testing

To test realtime messaging between two users:

1. Open Chrome and register as user A, then login
2. Open Firefox and register as user B, then login
3. Select the other user from the sidebar in both browsers
4. Send a message from either browser
5. The message should appear in both browsers instantly

---

## Author

**Katon Bagas** - Information Systems Student | Backend Enthusiast | Future Web3 Architect

> "Built with consistency and discipline. Learning never stops."
