# Neon PostgreSQL

The locally running Go API and cleanup worker connect to Neon. The emulator continues talking to the API at `http://10.0.2.2:8080`; the frontend does not connect to PostgreSQL directly.

## Configuration

Keep connection strings only in ignored `backend/.env`:

```dotenv
DATABASE_URL=postgresql://ROLE:PASSWORD@ep-ENDPOINT-pooler.REGION.aws.neon.tech/neondb?sslmode=require&channel_binding=require
DATABASE_URL_UNPOOLED=postgresql://ROLE:PASSWORD@ep-ENDPOINT.REGION.aws.neon.tech/neondb?sslmode=require&channel_binding=require
```

Copy the actual strings from Neon **Connect**, selecting the same branch, database, and role. Pooling is on for the first URL and off for the second. The hostname formats shown here are examples; preserve the host Neon supplies. The API/worker use the pooled URL, while `go run ./cmd/migrate` uses the direct URL. Direct `DATABASE_URL` values and local PostgreSQL can omit the second variable. A Neon pooled URL without a direct migration URL is rejected by the migration command. This follows [Neon's guidance on pooled and direct connections](https://neon.com/docs/connect/connection-pooling).

The existing `pgx` driver supports these URLs, including `channel_binding=require`. Neon connections must use TLS without a plaintext fallback. The client pool has up to 10 connections, no mandatory idle connections, a five-minute idle timeout, and a 15-second default connection timeout. Startup also allows up to 15 seconds for its first database ping. A configured `connect_timeout` is preserved. The worker polls every 30 seconds, so an actively running worker can keep the database compute awake.

Keep `AUTH_SECRET`, `APP_ENV=development`, and `MEDIA_DIR` unchanged during a local database switch. Photos are still files in `backend/.local/media`; their owners, IDs, and file references are in PostgreSQL. Back up those files with the database. Moving the database does not enable public release or change local code-free sign-in.

## Fresh database

Start Mailpit with `docker compose --env-file backend/.env up -d --wait`, then run from `backend/`:

```powershell
go run ./cmd/migrate
go run ./cmd/api
```

Run `go run ./cmd/worker` in another terminal. Check `http://localhost:8080/health/ready`. For a new account, complete onboarding before using the [demo profile seeder](demo-profiles.md).

## Preserve an existing local database

Import the existing database into an **empty** Neon database before running migrations. Keep API and worker writes paused during the final snapshot and transfer.

1. Keep the current `AUTH_SECRET` and media directory. Create a custom-format `pg_dump` of the local database. The existing `scripts/backup-restore-check.ps1` can verify that archive by restoring it to a temporary local test database.
2. Inspect the Neon destination before restoring. Do not overwrite an existing populated database.
3. Use the direct Neon connection with `pg_restore --no-owner --no-privileges --single-transaction --exit-on-error --dbname <database> <archive>`. Supply connection credentials through private environment variables or a private password file. Do not put credentials into a tracked script. Use PostgreSQL client tools compatible with the source and destination versions; the current local database is PostgreSQL 18.
4. Compare every application table's row count, migration checksums, and media file references. Run `go run ./cmd/migrate` against Neon, then restart the API and worker and check sign-in, discovery, matches, and private photo access.
5. Stop the optional local PostgreSQL service only after verifying Neon. Retain its volume and the archive for rollback. To roll back, stop app processes, restore the saved local URL in `DATABASE_URL`, clear `DATABASE_URL_UNPOOLED`, and restart with the original local database. Writes made after the switch need their own transfer back.

Neon's [dump/restore guide](https://neon.com/docs/import/migrate-from-postgres) explains the direct-connection and ownership requirements. The Docker release rehearsal remains deliberately local and isolated.

## Tests and backups

`docker compose --env-file backend/.env --profile local-db up -d --wait postgres` starts an optional PostgreSQL instance for isolated tests or offline work. CI also keeps its disposable PostgreSQL service. These do not become the app database unless `DATABASE_URL` points to them.

Never set `TEST_DATABASE_URL` to the app database. Use a separate database ending in `_test`; if that database is on Neon, use its direct connection because tests use session-level `search_path` isolation.

`scripts/backup-restore-check.ps1` only backs up the optional local database. For Neon, use `pg_dump` against `DATABASE_URL_UNPOOLED`, keep the archive private, and test a restore into a separate empty database. Database backups must be accompanied by the corresponding media files.

## Verified development cutover — 2026-12-05

- Restored the local PostgreSQL 18 database into an empty Neon PostgreSQL 18 database using a single transaction, without rewriting existing migration files.
- Compared all 26 application table counts before restarting writes: 13 accounts, 3 matches, 5 messages, and 10 media records were preserved, along with existing likes and passes. All five migration checksums and all ten local photo files verified.
- Verified TLS on both client connections, the migration command, API readiness, an existing session, a fresh sign-in/logout, discovery/photo access, and an idempotent mutual-like transaction through the pooled API connection.
- The local PostgreSQL container was stopped after the switch; API readiness still passed. Its volume and the verified pre-cutover archive remain available locally for rollback. The API and cleanup worker use Neon; Mailpit and photo files remain local.
- The Android emulator displayed the existing match and message preview, then loaded Ishaan's discovery card and photo with local PostgreSQL stopped. Existing passes on Aanya and Dev were preserved. The emulator was left on Discover.
- `go test ./...` with isolated local PostgreSQL integration tests, `go vet ./...`, and `go build ./...` passed. Both Compose profiles and the isolated release-rehearsal configuration parsed successfully. Cloud access checks above used the live Neon database; the destructive integration-test fixture setup did not.
