# Delivery progress

Owner update: open beyond NITR; regular email verification; local development first. Provider selection and public beta are deferred.

| Phase | Status | Evidence |
| --- | --- | --- |
| 0 Foundation | Complete | Existing scaffold and verified database connection |
| 1 Rules and engineering baseline | Complete | Product/access matrix; Router tabs; fresh/repeated/tampered migration tests on PostgreSQL; Go tests/vet; lint/typecheck; Android/iOS/web exports. CI workflow configured; remote results are tracked in GitHub Actions. |
| 2 Accounts and trust | Complete locally | Email OTP through Mailpit; adult onboarding; cookie/CSRF and SecureStore sessions; private validated photos; reports/blocks; TOTP-protected moderation. PostgreSQL tests cover expired/reused/locked codes, age rejection, revocation, CSRF, photo isolation, MFA replay. Browser verified email delivery, onboarding, profile saving and reload persistence; lint/typecheck and all three bundle exports pass. |
| 3 Community feed | Complete locally | Joined feeds, posts, threaded replies, reactions, owner editing/deletion, notifications and scoped moderation; PostgreSQL authorization/pagination/idempotency tests; browser join → post → reply verified; lint/typecheck and Android/iOS/web exports pass. |
| 4 Discovery and matching | Complete locally | Separate opt-in profile/preferences, private photo permissions, reciprocal discovery, likes/passes and unique transactional matches. PostgreSQL concurrent-like, pause, unmatch, private-field and media-access tests pass. Browser verified preference saving and incomplete-profile rejection; lint/typecheck and all-platform exports pass. |
| 5 Messaging and lifecycle | Complete locally | Persistent chat, safe retries, read/unread state, focused polling, notification preferences, unmatch/reporting, support and deletion worker. PostgreSQL integration tests verify authorization and database/file purge. Browser send/reload verified. Go tests/vet, frontend lint/typecheck and all-platform exports pass. |
| 6 Beta preparation | Local tooling complete; public beta pending | Non-root API/worker images, isolated release Compose stack, health checks, operations/audit screens, configurable text policy and tested PostgreSQL restore. Providers, final policies, physical-device QA, signing, monitoring and staffed support remain external gates; see release.md. |
| 7 Evidence-based improvements | Awaiting beta evidence | No usage results will be fabricated |
| 8 Selected expansion | Awaiting feature selection | Candidates remain proposals |

Each phase is committed after its implementation checks pass. This file records actual completion and remaining release gates.

Release follow-up: the owner now wants a live app and standalone Android APK, will handle hosting, and selected email/password sign-in and Cloudinary for images. Password mode adds registration, sign-in, password changes and password-confirmed deletion without email codes. Existing accounts cannot be claimed by email; an operator must bootstrap passwords after checking ownership. See [authentication](authentication.md). All 10 existing local photos were copied to authenticated Cloudinary storage and verified byte for byte on 2026-12-05; the local API/worker now use Cloudinary. Existing Alex sessions, five discovery profiles and the Sam chat were verified intact. Live provider checks verified uploads, denied public originals/transforms, private downloads and deletion. Browser checks verified password login, photo display, password controls and deletion confirmation. The temporary QA account and its Cloudinary image were purged; the original 13 accounts and 10 photos remain. Go tests/vet, frontend lint/typecheck and Android/web exports pass. Public hosting and a signed APK remain pending; see the [hosting handoff](hosting-handoff.md).

Android follow-up: a local Pixel_8a emulator smoke test exercised the main member journey and found three frontend defects (native photo upload, authenticated image display, and edit labels). Fixes and the detailed [verification record](android-qa.md) accompany this follow-up; physical-device and public-beta gates remain open.

UI follow-up: the owner requested a Tinder-style interface. Discover, Explore/feed, chat and Profile were rebuilt and exercised on the Android emulator; see [UI verification](tinder-ui.md). Local onboarding now skips email codes and asks new accounts for name and birthday only; returning accounts retain data. Staging/production retain verification. See [onboarding verification](simple-onboarding.md).
