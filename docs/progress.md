# Delivery progress

Owner update: open beyond NITR; simple email/password sign-in; Neon PostgreSQL and authenticated Cloudinary photos. The owner handles hosting and supplied the Render API origin. Public beta operations and physical-device QA remain pending.

| Phase | Status | Evidence |
| --- | --- | --- |
| 0 Foundation | Complete | Existing scaffold and verified database connection |
| 1 Rules and engineering baseline | Complete | Product/access matrix; Router tabs; fresh/repeated/tampered migration tests on PostgreSQL; Go tests/vet; lint/typecheck; Android/iOS/web exports. CI workflow configured; remote results are tracked in GitHub Actions. |
| 2 Accounts and trust | Complete locally | Email OTP through Mailpit; adult onboarding; cookie/CSRF and SecureStore sessions; private validated photos; reports/blocks; TOTP-protected moderation. PostgreSQL tests cover expired/reused/locked codes, age rejection, revocation, CSRF, photo isolation, MFA replay. Browser verified email delivery, onboarding, profile saving and reload persistence; lint/typecheck and all three bundle exports pass. |
| 3 Community feed | Complete locally | Joined feeds, posts, threaded replies, reactions, owner editing/deletion, notifications and scoped moderation; PostgreSQL authorization/pagination/idempotency tests; browser join → post → reply verified; lint/typecheck and Android/iOS/web exports pass. |
| 4 Discovery and matching | Complete locally | Separate opt-in profile/preferences, private photo permissions, reciprocal discovery, likes/passes and unique transactional matches. PostgreSQL concurrent-like, pause, unmatch, private-field and media-access tests pass. Browser verified preference saving and incomplete-profile rejection; lint/typecheck and all-platform exports pass. |
| 5 Messaging and lifecycle | Complete locally | Persistent chat, safe retries, read/unread state, focused polling, notification preferences, unmatch/reporting, support and deletion worker. PostgreSQL integration tests verify authorization and database/file purge. Browser send/reload verified. Go tests/vet, frontend lint/typecheck and all-platform exports pass. |
| 6 Beta preparation | Local tooling and signed APK complete; public beta pending | Non-root API/worker images, isolated release Compose stack, health checks, operations/audit screens, configurable text policy and tested PostgreSQL restore. Signed Android APK targets the owner's Render API. Hosted worker operations, final policies, physical-device QA, monitoring and staffed support remain external gates; see release.md. |
| 7 Evidence-based improvements | Awaiting beta evidence | No usage results will be fabricated |
| 8 Selected expansion | Awaiting feature selection | Candidates remain proposals |

Each phase is committed after its implementation checks pass. This file records actual completion and remaining release gates.

Discovery performance follow-up (6 December 2026): the client retains a profile queue, preloads the next 10 cover photos, advances cards without waiting for save requests, and refills in the background. Delayed-response and retry tests pass; see [buffer behavior and validation](discovery-buffer.md). A rebuilt APK is needed for installed devices.

Material UI follow-up (6 December 2026): shared color roles, typography and controls now drive a quieter onboarding flow and consistent main screens. Mobile-sized browser checks used isolated sample data; typecheck, lint, onboarding tests and Android export pass. See [design and verification notes](material-ui.md). A new APK is needed to deliver the changes to installed devices.

Onboarding follow-up (6 December 2026): signup now collects a photo, bio and dating preferences before opening the main tabs. “Start swiping” enables discovery only after the profile is successfully saved. Existing unfinished accounts resume setup; complete paused accounts remain paused. See [dating onboarding](dating-onboarding.md). This frontend change requires a new APK; the previous release artifact is unchanged.

