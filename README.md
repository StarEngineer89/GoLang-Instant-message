# Go Instant Messaging Backend

Run:

1. copy `.env.example` to `.env` and set JWT_SECRET
2. `go mod tidy`
3. `go run ./cmd/server`

Endpoints:

- POST /signup {"username","password"}
- POST /login {"username","password"} -> {token}
- GET /ws?channel=<id>&token=<jwt> -> websocket connection
- POST /channels {"name"}
- GET /channels
- POST /channels/{id}/messages {"text"} (authenticated, posts message and broadcasts)
- GET /channels/{id}/messages
