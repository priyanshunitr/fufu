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

Expose only the API through HTTPS, with `/health/ready` as readiness and `/health/live` as liveness. Do not expose PostgreSQL, Mailpit or the Expo development server. Give the worker writable ephemeral `MEDIA_DIR` for its heartbeat; photos are in Cloudinary and do not need a persistent volume.

The current API rates requests by its TCP peer address. If your host uses a reverse proxy, configure and verify trustworthy client-IP handling before opening registration publicly; blindly accepting a client-supplied `X-Forwarded-For` header would allow rate-limit bypass. Confirm this with your selected host/network topology.

For web cookies, host the web frontend and API on the same site, preferably proxying `/api/v1` and `/health` on one origin. List the exact browser origin in `CORS_ALLOWED_ORIGINS`. Keep production origins HTTPS. Android uses a bearer session and is not restricted to that web origin.

## Web and Android endpoint

Set `EXPO_PUBLIC_API_URL=https://<your-api-origin>` in the frontend build environment. It is public configuration, never a place for credentials. Run `npx expo export --platform web` and serve `frontend/dist` with a route fallback to `index.html` for Expo Router's SPA routes. An Android APK must be rebuilt when its bundled API URL changes.

Expo is the existing React Native toolchain. A standalone APK does not require Expo Go or an Expo account. Android Studio/JDK/Android SDK can build locally; Expo's cloud build service is optional. Follow the current [Expo local production build guide](https://docs.expo.dev/guides/local-app-production/): choose a stable Android package in `app.json`, generate `android/` using `npx expo prebuild --platform android`, configure a release signing key through a config plugin, and run Gradle's `assembleRelease` task. Keep the signing key and passwords outside Git and back them up securely. Do not distribute a debug-signed build as the release.

The owner supplied `https://fufu-ofqd.onrender.com` as the live API. The reproducible local build is `scripts/build-android.ps1`; see [Android release instructions](android-release.md) for SDK/JDK requirements, artifact locations and signing-key backup. No store submission is part of this handoff.

## Before inviting real users

Set a working support contact and update the currently local support screen; establish recovery/ownership checks, moderation coverage and backup retention. The current database contains fictional QA profiles. Review [release operations](release.md), [authentication](authentication.md) and [Cloudinary migration/deletion](cloudinary.md). Verify signup, uploads, discovery, matching, chat and deletion on a physical Android device against the hosted endpoint.
