# fufu

A campus-inspired dating and interest-community app, open beyond NIT Rourkela. Plain React Native frontend, Go API, Neon PostgreSQL database.

**MVP implemented:** email/password sign-in and adult onboarding; interest communities; joined feeds, posts and threaded discussions; reactions; optional dating profiles and reciprocal discovery; mutual matches; private text chat; notifications; blocking, reporting and scoped moderation; support and account deletion. Code-free email sign-in remains an optional local development mode.

See [plan.md](plan.md), [phase progress](docs/progress.md), [product rules](docs/product-rules.md), and [release gates](docs/release.md). Public beta and production providers are not activated.

## Run locally

Requirements: Node.js 24, Go 1.26.11+, a Neon PostgreSQL database, and Docker Desktop for the local email inbox and optional isolated database tests.

From the repository root, copy the backend configuration **only on first setup**:

```powershell
Copy-Item backend/.env.example backend/.env
```

In Neon **Connect**, copy the pooled connection string into `DATABASE_URL` and the direct connection string (Connection pooling off) into `DATABASE_URL_UNPOOLED`. Choose the same branch, database, and role for both. Keep the TLS options in both URLs. See [Neon setup and migration](docs/neon.md).

Replace the `AUTH_SECRET` placeholder with a random secret of at least 32 characters. Keep an existing key stable: it protects email challenges and encrypted moderator authenticator secrets. For example, generate a value locally using `[Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))`, then save it only in `backend/.env`.

Start the local email inbox (the app database runs on Neon):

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

