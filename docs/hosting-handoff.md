# Hosting handoff

The [web app](https://fufu-web-xi.vercel.app) runs on Vercel. The Go API remains on Render, with Neon for PostgreSQL and Cloudinary for photos.

## Vercel production

The Vercel project `fufu-web` builds production from pushes to `priyanshunitr/fufu` on `main`. Keep Git deployments enabled, set the project root to `frontend` and use Node.js 24. The branch rules in `frontend/vercel.json` limit automatic builds to `main`.

To reproduce the production build locally from the repository root, run:

```powershell
cd frontend
npm ci
npm run build:vercel
```

Vercel serves the generated `frontend/dist/` directory and runs `frontend/api/proxy.mjs` as a function. Check the production deployment's commit against GitHub after a push. Keep database credentials, cloud keys and native signing files out of the web build.

The proxy checks browser origins before forwarding requests to the fixed Render API. It forwards the session cookie, CSRF token and request body, and disables response caching. The website uses the same API as Android. No extra Render origin entry is required for this proxy. After deployment check [API readiness](https://fufu-web-xi.vercel.app/health/ready) and reload [sign-in](https://fufu-web-xi.vercel.app/sign-in). The generic hosting instructions below apply to other hosts that pass the original browser origin through.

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

## Self-hosting the web app

The website builds independently of Go. From `frontend/` with Node.js 24, run `npm ci` and `npm run package:web`. This creates `dist/` and a portable `fufu-web.zip` with the icon font license. Neither command publishes the site.

1. Extract the ZIP at the root of your HTTPS website. Choose a host that can proxy requests to the existing API. The browser uses relative paths for session cookies and protected photos.
2. Configure these routes in order. Use a reverse proxy for the first two so the browser stays on your domain. Preserve the request method, body, query string, `Origin`, cookies, `Set-Cookie` responses and `X-CSRF-Token`. Disable caching on the proxy routes.

   | Request | Destination |
   | --- | --- |
   | `/api/v1/*` | `https://fufu-ofqd.onrender.com/api/v1/*` |
   | `/health/*` | `https://fufu-ofqd.onrender.com/health/*` |
   | Existing file | Serve the file |
   | Other browser routes | Serve `/index.html` for navigation and refreshes |

3. Add the exact website origin, such as `https://app.example.com` without a trailing slash, to the API's `CORS_ALLOWED_ORIGINS`. Keep any existing origins you need. Never put backend credentials in the frontend.
4. On your website, check that `/health/ready` returns JSON and reloading `/sign-in` opens the app. Sign in and refresh to verify that the session persists.

## Keeping the two clients in sync

Build both clients from the same commit. They share the React Native screens, bottom tabs and API client. The web bundle uses React Native Web and keeps the same layout in a centered column up to 480 pixels wide. Rebuild both artifacts after a shared UI change. An already installed APK keeps its bundled code until updated.

Sign in to the same account on each device. Each has its own session. With both pointed at the same API, saved changes to profiles, photos, discovery, matches, community feeds and notifications refresh on the active screen every 12 seconds and when returning to the app. Open chats check every 5 seconds. Network time adds to these intervals. Unsaved drafts and navigation stay on the device.

To check a release, open Profile in both clients, save a change on one and watch for it on the other. Then pass a test profile on one while Discover is open on both. Check that the other deck advances and that a chat message arrives without reloading.

## Android endpoint

Set the native API origin in `frontend/src/config.ts`. Rebuild the Android APK when the API URL changes. Android uses a bearer session independent of the browser origin.

The app uses plain React Native and checked-in native source. Open `frontend/android` directly in Android Studio. Use the release script below to build a signed standalone APK locally; no Expo tooling, account, or cloud build is required. Signing credentials stay outside Git.

The owner supplied `https://fufu-ofqd.onrender.com` as the live API. The reproducible local build is `scripts/build-android.ps1`; see [Android release instructions](android-release.md) for SDK/JDK requirements, artifact locations and signing-key backup. No store submission is part of this handoff.

## Before inviting real users

Set a working support contact and update the currently local support screen; establish recovery/ownership checks, moderation coverage and backup retention. The current database contains fictional QA profiles. Review [release operations](release.md), [authentication](authentication.md) and [Cloudinary migration/deletion](cloudinary.md). Verify signup, uploads, discovery, matching, chat and deletion on a physical Android device against the hosted endpoint.
