# Rizon - Full Stack Task

Email link-based authentication with onboarding bottom sheets and feedback collection.

## Project Structure

```
├── backend/           # Go API server
│   ├── cmd/server/    # Entry point
│   ├── handlers/      # HTTP handlers
│   ├── sqlite/        # Database layer
│   ├── slack/         # Slack integration (mocked)
│   └── middleware/    # Auth middleware
└── mobile/            # React Native (Expo) app
    └── src/
        ├── components/  # UI components
        ├── context/     # Auth context
        ├── screens/     # App screens
        └── services/    # API services
```

## Backend Setup

```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

Server runs on http://localhost:8080

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/request-link` | Request magic link |
| POST | `/api/v1/auth/verify` | Verify token, get JWT |
| POST | `/api/v1/feedback` | Submit feedback (auth required) |
| GET | `/api/v1/user/me` | Get current user (auth required) |

## Mobile Setup

```bash
cd mobile
npm install
npx expo start
```

### Deep Link Testing

Magic link format: `rizon://auth?token=YOUR_TOKEN`

For iOS Simulator:
```bash
xcrun simctl openurl booted "rizon://auth?token=YOUR_TOKEN"
```

For Android Emulator:
```bash
adb shell am start -a android.intent.action.VIEW -d "rizon://auth?token=YOUR_TOKEN"
```

## Features

- Email magic link authentication
- Rate limiting (5 requests/hour per email)
- Single-use, time-limited tokens (15 min)
- JWT session tokens (30 days)
- Onboarding bottom sheet flow (once per user)
- Feedback collection with Slack mock integration
- App Store/Play Store redirect
