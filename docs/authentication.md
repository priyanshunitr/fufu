# Email and password

Set `AUTH_MODE=password` in the backend environment, run `go run ./cmd/migrate`, then restart the API. The app reads `/api/v1/auth/options` and shows sign-in and create-account forms. Registration needs an email and a password of 12–128 characters, followed by the existing adult onboarding. No email code is sent, and email addresses are not verified or treated as proof of identity.

Passwords are salted and hashed with Argon2id (19 MiB, two iterations, one lane). Concurrent hashing is bounded and signup/login/password changes are rate limited. Native tokens remain in SecureStore; web sessions use HttpOnly cookies and CSRF protection. Production requires HTTPS. Password mode does not register the local sign-in or email-code routes.

Account → Change password requires the current password and revokes other sessions. Sign-in checks the password again under a database lock before issuing a session, so a concurrent password change cannot be bypassed with the old password.

Account deletion in password mode requires the current password plus `DELETE`, without an email code. Existing privacy, session revocation and queued media cleanup rules apply.

## Existing accounts and recovery

Accounts created by the old local/email-code flow initially have no password. Registration cannot claim these accounts just by entering their email. The operator can set a password after independently verifying ownership:

```powershell
cd backend
go run ./cmd/set-password -email existing@example.test -password-file .local/private-password.txt
```

Create the password file privately, never pass passwords on the command line, and remove the file after use. This command requires database access and revokes all of that account's sessions. It is suitable for the known synthetic test accounts and verified owner-assisted recovery, not an automatic response to an unverified support ticket. Never reset a real account solely because someone supplies its email address.

Self-service password reset is not implemented; an email provider and verified recovery channel are still needed for that. The app's help link opens the support form. A support owner/contact must be configured before accepting real users.

## Local alternatives

`AUTH_MODE=local` retains email-only sign-in for development, and is rejected in staging/production. `AUTH_MODE=email_code` retains the original email-code flow when deliberately selected with a configured email provider. An unset mode defaults to local in development and password elsewhere, preserving existing local environments; new `.env.example` files select password explicitly.

## Verification

Backend integration tests cover signup, duplicate/legacy account protection, wrong-password rejection, suspended accounts, native and cookie sessions, password changes, session revocation and disabled bypass routes. Run against the isolated local `fufu_test` database, never production:

```powershell
$env:TEST_DATABASE_URL='postgres://fufu:fufu_dev_only@localhost:5432/fufu_test?sslmode=disable'
go test ./...
```
