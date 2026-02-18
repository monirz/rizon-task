# Rizon Backend

## Directory Structure

```
backend/
├── cmd/server/       # Application entrypoint
├── config/           # Configuration loading
├── handlers/         # HTTP handlers
├── middleware/       # Auth middleware
├── response/         # Response helpers
├── slack/            # Slack webhook integration
├── sqlite/           # Database layer
├── auth.go           # Auth interfaces
├── feedback.go       # Feedback interfaces
├── user.go           # User interfaces
├── Makefile          # Build commands
└── .env.example      # Environment template
```

## Running the Backend

```bash
cd backend
make run
```

This will:
1. Download Go dependencies
2. Create `.env` from `.env.example` if not present
3. Initialize SQLite database with schema
4. Start server on port 8080

## Note on Email

Email sending is not implemented. Magic links are printed to server logs for testing.

## Testing with Android

I couldn't test iOS as I don't have Xcode installed.

To test with Android Rizon app:

1. Start the backend server with `make run`
2. Find your machine's local IP (e.g., `192.168.1.104`)
3. Request a magic link via the app
4. Check server logs for the link:
   ```
   [EMAIL MOCK] Magic link for user@email.com: http://192.168.1.104:8080/auth/open?token=...
   ```
5. Open the link on your Android device to complete authentication

## Other Commands

```bash
make clean   # Remove database and start fresh
make deps    # Download dependencies only
```
