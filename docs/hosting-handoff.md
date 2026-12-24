# Hosting handoff

The owner is handling hosting. The repository does not create cloud hosting accounts, select a paid plan or publish an app. Neon is the database; Cloudinary is the image provider. AWS is not required.

## API and worker

Build `backend/Dockerfile` with `backend/` as its context. Run `/app/migrate` once with the release environment before starting `/app/api` and `/app/worker` as separate processes/services. The API listens on `PORT` (8080 by default); the worker must remain running for account/media deletion and retention. Supply the same environment to both:

```dotenv
APP_ENV=production
AUTH_MODE=password
PUBLIC_RELEASE_READY=true
AUTH_SECRET=<existing-stable-random-secret>
DATABASE_URL=<Neon-pooled-TLS-URL>
DATABASE_URL_UNPOOLED=<Neon-direct-TLS-URL>
MEDIA_STORAGE=cloudinary
CLOUDINARY_CLOUD_NAME=<cloud-name>
CLOUDINARY_API_KEY=<API-key>
CLOUDINARY_API_SECRET=<API-secret>
CLOUDINARY_PREFIX=fufu/photos/
SUPPORT_CONTACT=<your-support-email>
CORS_ALLOWED_ORIGINS=https://<your-web-app-origin>
```

Store secrets in your host's environment/secret manager. `PUBLIC_RELEASE_READY` is a configuration guard, not evidence of a finished release. Keep `AUTH_SECRET` stable for existing sessions/moderator authenticators. Password mode needs no SMTP service for sign-in; self-service password reset is not yet implemented.

Expose only the API through HTTPS, with `/health/ready` as readiness and `/health/live` as liveness. Do not expose PostgreSQL, Mailpit or a development server. Give the worker writable ephemeral `MEDIA_DIR` for its heartbeat; photos are in Cloudinary and do not need a persistent volume.

The current API rates requests by its TCP peer address. If your host uses a reverse proxy, configure and verify trustworthy client-IP handling before opening registration publicly; blindly accepting a client-supplied `X-Forwarded-For` header would allow rate-limit bypass. Confirm this with your selected host/network topology.

The Go service serves the web frontend and API on the same HTTPS origin. Browser sessions use the existing HttpOnly cookie and CSRF header. The service permits its own HTTPS origin automatically. Only add extra trusted origins to `CORS_ALLOWED_ORIGINS` if needed. Android continues to use bearer sessions.

## Web and Android endpoint

Deploy the branch containing the web release to the existing Render Go service. Keep the root directory `backend`, build command `go build -o app ./cmd/api` and start command `./app` (or keep the equivalent existing setup). Visit the root URL and refresh a route such as `/privacy`. The web handler serves the app for browser routes while leaving API and health paths separate. No additional service, database, or frontend secrets are needed.

After web changes run `npm ci` and `npm run package:web` from `frontend`. Commit the generated `backend/internal/httpapi/web.zip` so a backend-only build picks it up. The package includes public Vite assets and font licenses. The standalone `npm run build:web` produces `frontend/dist` for a host that proxies `/api/v1` and serves `index.html` for browser routes. Native builds still use `frontend/src/config.ts`. Rebuild the APK only if the native client or its API URL changes.

The app uses plain React Native and checked-in native source. Open `frontend/android` directly in Android Studio. Use the release script below to build a signed standalone APK locally; no Expo tooling, account, or cloud build is required. Signing credentials stay outside Git.

The owner supplied `https://fufu-ofqd.onrender.com` as the live API. The reproducible local build is `scripts/build-android.ps1`; see [Android release instructions](android-release.md) for SDK/JDK requirements, artifact locations and signing-key backup. No store submission is part of this handoff.

## Before inviting real users

Set a working support contact and update the currently local support screen; establish recovery/ownership checks, moderation coverage and backup retention. The current database contains fictional QA profiles. Review [release operations](release.md), [authentication](authentication.md) and [Cloudinary migration/deletion](cloudinary.md). Verify signup, uploads, discovery, matching, chat and deletion on a physical Android device against the hosted endpoint.