The Go API also serves the packaged website at [localhost:8080](http://localhost:8080/). For web development with hot reload, run the following from a separate terminal. The preview at [127.0.0.1:8081](http://127.0.0.1:8081/) connects to the existing Render API by default. Set `$env:FUFU_WEB_PROXY = 'http://127.0.0.1:8080'` before `npm run web` to use the local API.

```powershell
cd frontend
npm ci
npm run web
```

For deployment, run `npm run package:web` in `frontend` after web changes, and commit the updated `backend/internal/httpapi/web.zip` alongside the source. The Go build embeds this public bundle so a backend-only Render build can serve both the site and API. See [hosting instructions](docs/hosting-handoff.md).

For Android, open `frontend/android` in Android Studio, let Gradle sync, select a device and press **Run**. The default `debug` variant bundles JavaScript and uses the hosted API; no development server is required. See [Android setup and builds](docs/android-release.md). The web preview uses [localhost:8081](http://localhost:8081). With `AUTH_MODE=password`, create an account with an email and a password of at least 6 characters, then enter your name and birthday. No email code is needed. Use synthetic addresses such as `demo@example.test`. See [password authentication](docs/authentication.md) to set passwords for existing test accounts. `AUTH_MODE=local` retains email-only sign-in in development; `AUTH_MODE=email_code` explicitly selects the old email-code flow with Mailpit/provider delivery.

The API listens on port 8080. [Readiness](http://localhost:8080/health/ready) checks PostgreSQL; [liveness](http://localhost:8080/health/live) checks the server. Startup refuses unapplied or altered migrations.

### Demo profiles for the emulator

After onboarding your test account and enabling its dating profile, run from `backend/`:

```powershell
go run ./cmd/seed-demo -target-email android.alex.20261205@example.test
```

Replace the email with your synthetic `@example.test` account. Reload the app to see six fictional profiles with photos. **Aanya, Ishaan, and Dev** already like the target account, so a right swipe creates a mutual match. See [demo profiles](docs/demo-profiles.md) for preferences, repeat runs, and two-sided chat testing.

## Environment files and devices

Backend/database secrets belong in `backend/.env`. Compose reads this file through `--env-file backend/.env`; the API loads it when launched from `backend/`. No root env file is required.

The API and worker use `DATABASE_URL`; migrations use `DATABASE_URL_UNPOOLED`. No Neon credentials belong in the frontend. Photos use local storage or authenticated Cloudinary storage selected by `MEDIA_STORAGE`; Neon stores their metadata, not the image files. Follow [Cloudinary setup and photo migration](docs/cloudinary.md) before switching an existing installation.

The frontend's public API origin is in `frontend/src/config.ts`, defaulting to `https://fufu-ofqd.onrender.com`. For a local API, use `http://10.0.2.2:8080` on the Android emulator or `http://localhost:8080` on web/iOS simulator, then rebuild. A physical phone needs your computer's LAN address. HTTP is allowed only in Android debug variants. Browser origins must be listed in backend `CORS_ALLOWED_ORIGINS`. Never place backend credentials in the frontend.

## Checks

Integration tests use a separate disposable PostgreSQL database whose name ends in `_test`. Start the optional local database for these checks; the app keeps using Neon:

```powershell
docker compose --env-file backend/.env --profile local-db up -d --wait postgres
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
npm test
npm run build:web
```

Create the test database once. Without `TEST_DATABASE_URL`, database integration tests explicitly skip. Tests create isolated schemas, cover migrations, access rules, concurrent matching and messaging, moderation and deletion, and clean up their schemas afterward. CI runs the suite with PostgreSQL and Go's race detector. If testing against a separate Neon test database, use a **direct** connection URL because schema isolation relies on session settings. Native JavaScript exports are not physical-device QA.

For a Linux race check on Windows without a C compiler, from the repository root:

```powershell
docker run --rm --network fufu_default -v "${PWD}/backend:/src" -v fufu_go_test_cache:/go/pkg/mod -w /src -e TEST_DATABASE_URL=postgres://fufu:fufu_dev_only@postgres:5432/fufu_test?sslmode=disable golang:1.26.11-bookworm go test -race ./...
```

The frontend applies a documented FastImage patch to keep authenticated photos out of persistent caches; see `frontend/patches/README.md`.

## Local release rehearsal

```powershell
docker compose --env-file backend/.env -f compose.release.yaml up -d --build --wait
./scripts/backup-restore-check.ps1
```

The rehearsal deliberately uses its own Docker PostgreSQL database, separate volumes, API [localhost:8090](http://localhost:8090/health/ready), and Mailpit [localhost:8026](http://localhost:8026). Its API and worker run as a non-root user. `backup-restore-check.ps1` checks the optional `compose.yaml` local database, so start the `local-db` profile before running it; it does not back up Neon. The check restores into a freshly created disposable database without overwriting its source. Backup artifacts stay in ignored `backend/.local/backups/`. See [Neon backups](docs/neon.md) and [release operations](docs/release.md) for media backup and rollback requirements.

## Documentation and layout

- [Accounts and local moderator provisioning](docs/accounts.md)
- [Email/password sign-in and existing-account setup](docs/authentication.md)
- [Neon PostgreSQL setup and data migration](docs/neon.md)
- [Cloudinary credentials, private photos and migration](docs/cloudinary.md)
- [Hosting handoff and standalone Android build](docs/hosting-handoff.md)
- [Build, sign and install the Android APK](docs/android-release.md)
- [Community APIs and scoped moderation](docs/communities.md)
- [Dating visibility and matching](docs/dating.md)
- [Chat, support and deletion](docs/conversations.md)
- [API conventions](docs/api-conventions.md)

```text
frontend/src/screens/           Screens registered in App.tsx
frontend/src/features/      Auth, communities, dating and chat
frontend/src/lib/           API client and data hooks
backend/cmd/                API, migrate, worker, admin, healthcheck and seed-demo commands
backend/internal/app/       Authenticated application routes and integration tests
backend/migrations/         Embedded, checksummed SQL migrations
docs/                       Product rules, API notes and operations
scripts/                    Local backup/restore verification
```

Use Ctrl+C for local processes. `docker compose --profile local-db stop` stops local Docker services while retaining data; `docker compose -f compose.release.yaml stop` stops the rehearsal. These commands do not stop Neon. Do not add `--volumes` unless you intend to delete the corresponding database and media data.
