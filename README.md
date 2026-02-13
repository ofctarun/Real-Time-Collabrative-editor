# Real-Time Collaborative Editor

A real-time collaborative text editor service built with Go, WebSockets, and Operational Transformation (OT).

## Overview

This project implements a backend service that allows multiple users to edit documents simultaneously. It solves the concurrency problem using Operational Transformation, ensuring that all users eventually see the same document state even if they edit at the same time.

## Features

- **Real-Time Collaboration**: Uses WebSockets for low-latency, bi-directional communication.
- **Operational Transformation**: Custom implementation of OT to handle concurrent Insert and Delete operations.
- **Persistence**: Documents are stored in a PostgreSQL database and persisted asynchronously.
- **REST API**: Standard endpoints for creating, retrieving, listing, and deleting documents.
- **Containerized**: Fully dockerized environment for easy setup.

## Technology Stack

- **Language**: Go (Golang)
- **Database**: PostgreSQL
- **Communication**: WebSockets (`github.com/gorilla/websocket`)
- **Router**: Gorilla Mux (`github.com/gorilla/mux`)
- **Driver**: lib/pq

## Getting Started

### Prerequisites

- Docker
- Docker Compose

### Running the Application

1. **Clone the repository** (if applicable)
2. **Start the services**:
   ```bash
   docker-compose up --build
   ```
   The application will start on port `8080`.

3. **Verify Health**:
   ```bash
   curl http://localhost:8080/health
   ```
   Should return `OK`.

## API Documentation

### REST API

| Method | Endpoint | Description | Body |
|--------|----------|-------------|------|
| `POST` | `/api/documents` | Create a new document | `{"title": "...", "content": "..."}` |
| `GET` | `/api/documents` | List all documents | - |
| `GET` | `/api/documents/{id}` | Get document details | - |
| `DELETE` | `/api/documents/{id}` | Delete a document | - |

### WebSocket API

Endpoint: `ws://localhost:8080/ws`

#### Messages

**Client -> Server**

- **JOIN**: Connect to a document.
  ```json
  {"type": "JOIN", "documentId": "...", "userId": "...", "username": "..."}
  ```
- **OPERATION**: Send an edit.
  ```json
  {
    "type": "OPERATION",
    "documentId": "...",
    "userId": "...",
    "operation": {"type": "insert|delete", "position": 0, "text": "...", "length": 0},
    "clientVersion": 0
  }
  ```
- **CURSOR**: Update cursor position.
  ```json
  {"type": "CURSOR", "documentId": "...", "userId": "...", "position": 5}
  ```

**Server -> Client**

- **INIT**: Sent to client upon joining. Contains current state.
- **USER_JOINED**: Broadcast when a user joins.
- **OPERATION**: Broadcast when an operation is applied. Includes `serverVersion`.
- **CURSOR**: Broadcast cursor updates.
- **USER_LEFT**: Broadcast when a user leaves.

## Architecture & OT Algorithm

The system uses a centralized server authority.

1. **State**: The server maintains the "truth" of the document state (Content & Version) in memory for active sessions.
2. **Transformation**:
   - When a client sends an operation, it includes the `clientVersion` (the version the client knew about when they generated the op).
   - If `clientVersion` < `serverVersion`, the server transforms the incoming operation against all operations that have occurred since `clientVersion`.
   - `Transform(newOp, pastOp) -> newOp'`
   - The transformed operation is then applied and broadcast with the new `serverVersion`.

### Persistence Strategy
Document content is saved to PostgreSQL asynchronously after operations to ensure performance while maintaining data durability.

## Testing

A generic test script `test-websocket.sh` is provided. It relies on `wscat` or a similar WebSocket CLI tool.

```bash
./test-websocket.sh
```

This script:
1. Creates a document via REST API.
2. Simulates two concurrent clients submitting conflicting operations.
3. Verifies that the final document state converges correctly (e.g., `XabcY`).
