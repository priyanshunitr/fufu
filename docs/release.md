# Local release preparation and remaining gates

The initial phase prepared deployment tooling locally. The owner now wants a live app and Android APK, is handling hosting, and selected Neon, Cloudinary and email/password sign-in. See [hosting handoff](hosting-handoff.md). No public hosting or closed beta is claimed by the local checks.

## Rehearsal

`docker compose --env-file backend/.env -f compose.release.yaml up -d --build --wait` creates a separate local database, private media volume, captured email inbox, migration job, API and cleanup worker. Only loopback API port 8090 and Mailpit port 8026 are exposed. Development data on port 5432 is independent. Set the frontend API URL to port 8090 only when deliberately testing this environment.

The multi-stage image contains static Go binaries and trusted CA certificates, runs as UID 65532, drops Linux capabilities, and excludes env files, local data and build artifacts from its build context. API readiness verifies the database. Worker health verifies a successful cleanup heartbeat within 90 seconds. Logs contain no email codes, message bodies, bearer tokens, photos or raw database errors. See [Docker multi-stage builds](https://docs.docker.com/build/building/multi-stage/).

`APP_ENV=staging` or `production` requires explicit `PUBLIC_RELEASE_READY=true`, a strong secret, HTTPS web origins and a support contact. These flags are only an activation guard: they do not complete the checklist below. Secure cookies are required outside development; SMTP TLS is required if explicitly using email-code mode. Password sign-in requires no email-code step. Put API and web on the same site for cookie sessions; configure a trusted reverse proxy and real client-IP rate limiting before release. Do not expose the database, Mailpit, or local development servers publicly.

## Backup and recovery

Run `scripts/backup-restore-check.ps1` during a quiet local test window. It creates a custom-format PostgreSQL archive, copies it into ignored local storage, restores into a new random `_test` database, compares user/post/message/migration counts and drops only that newly created database. It never restores over development data. The procedure uses PostgreSQL's [pg_dump](https://www.postgresql.org/docs/18/app-pgdump.html) and [pg_restore](https://www.postgresql.org/docs/18/app-pgrestore.html).

Database restore alone is not a complete deployment backup. For a deployed app, stop writes for a coordinated snapshot, back up the private media volume, and preserve AUTH_SECRET separately in a secret manager. Restore the database and media into an isolated environment, confirm file references and authenticator decryption, run checks, then switch traffic deliberately. Encrypt backups, limit access and define expiry/deletion handling before storing real user data. Never commit or attach dumps to issues. The local restore check does not claim a media-provider restore test.

Migrations are forward-only and checked for modification. Back up before migration, run the migration job, then start the API. A failed migration transaction rolls back; the API refuses missing migrations. If application rollout fails while schema remains compatible, return to the previous tested image. For incompatible schema/data changes, restore into a new environment and validate before switching; never blindly run destructive rollback SQL on live data.

## Operator workflow

1. Bootstrap an existing local adult account with `go run ./cmd/admin --email ...`, or add `--community developers` for a scoped moderator. Import the private authenticator URI and remove the provisioning file. No moderator is created automatically.
2. Open Profile → Moderation and verify a TOTP code. The elevation expires after ten minutes. Scoped moderators only review assigned-community content; global staff handle account/message reports. Administrator actions manage communities and reviewed account restoration.
3. Review evidence, add a concrete note, and choose reviewed/warn/remove/suspend as appropriate. Review the recorded action history. Public appeals have unverified identities and must be checked against account history before restoration.
4. Check the operations screen for open reports, support requests and pending deletion jobs. Check container health and worker logs. A growing or old deletion queue needs immediate investigation; retries preserve failed cleanup jobs.
5. Configure `CONTENT_BLOCKED_TERMS` if desired (comma-separated case-insensitive text fragments). This is a basic configurable text filter, not comprehensive moderation. Reports and human review remain necessary; photo moderation and an escalation policy must be established before real-user release.

## Gates still required before inviting users

- Hosting, domain, HTTPS, private storage, production PostgreSQL and transactional email selected and budgeted.
- Delivery and recovery tested with real email providers; reverse-proxy client-IP handling, secret management, access restrictions and backups configured.
- Named moderation/support owner, response targets, appeal verification and incident procedure operating.
- Final privacy/retention notice, backup deletion policy and support contact reflected in the app; current copy explicitly describes a local build.
- Android physical-device QA; iOS device QA before offering iOS. Exercise permissions, photo selection, background/foreground chat, offline/retry, accessibility, screen sizes and keyboard behavior.
- Signed development/release builds under the owner's Expo/store accounts, with chosen application identifiers and real API endpoint. Cloud builds and store submissions have not been run.
- Crash/error reporting and actionable API/database/mail/worker/moderation alerts configured without logging sensitive content.
- Current store rules, age rating, user-generated-content controls and deletion requirements reviewed before submission.
- Synthetic QA content confined to test environments; explicit beta consent and a small invited adult cohort.

## After beta

Phase 7 requires measured onboarding/community/matching problems and voluntary feedback. Define aggregate events without collecting message contents, photos or raw preferences. Record the hypothesis and result for each change. Phase 8 features (date plans, fest mode, mutual crushes, etc.) remain unselected proposals. No real usage, operator training or beta outcomes are fabricated by local implementation.
