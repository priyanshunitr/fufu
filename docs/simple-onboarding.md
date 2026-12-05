# Simple local onboarding verification

Date: 5 December 2026.

Historical verification: the current signup flow now includes [dating profile setup](dating-onboarding.md), and the live app uses [email/password authentication](authentication.md). The checks below describe the earlier local flow.

In APP_ENV=development, POST /api/v1/auth/local-sign-in accepts an email and client type and creates a normal persisted session without sending or checking an email code. The address selects a local account; it does not establish email ownership. The endpoint is not registered in staging/production. GET /api/v1/auth/options lets the frontend choose the correct flow without assuming the environment.

First-time local users enter their email, first name and birthday across two short screens. Continuing explicitly accepts the linked community rules. Birthday validation remains on the server and requires age 18+. Photos, interests and dating setup stay optional until discovery is enabled. The onboarding back button signs out so the email can be corrected.

## Verified on Android

- Signed out of Alex and entered a new synthetic Jamie email. Continue led directly to onboarding, with no code prompt.
- Entered Jamie and 2002-04-15. Continue opened Discover; the stored account was onboarded with the expected name.
- Confirmed Mailpit had no sign-in email for Jamie.
- Tested another new email, then used onboarding Back to return to email entry.
- Signed in as the existing Alex email without a code. Onboarding was skipped; profile, match and community data remained available.

## Automated checks

Go/PostgreSQL tests cover the disabled-by-default endpoint, reported authentication mode, invalid email/client rejection, adult enforcement, returning-account identity, suspended-account rejection, no email sending, native sessions and web cookie/CSRF protection. The existing OTP integration suite remains passing. Frontend lint, typecheck and all-platform exports pass.

Account deletion and privileged moderation retain their existing confirmation/MFA requirements. Real-provider email and production activation remain outside this local change.
