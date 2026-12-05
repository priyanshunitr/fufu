# Local verification record — 5 December 2026

The implementation targets a local MVP, not an active public beta. Synthetic accounts and isolated test schemas were used.

| Check | Result |
| --- | --- |
| Go unit and PostgreSQL integration suite | Passed; migrations, account verification, CSRF, media access, community membership, moderation scope, reciprocal discovery, concurrent likes/messages, read states, unmatch, reporting, support and deletion |
| Failed deletion retry | Passed; a simulated filesystem failure retains the cleanup job and a subsequent pass removes the data |
| Mail failure and configurable text policy | Passed; failed delivery invalidates the challenge, and screened text is not stored |
| Go race detector | Passed in Linux with PostgreSQL; Windows host lacks CGO, so Docker supplies the compiler environment |
| Go vet/build | Passed |
| Go vulnerability scan | No vulnerabilities found after updating the toolchain from 1.26.5 to 1.26.11 |
| Frontend lint/typecheck | Passed |
| Expo doctor | 20/20 passed; added the missing explicit expo-font peer dependency |
| npm audit | Zero reported vulnerabilities |
| Android/iOS/web JavaScript export | Passed; this is bundle validation, not a signed app or device test |
| Browser account flow | Local code delivery, sign-in, adult onboarding, profile save and reload persistence verified |
| Browser community flow | Join Developers → create a synthetic post → reply → persisted discussion verified |
| Browser dating settings | Preferences save; enabling an incomplete profile is rejected |
| Browser chat | Synthetic match conversation sends a message and preserves history after reload |
| Android emulator smoke test | Pixel_8a / API 34: sign-in, onboarding, community posts/replies, profile/photo upload, discovery/mutual match, two-way chat/read state, notifications and session persistence verified; three frontend defects fixed and retested. See [Android QA](android-qa.md). |
| Container rehearsal | Separate PostgreSQL/Mailpit/API/worker stack starts; migration job succeeds; API and worker health checks pass |
| PostgreSQL backup/restore | Custom-format archive restored into a new disposable database; user/post/message/migration counts agree |

The Go upgrade addresses standard-library advisories, including the [Go HTTP server advisory](https://pkg.go.dev/vuln/GO-2026-6859). Audits describe the database/tool results at the time they ran and should continue in CI.

GitHub CI is configured to run PostgreSQL integration tests with the race detector, vet/build, govulncheck, frontend lint/typecheck, npm audit and all-platform exports on pushes and pull requests. Check the repository Actions page for remote execution status.

Not performed: real-provider email delivery, production deployment, signed mobile builds, physical-device QA, real beta recruitment, operator training, third-party monitoring, media-provider recovery or store submission. The browser viewport override was ineffective in the current preview provider, so no phone-width browser result is claimed. [Release gates](release.md) remain authoritative.

5 December follow-up: [Tinder-style Android UI](tinder-ui.md) and [code-free local onboarding](simple-onboarding.md) passed their native checks. Go/PostgreSQL tests, vet, frontend lint/typecheck and all-platform exports passed. This changes local authentication only; release gates remain in effect.
