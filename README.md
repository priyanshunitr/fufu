# fufu

A campus-inspired dating and interest-community app, open beyond NIT Rourkela. React Native/Expo frontend, Go API, PostgreSQL database.

**Local MVP implemented:** simple local email sign-in and adult onboarding (email codes remain enabled in staging/production); interest communities; joined feeds, posts and threaded discussions; reactions; optional dating profiles and reciprocal discovery; mutual matches; private text chat; notifications; blocking, reporting and scoped moderation; support and account deletion.

See [plan.md](plan.md), [phase progress](docs/progress.md), [product rules](docs/product-rules.md), and [release gates](docs/release.md). Public beta and production providers are not activated.

## Run locally

Requirements: Node.js 24, Go 1.26.11+, Docker Desktop with Linux containers.

From the repository root, copy the backend configuration **only on first setup**:

```powershell
Copy-Item backend/.env.example backend/.env
```

Replace the `AUTH_SECRET` placeholder with a random secret of at least 32 characters. Keep it stable: it protects email challenges and encrypted moderator authenticator secrets. For example, generate a value locally using `[Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))`, then save it only in `backend/.env`.

Start PostgreSQL and the local email inbox:

```powershell
docker compose --env-file backend/.env up -d --wait
```

In a backend terminal:

```powershell
cd backend
go mod download
go run ./cmd/migrate
go run ./cmd/api
```

In a second backend terminal, run deletion/retention cleanup:

```powershell
cd backend
go run ./cmd/worker
```

In a frontend terminal:

```powershell
cd frontend
npm ci
npm start
```

Press `w` for web, `a` for an Android emulator, or use a compatible Expo Go/development build on a phone. The browser preview normally uses [localhost:8081](http://localhost:8081). With `APP_ENV=development`, enter an email and tap **Continue**; no verification code is needed. New accounts enter a first name and birthday once. Returning emails reopen the same account. Use synthetic addresses such as `demo@example.test`. Staging/production still require email codes; local test email for those flows appears in [Mailpit](http://localhost:8025).

The API listens on port 8080. [Readiness](http://localhost:8080/health/ready) checks PostgreSQL; [liveness](http://localhost:8080/health/live) checks the server. Startup refuses unapplied or altered migrations.

### Demo profiles for the emulator

After onboarding your test account and enabling its dating profile, run from `backend/`:

```powershell
go run ./cmd/seed-demo -target-email android.alex.20261205@example.test
```

Replace the email with your synthetic `@example.test` account. Reload the app to see six fictional profiles with photos. **Aanya, Ishaan, and Dev** already like the target account, so a right swipe creates a mutual match. See [demo profiles](docs/demo-profiles.md) for preferences, repeat runs, and two-sided chat testing.

## Environment files and devices

Backend/database secrets belong in `backend/.env`. Compose reads this file through `--env-file backend/.env`; the API loads it when launched from `backend/`. No root env file is required.

The frontend may have a separate `frontend/.env` containing only public app configuration:

```dotenv
EXPO_PUBLIC_API_URL=http://YOUR_COMPUTER_LAN_IP:8080
```

Defaults are localhost for web/iOS simulator and `10.0.2.2` for Android emulator. Physical devices need the computer's LAN address, network access to port 8080, and the same network. Restart Expo after changes. Never place secrets in `EXPO_PUBLIC_` values. Browser origins must be listed explicitly in backend `CORS_ALLOWED_ORIGINS`.

## Checks

Integration tests require a disposable PostgreSQL database whose name ends in `_test`:

```powershell
docker compose exec postgres createdb -U fufu fufu_test
cd backend
$env:TEST_DATABASE_URL='postgres://fufu:fufu_dev_only@localhost:5432/fufu_test?sslmode=disable'
go test ./...
go vet ./...
go build ./...
cd ../frontend
npm run lint
npm run typecheck
npm audit --audit-level=moderate
npx expo-doctor
npx expo export --platform all
```

Create the test database once. Without `TEST_DATABASE_URL`, database integration tests explicitly skip. Tests create isolated schemas, cover migrations, access rules, concurrent matching and messaging, moderation and deletion, and clean up their schemas afterward. CI runs the suite with PostgreSQL and Go's race detector. Native JavaScript exports are not physical-device QA.

For a Linux race check on Windows without a C compiler, from the repository root:

```powershell
docker run --rm --network fufu_default -v "${PWD}/backend:/src" -v fufu_go_test_cache:/go/pkg/mod -w /src -e TEST_DATABASE_URL=postgres://fufu:fufu_dev_only@postgres:5432/fufu_test?sslmode=disable golang:1.26.11-bookworm go test -race ./...
```

The frontend pins a patched `minimatch` override under `@expo/fingerprint`; revisit it when Expo's dependency range includes the fix.

## Local release rehearsal

```powershell
docker compose --env-file backend/.env -f compose.release.yaml up -d --build --wait
./scripts/backup-restore-check.ps1
```

The rehearsal uses separate volumes, API [localhost:8090](http://localhost:8090/health/ready), and Mailpit [localhost:8026](http://localhost:8026). Its API and worker run as a non-root user. The restore check backs up the development database and restores into a freshly created disposable database; it does not overwrite the source. Backup artifacts stay in ignored `backend/.local/backups/`. See [release operations](docs/release.md) for media backup and rollback requirements.

## Documentation and layout

- [Accounts and local moderator provisioning](docs/accounts.md)
- [Community APIs and scoped moderation](docs/communities.md)
- [Dating visibility and matching](docs/dating.md)
- [Chat, support and deletion](docs/conversations.md)
- [API conventions](docs/api-conventions.md)

```text
frontend/src/app/           Expo Router screens
frontend/src/features/      Auth, communities, dating and chat
frontend/src/lib/           API client and data hooks
backend/cmd/                API, migrate, worker, admin, healthcheck and seed-demo commands
backend/internal/app/       Authenticated application routes and integration tests
backend/migrations/         Embedded, checksummed SQL migrations
docs/                       Product rules, API notes and operations
scripts/                    Local backup/restore verification
```

Use Ctrl+C for local processes. `docker compose stop` stops development services while retaining data; `docker compose -f compose.release.yaml stop` stops the rehearsal. Do not add `--volumes` unless you intend to delete the corresponding database and media data.