Release follow-up: the owner now wants a live app and standalone Android APK, will handle hosting, and selected email/password sign-in and Cloudinary for images. Password mode adds registration, sign-in, password changes and password-confirmed deletion without email codes. Existing accounts cannot be claimed by email; an operator must bootstrap passwords after checking ownership. See [authentication](authentication.md). All 10 existing local photos were copied to authenticated Cloudinary storage and verified byte for byte on 2026-12-05; the local API/worker now use Cloudinary. Existing Alex sessions, five discovery profiles and the Sam chat were verified intact. Live provider checks verified uploads, denied public originals/transforms, private downloads and deletion. Browser checks verified password login, photo display, password controls and deletion confirmation. The temporary QA account and its Cloudinary image were purged; the original 13 accounts and 10 photos remain. Go tests/vet, frontend lint/typecheck and Android/web exports pass. The owner-supplied Render API has now passed readiness and authenticated data/photo checks, and a signed standalone APK has been built; see the [Android release record](android-release.md) and [hosting handoff](hosting-handoff.md).

Android follow-up: a local Pixel_8a emulator smoke test exercised the main member journey and found three frontend defects (native photo upload, authenticated image display, and edit labels). Fixes and the detailed [verification record](android-qa.md) accompany this follow-up; physical-device and public-beta gates remain open.

UI follow-up: the owner requested a Tinder-style interface. Discover, Explore/feed, chat and Profile were rebuilt and exercised on the Android emulator; see [UI verification](tinder-ui.md). Local onboarding now skips email codes and asks new accounts for name and birthday only; returning accounts retain data. Staging/production retain verification. See [onboarding verification](simple-onboarding.md).


## 2026-12-06 — Plain React Native migration

The owner requested removal of Expo while preserving the app. Expo dependencies,
Router, config plugins and generated-native workflow were replaced with React
Native CLI, React Navigation, and owned Android/iOS projects. Screens now live in
`frontend/src/screens`; the explicit catalog is in `frontend/App.tsx`.

Native replacements cover secure session storage, UUIDs, icons, gradients,
photo selection/cropping/upload, authenticated images and the ten-cover prefetch.
A checked-in FastImage patch keeps private images out of persistent caches.
The package ID and existing release signing key are retained. Existing native
installations need one fresh sign-in; server-side account data is unchanged.
Android Studio's default debug variant embeds JS; metroDebug optionally uses
Metro/Fast Refresh. The release script builds the owned project directly.

Checks completed: lint, TypeScript, 20 tests, web production build,
Android and iOS JS bundles, and zero npm audit vulnerabilities. Browser fixture checks
covered onboarding into discovery, a swipe/match, all four tabs, community feed,
profile and back navigation. The hosted API is healthy and reports password
sign-in. Its CORS policy rejects localhost:8081, so browser tests used local
fixtures; Android requests do not use a browser Origin header.

The Android debug build passed for arm64-v8a and x86_64, installed on Pixel_8a,
and opened the sign-in screen with native icons and no Metro server. The emulator
control tool stopped responding during credential entry, so native authenticated
swiping, chat, secure-session persistence, and photo picking/cropping/upload remain
manual smoke-test items. Browser fixture checks do not establish native coverage.
The final debug APK was rebuilt, installed and launched against the Render API.
Inspection confirmed its bundled JS, Ionicons font, both architectures, the Render
origin, and absence of the temporary fixture origin. Startup logcat contained no
AndroidRuntime or ReactNativeJS errors.
iOS native compilation requires macOS and is not claimed as verified here.
Release follow-up: the requested signed 1.0.1 APK was subsequently built against
Render with the existing key. Signature, update-certificate consistency, bundled
assets, API origin, secret exclusion and 16 KiB ZIP alignment checks passed. See
the [release record](android-release.md). Release-mode interaction testing remains
pending; no native smoke-test coverage beyond the checks above is implied.

## 2026-12-06 — Photo grid wrapping fix

The owner reported that adding a third photo left an empty grid while the counter
still read 3/6. The same state was observed on the Android emulator. The editor
now measures its available width and gives each of its three columns an explicit
width and height, replacing percentage widths and aspect-ratio sizing around
absolute-positioned images. The count hint now describes the main photo once
photos exist. The shared editor covers onboarding and Edit photos.

Lint, TypeScript, all 20 frontend tests and the web build passed. A debug build
with isolated photo fixtures also passed. Escape stopped Computer Use during the
follow-up, so visual verification of the fixed three/six-photo states remains
pending. The test entry point and API configuration were restored; no live
photos were modified or deleted. Version 1.0.2 also includes the six-character
password hints; the backend must deploy the password-policy commit separately.
