# Local profiles for swiping and matching

Existing demo profiles continue working with password sign-in and Cloudinary. To create another demo set with this seed command, temporarily run the development API with `AUTH_MODE=local` and restore `AUTH_MODE=password` afterward. The command deliberately does not bypass password authentication. With that local mode running, from `backend/`:

```powershell
go run ./cmd/seed-demo -target-email android.alex.20261205@example.test
```

Use the email of the account you are testing in the emulator. It must be a synthetic `@example.test` address outside the reserved `demo.*` namespace. Finish onboarding, add a photo and dating bio, and enable discovery first. To see all six profiles, choose all genders and an age range of 18–30 (ages below are as of December 2026).

The command creates or updates these fictional adults, joins their interest communities, and uploads an original generated portrait for each:

| Profile | Age | Interests | Incoming like for your test account |
| --- | --- | --- | --- |
| Aanya | 24 | Design, development, food | Yes |
| Riya | 23 | Photography, travel, music | No |
| Tara | 25 | Design, books, film | No |
| Ishaan | 25 | Development, music, food | Yes |
| Kabir | 26 | Sports, gaming, food | No |
| Dev | 24 | Development, design, music | Yes |

Reload the app after seeding. Swipe right on **Aanya, Ishaan, or Dev** to create a real mutual match and open chat. Swiping right on the others records a one-sided like. Swipe left to pass; the rewind button restores passed profiles. The demo accounts do not automatically reply to chat messages. For two-sided chat testing, sign into `demo.<name>@example.test` in a second app/browser and send a reply there. In password mode, first set a password for that synthetic account using the [operator command](authentication.md).

Rerunning the command reuses the accounts and their existing photos. It updates their profile fields and restores discovery, but preserves existing likes, passes, blocks, matches, and messages. It never makes a decision on behalf of your target account. Already liked or matched people will therefore stay out of that account's deck; ended matches stay ended. Use a fresh onboarded test account and pass its email to the command for another complete match-testing round.

Only loopback API origins are accepted (default `http://127.0.0.1:8080`; override with `-api`). The API must expose development-only code-free sign-in. Staging/production are refused. All writes use the normal authenticated API, so reciprocal preferences, blocking, and matching rules still apply. Use compatible preferences; an ineligible incoming like stops the command with an explanation. Partial runs can be rerun. Sign-in rate limits still apply; wait ten minutes if you seed repeatedly and receive HTTP 429.

Profiles are defined in [profiles.json](../backend/cmd/seed-demo/profiles.json). Portraits and their exact generation prompts are in [photos/](../backend/cmd/seed-demo/photos/README.md). No session tokens or local database files are committed.
