# Accounts and local verification

The app accepts regular email addresses and requires adult onboarding. It does not claim to verify a person's identity or student status.

## Local email

`docker compose --env-file backend/.env up -d --wait` starts PostgreSQL and Mailpit. Mailpit captures messages at `http://localhost:8025`; SMTP listens only on `127.0.0.1:1025`. Sign-in emails are not sent externally. Use addresses under `example.test` for manual QA.

Set a random `AUTH_SECRET` of at least 32 characters in `backend/.env`. Generate one locally using PowerShell:

```powershell
[Convert]::ToHexString([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
```

Keep the key stable: it protects verification challenges and encrypts administrator MFA secrets. The API rejects the example placeholder. Never commit the real key.

## Account API contracts

All paths below are relative to `/api/v1`. Errors use the JSON envelope documented in `api-conventions.md`.

| Method/path | Input | Result |
| --- | --- | --- |
| `POST /auth/request-code` | `email` | 202 generic delivery message; same-address resend interval 60 seconds |
| `POST /auth/verify-code` | `email`, six-digit `code`, `client`: `native` or `web` | `csrf_token`; native additionally receives `token`; web receives an HttpOnly SameSite=Strict cookie |
| `GET /me` | Session | Own id/email/display_name/bio/interests/birth_date/onboarded/role/csrf_token |
| `POST /me/onboarding` | `display_name`, `birth_date` in YYYY-MM-DD, `accept_rules`: true | Own account; birthday is set once and must be 18+ |
| `PATCH /me/community-profile` | `display_name`, `bio`, `interests` (catalog IDs) | Updated own account |
| `GET /interests` | Session | Catalog `items` with id/name |
| `POST /auth/logout` | Session + web CSRF | 204; revokes session and clears cookie |
| `GET /me/sessions` | Session | Own session metadata, including `current`; no credentials |
| `DELETE /me/sessions/:id` | Session + web CSRF | 204; own sessions only |
| `POST /me/photos` | Authenticated multipart `photo` | 201 with media id; JPEG/PNG up to 6 MB and 4096 pixels/side; maximum six photos |
| `GET /me/photos` | Session | Own media IDs |
| `GET /media/:id` | Session and photo visibility authorization | Private JPEG, no-store |
| `DELETE /me/photos/:id` | Owner session | 204 |
| `PUT/DELETE /me/blocks/:user_id` | Adult session | 204, idempotent |
| `GET /me/blocks` | Adult session | Own block list |
| `POST /reports` | `user_id`, `category`, `details` | 201 report id; categories spam/harassment/inappropriate/privacy/other |
| `GET /me/reports` | Adult session | Own report status, excluding internal review notes |
| `POST /admin/step-up` | Staff session, authenticator `code` | Ten-minute moderation access; code replay is rejected |
| `GET /admin/reports` | Recently MFA-verified staff session | Report queue |
| `PATCH /admin/reports/:id` | Verified staff; `action`: reviewed/warn/suspend, `note` | 204; records an audit entry; staff accounts cannot be suspended through this action |

Codes expire after ten minutes and five attempts. Sessions expire after seven days. A code is consumed atomically with session creation. Mutations from cookie sessions require `X-CSRF-Token`; native bearer sessions do not use cookies. All account-status and object-access checks run on the server.

## Local moderator setup

Create and onboard a normal account first, then from `backend/` run:

```powershell
go run ./cmd/admin --email YOUR_LOCAL_TEST_EMAIL
```

The command writes an authenticator provisioning URI into an ignored `.local/admin-<id>.txt` file. Import it into your authenticator and remove the provisioning file afterward. The app's Profile → Moderation screen requires a fresh authenticator code. The bootstrap command refuses to run outside development mode and does not silently rotate existing MFA.

## Deletion design

Account deletion will be implemented in Phase 5. It immediately revokes sessions and disables discovery/interactions, then a retried worker removes owned content, private media, and account data. Comment threads preserve text-free tombstones where needed. Production backup retention and any narrowly retained report evidence must be disclosed before real-user release. No interface currently promises completed deletion before that endpoint exists.
