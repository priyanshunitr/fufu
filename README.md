# fufu

A campus-inspired dating and interest-community app, open beyond NIT Rourkela.

See [the project plan](plan.md), [current product rules](docs/product-rules.md), and [phase progress](docs/progress.md).

- `frontend/`: React Native with Expo and TypeScript, targeting Android, iOS, and web.
- `backend/`: Go HTTP API using `net/http` and a `pgx` PostgreSQL connection pool.
- `compose.yaml`: PostgreSQL 18 for local development, with persistent storage.

Implemented phases currently include email authentication, adult onboarding, community profiles, private photos, sessions, reporting/blocking, and MFA-protected moderation. Communities, dating, and messaging are tracked in the phase progress document as they are implemented.

## Local setup

Prerequisites: Node.js 24 LTS, Go 1.26.5+, and Docker Desktop running with Linux containers. Dependencies are pinned in `frontend/package-lock.json` and `backend/go.sum`.

### 1. Start PostgreSQL

From the repository root, in PowerShell:

```powershell
Copy-Item backend/.env.example backend/.env
docker compose --env-file backend/.env up -d --wait
```

Copy the env file only on first setup; preserve your edits afterward. PostgreSQL listens on `localhost:5432`, uses the `fufu` database, and stores data in the `fufu_postgres_data` Docker volume. The example credentials are for local development only. The Go API reads `backend/.env` when started from `backend/`; existing environment variables override it. Docker Compose uses the same file through `--env-file backend/.env`.

### 2. Start the API

In a separate terminal, from the repository root:

```powershell
cd backend
go mod download
go run ./cmd/migrate
go run ./cmd/api
```

The API listens on port 8080 by default and exits with an error if PostgreSQL cannot be reached at startup.

Before starting the account API, set a random `AUTH_SECRET` (at least 32 characters) in `backend/.env`. See [account setup](docs/accounts.md). Sign-in emails appear in the local [Mailpit inbox](http://localhost:8025); they are not sent externally.

| Endpoint | Purpose |
| --- | --- |
| `GET /health/live` | Check that the HTTP server is alive. |
| `GET /health/ready` | Check the database connection; returns 503 if it is unavailable. |

```powershell
Invoke-RestMethod http://localhost:8080/health/ready
```

Expected response: `{"database":"connected","status":"ok"}`.

### 3. Start the frontend

In another terminal, from the repository root:

```powershell
cd frontend
npm ci
npm start
```

Press `w` for the web preview, `a` for an Android emulator, or scan the QR code using Expo Go on your phone. An iOS simulator requires macOS. Use a test email address and retrieve its code from the local Mailpit inbox to sign in.

By default, the app uses `http://localhost:8080` for web/iOS simulators and `http://10.0.2.2:8080` for the Android emulator. For a physical phone, create `frontend/.env` from `frontend/.env.example` and set:

```dotenv
EXPO_PUBLIC_API_URL=http://YOUR_COMPUTER_LAN_IP:8080
```

Use the same Wi-Fi network for your phone and computer. Find the computer's Wi-Fi IPv4 address with `ipconfig`; allow port 8080 through the local firewall if needed. Restart Expo after editing environment variables. `EXPO_PUBLIC_` values are visible in the app bundle, so keep database credentials and other secrets in `backend/.env` only.

For web development, `CORS_ALLOWED_ORIGINS` in `backend/.env` allows `http://localhost:8081` and `http://127.0.0.1:8081`. Update it if you use another browser origin or port, then restart the backend. Native apps do not use browser CORS.

## Checks

```powershell
cd backend
go test ./...
go vet ./...
go build ./...
cd ../frontend
npm run lint
npm run typecheck
npx expo-doctor
npx expo export --platform all
```

Backend tests exercise readiness when the database is unavailable, liveness independent of the database, and allowed/blocked web origins. Exporting verifies JavaScript bundling; it does not replace testing on a physical phone.

The frontend overrides `@expo/fingerprint`'s `minimatch` dependency to 11.0.10 to address the dependency audit advisories in the generated Expo template. Remove this override when Expo's dependency range includes a patched version; verify Expo fingerprint generation when changing it.

## Stop local services

Use Ctrl+C in the API and Expo terminals, then run `docker compose --env-file backend/.env stop` from the repository root. Database data is retained. `docker compose --env-file backend/.env down` also retains the database volume; adding `--volumes` deletes it.

## Layout

```text
frontend/
  App.tsx                     App entry and safe-area provider
  src/screens/WelcomeScreen.tsx
  src/lib/api.ts              API URL and connection check
backend/
  .env                        Local backend/database configuration (gitignored)
  .env.example                Committed configuration template
  cmd/api/main.go             Startup and graceful shutdown
  internal/config/           Environment configuration
  internal/database/         PostgreSQL connection pool
  internal/httpapi/          HTTP routes, CORS, and tests
compose.yaml
```

The API currently exposes only health checks. Add authentication and authorization before introducing private user data. Database migrations will accompany the first agreed data model. This scaffold is for local development; deployment configuration is not included.

References: [Expo project templates](https://docs.expo.dev/more/create-expo/), [pgx connection pooling](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool), and [the official PostgreSQL image](https://hub.docker.com/_/postgres).
