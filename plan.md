# fufu — Project Plan

Updated: 5 December 2026

Status: Local MVP phases 1–5 implemented and committed separately. Phase 6 local release tooling is prepared; public beta, evidence-based improvements and selected expansions remain gated as recorded in [phase progress](docs/progress.md).

Implementation update (5 December): the owner clarified that access is **not restricted to NITR students**, and requested local development first with providers undecided. Regular email verification replaces student eligibility checks throughout this original plan. The project keeps its campus-inspired design and an 18+ age requirement. [Product rules](docs/product-rules.md) and [phase progress](docs/progress.md) track the current implementation decisions and supersede the earlier student-only assumptions below.

Latest owner update (5 December): use a Tinder-style mobile interface for now. Local development sign-in skips email codes; first-time onboarding asks only for name and birthday. Returning accounts keep their existing data. Staging/production verification remains enabled. Communities now live under Explore; Discover is the first tab.

## 1. Product direction and agreed decisions

Build an independent, campus-inspired dating app open beyond NIT Rourkela, with interest-based communities where people can participate in posts and discussions.

The intended experience is: join relevant communities, express your personality, discover compatible people, and connect when interest is mutual. Community participation should be useful even when a member is not actively dating.

### Confirmed by the project owner

| Decision | Agreed direction |
| --- | --- |
| Initial audience | Campus-inspired, open beyond NIT Rourkela |
| Frontend | React Native in `frontend/` |
| Backend | Go in `backend/` |
| Database | PostgreSQL |
| Backend configuration | `backend/.env`, with a committed `.env.example` |
| Communities | Interest-based communities, including Developers and Designers |
| Community format | A feed with posts and discussions |

### Working proposals used in this plan

These make the project concrete but can be revised before their implementation:

- Admit users aged 18 or over across the app.
- Support community participation with dating discovery as a separate opt-in.
- Start with a small set of admin-created communities.
- Verify control of a regular email inbox; no institute-domain restriction.
- Allow private one-to-one messaging after a mutual dating match.
- Launch a small, invited campus beta before a wider release.
- Use plain React Native/TypeScript and the existing Go `net/http`/`pgx` foundation. Expo was removed at the owner's request on 2026-12-06.

An institute email proves control of that address, not age, identity, or necessarily current student status. The app must accurately describe what its verification badge means. Do not imply official institute affiliation.

## 2. Goals and scope

### Product goals

1. Give students a natural reason to interact through shared interests.
2. Make dating intentions and visibility understandable and controllable.
3. Support useful community discussions and mutually wanted conversations.
4. Make blocking, reporting, and account controls available from the beginning.
5. Keep the first release small enough to build, moderate, and improve with student feedback.

### Proposed MVP

- Student eligibility checks, 18+ onboarding, authentication, and account settings.
- Community identity and an optional dating profile.
- Community directory, join/leave, a joined-community feed, text posts, comments, replies, and post reactions.
- Dating preferences, discovery, likes/passes, mutual matches, and text messaging.
- In-app notifications and notification preferences.
- Reporting, blocking, content moderation, and administrative tools.
- Account deletion and a documented data retention policy.
- A tested staging environment, CI checks, monitoring, and database backups.

### Later candidates — not committed MVP features

- Campus date plans and community meetups.
- Fest companion modes around campus events.
- Private mutual-crush reveals between participating users.
- Double dates with individual consent from every participant.
- Shared question games and richer personality prompts.
- Community image posts, polls, bookmarks, and user-created communities.
- Push notifications after the core interaction and privacy controls work reliably.
- Alumni or other campuses, monetization, and recommendation experiments.

Assess each later feature against beta feedback and moderation capacity before adding it to a milestone.

## 3. Current repository status

### Complete

- [x] React Native application with TypeScript and a welcome screen (initial Expo scaffold later migrated to plain React Native).
- [x] Go API with environment configuration and graceful shutdown.
- [x] PostgreSQL connection pool and Docker Compose database.
- [x] `GET /health/live` and `GET /health/ready`.
- [x] Development frontend-to-API-to-database connection check.
- [x] Backend readiness/CORS tests, frontend lint and typecheck commands.
- [x] Android, iOS, and web JavaScript bundle exports verified during setup.
- [x] Backend environment files placed in `backend/`; local secrets ignored by Git.
- [x] Initial setup pushed to GitHub in separate backend, frontend, and documentation commits.
- [x] Local setup instructions in [README.md](README.md).

### Not implemented yet

All product features, application tables and migrations, authentication, uploads, moderation UI, deployment infrastructure, and native-device acceptance testing remain to be built. Existing health checks do not provide application authentication or authorization.

## 4. Primary user journeys

### A. Join the app

1. Read a concise explanation of eligibility, community visibility, and dating visibility.
2. Complete the agreed age and student eligibility checks.
3. Verify the account email and establish a session.
4. Choose a display name, interests, and optional community avatar/bio.
5. Join suggested communities; allow this step to be skipped.
6. Choose whether to enable dating discovery.
7. If enabled, complete the required dating profile and reciprocal matching preferences.
8. Land in Communities, with Discover available when dating is enabled.

An incomplete dating profile must not prevent an otherwise eligible member from participating in communities.

### B. Participate in a community

1. Browse the community directory and its descriptions/rules.
2. Join Developers, Designers, or another available community.
3. Read the community feed or the combined feed of joined communities.
4. Publish a post, react to another post, or join a discussion.
5. Receive an in-app notification when someone replies.
6. Edit/delete owned content, report content, block a member, or leave the community.

### C. Make a dating connection

1. Explicitly enable discovery and set preferences.
2. See eligible, discoverable people who meet reciprocal preferences.
3. Express interest or pass; community participation can supply conversation context when voluntarily displayed.
4. Create one match when both people express interest.
5. Open a private text conversation.
6. Unmatch, block, report, or pause discovery at any time.

Joining the same community does not create a match or permission to send a private message.

## 5. Feature requirements

### 5.1 Accounts and authentication

- Proposed first method: passwordless email verification codes, subject to student-email deliverability testing.
- Confirm allowed student address formats and treatment of postgraduate, doctoral, graduating, and former students.
- Use generic authentication responses, expiring single-use challenges, resend limits, attempt limits, and throttling by account and network source.
- Store verification challenges using a keyed hash; do not store or log plaintext codes.
- Provide logout, session expiry, session revocation, and a way to sign out other devices.
- Recheck account status on protected requests; suspension/deletion must revoke access.
- Define account recovery and re-verification before opening the beta.
- Require stronger authentication for administrative accounts before moderation access is deployed.

Use OWASP's guidance when implementing authentication responses, throttling, and sensitive account changes. [Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)

### 5.2 Community identity and dating profile

Maintain separate response models and visibility rules for:

- **Community identity:** display name, optional avatar, and a short interest-oriented bio.
- **Dating profile:** photos, age display, optional personal prompts, intentions, and discoverability.
- **Private account data:** email, date of birth or eligibility evidence, sessions, reports, and preferences that the user has not chosen to display.

Proposed dating profile fields: display name, bio, a small photo set, interests, optional prompt answers, optional year/program, and dating intentions. Define required fields and photo limits during the profile milestone.

Offer active/paused discovery. Consider a later visibility mode where only liked people can discover the user; do not promise this mode before its authorization rules are implemented.

Community posts can identify their authors even when those authors pause dating. Explain this distinction in the UI. Private email, date of birth, and matching preferences must never leak through community or member endpoints.

### 5.3 Communities

- Seed Developers and Designers; choose a few additional communities with students before beta.
- Suggested additions: Music, Gaming, Photography, and Sports.
- Each community has a name, slug, description, icon, rules, and lifecycle status.
- Directory metadata is visible to eligible signed-in users.
- Proposed MVP access: reading the full feed, posting, reacting, and commenting require active membership.
- Join/leave operations are idempotent; enforce one membership per user/community.
- Keep membership badges on dating profiles optional.
- Start without a browsable member directory; add it only with explicit visibility rules.
- Leaving removes feed access and subscriptions. Previously authored content remains until deleted or moderated; explain this before the user leaves and provide a content-management route.
- Archived communities are read-only for existing members, with no new joins or posts.

### 5.4 Posts and discussions

- A post belongs to exactly one community and has one author.
- MVP content: plain text with an optional title and safely rendered links.
- Provide creation, editing, deletion, post detail, and a clear edited indicator.
- Support comments and one level of replies. Deeper replies remain within the same thread.
- Start with one reversible post reaction; reactions and dating likes are distinct actions and records.
- Feed order is newest first, with cursor pagination and pull-to-refresh.
- Add a community filter to the joined-community feed.
- Empty states suggest communities or a useful first-post prompt; show loading, retry, and offline states.
- Set documented length, pagination, and request-rate limits before implementing endpoints.
- Moderation applies to post/comment content, links, edits, and author status.
- Deleted comments with replies use a tombstone so the discussion remains understandable without retaining the public text.
- Exclude removed content and blocked authors consistently from feeds, search, previews, and notifications.

Community photos, rich embeds, ranking algorithms, polls, and anonymous posting are outside the proposed first release.

### 5.5 Discovery and matching

- Return only eligible, active users with a complete, enabled dating profile.
- Enforce both users' age/gender preferences, blocks, and discoverability before ranking.
- Start with understandable signals: shared voluntarily displayed interests, compatible intentions, and fresh candidates.
- Use only community memberships that users opted to expose as a dating signal.
- Support like, pass, match listing, and unmatch.
- A repeated like must not create duplicate records or notifications.
- Create a mutual match transactionally; concurrent likes must still create exactly one match.
- Agree whether and when passed profiles can reappear. Do not automatically recreate an unmatched connection.
- Show honest empty states when the eligible pool is exhausted.

### 5.6 Messaging and notifications

- Allow text messages only within an active mutual match.
- Persist messages before confirming delivery and order them with stable server identifiers.
- Use a client message ID to make retries idempotent.
- Implement paginated history, unread counts, reconnect recovery, and local pending/failed states.
- Start with authenticated HTTP requests and short polling while a chat is open for the closed beta; evaluate WebSockets before wider rollout based on latency and operational needs.
- On unmatch, make the conversation read-only and removable from the user's inbox. Blocking immediately stops further communication and new notifications.
- Preserve an authorized reporting path for past messages after unmatch; moderators access only the evidence needed for the report.
- In-app notifications cover matches, messages, and discussion replies. Community subscriptions and dating alerts have separate preferences.
- Persist notification jobs with the originating action so failures can be retried without duplicating notifications.
- When push is added, request permission in context and default to generic previews that do not expose message text or dating activity on the lock screen.

### 5.7 Reports, moderation, and account controls

- Members can report profiles, posts, comments, and messages, and block accounts from relevant screens.
- Blocking is enforced in both directions across discovery and direct interactions; apply a consistent hidden-content policy in shared discussions.
- Add a moderation queue with target, category, evidence, status, assigned reviewer, and an action history.
- Define warning, content removal, temporary restriction, suspension, and appeal/review workflows.
- Define a configurable content-screening policy plus human escalation for objectionable material.
- Restrict community moderators to assigned communities. Platform moderators handle account/dating reports; administrators manage roles and configuration.
- Log privileged actions and require server-side authorization on every moderation route.
- Publish community rules, a support contact, and a realistic moderation response target before accepting beta users.
- Support account deletion, session revocation, content/media cleanup, and a clear explanation of any narrowly retained report evidence.

Review distribution requirements before store submission. Apple's user-generated-content requirements inform reporting, blocking, filtering, and support design. [App Review Guidelines, section 1.2](https://developer.apple.com/app-store/review/guidelines/#user-generated-content)

## 6. Proposed navigation and design

Use four primary tabs:

| Tab | Main screens |
| --- | --- |
| Discover | Dating opt-in/completion, candidate profiles, preferences |
| Communities | Joined feed, directory, community detail, post detail, composer |
| Chats | New matches, conversations, unread messages |
| Profile | Own identity/profile, community badges, privacy, notifications, account controls |

Onboarding and authentication sit outside the tab navigation. Moderation screens are role-restricted and can initially use a separate web-friendly route group in the same frontend.

Design work must include small-screen layouts, large-text support, keyboard handling, screen-reader labels, accessible contrast, touch targets, photo-loading states, and empty/error states. Product screens should explain user choices; development diagnostics remain development-only.

## 7. Technical architecture

### Existing foundation and proposed additions

| Area | Direction |
| --- | --- |
| Mobile/frontend | Plain React Native + TypeScript |
| Navigation | React Navigation native stack and bottom tabs; explicit screen catalog in `frontend/App.tsx` |
| API | One modular Go application using the existing HTTP server |
| Database | PostgreSQL with `pgx`, versioned migrations, foreign keys, and transactions |
| Files | Private object storage for profile photos; provider to be selected |
| Email | Transactional email provider; provider and sending domain to be selected |
| Background work | Small PostgreSQL-backed job/outbox worker for email, notifications, and deletion |
| Deployment | Separate development, staging, and production configuration |
| Observability | Structured redacted logs, error tracking, request metrics, and health checks |

Keep the first release in a modular monolith. Introduce additional infrastructure only when measured needs justify it.

### Frontend organization

```text
frontend/src/
  screens/             Explicitly registered React Navigation screens
  navigation/          Route catalog and navigation helpers
  platform/            Native and web storage, images, photo picker
  features/
    auth/
    profiles/
    communities/
    discovery/
    messaging/
    moderation/
  components/          Reusable UI
  lib/                 API client, session handling, shared utilities
  theme/               Colors, spacing, typography
```

`App.tsx` registers every screen explicitly. Native projects are owned source in `frontend/android` and `frontend/ios`. Preserve feature hooks and clear private cached data on logout/account switch.

React Navigation handles native and web routes. Android Studio debug embeds JavaScript; Metro is optional through the metroDebug variant. See [Android setup](docs/android-release.md).

### Backend organization

```text
backend/
  cmd/api/             HTTP API entry point
  cmd/worker/          Added when background jobs are introduced
  internal/
    config/
    database/
    httpapi/
    auth/
    users/
    profiles/
    communities/
    discovery/
    messaging/
    moderation/
    notifications/
    media/
  migrations/
  .env.example
```

Add domain packages as their features are built. Keep request parsing, business rules, and database access testable. Version the API under `/api/v1`; retain the existing health endpoints.

### Sessions, media, and configuration

- Proposed session model: random opaque session tokens, with only token hashes stored on the server and explicit expiry/revocation.
- Native apps store session credentials through react-native-keychain using Android Keystore/iOS Keychain. Browser sessions remain HttpOnly cookies.
- For web, use Secure/HttpOnly cookies in production with a defined SameSite and CSRF policy. Native bearer-token and browser-cookie flows must share the same authorization rules.
- Extend the existing CORS middleware for the implemented write methods and browser session flow; configure exact allowed origins.
- Authorize photo upload and retrieval server-side; validate file type/size, strip metadata, and use bounded, expiring access to private files.
- Recheck profile visibility when issuing media access. Keep access lifetimes short and revoke/delete files during account cleanup; previously downloaded images cannot be recalled.
- Keep database, mail, storage, signing/hash keys, and service credentials in backend configuration or deployment secrets.
- Only public client settings belong in `frontend/.env`. Preserve committed examples with placeholders and local defaults.
- Continue using `docker compose --env-file backend/.env ...` for local PostgreSQL.

## 8. Draft data model

This is a logical model to refine milestone by milestone, not an instruction to create every table immediately.

| Area | Entities | Important rules |
| --- | --- | --- |
| Identity | `users`, `verification_challenges`, `sessions` | Unique normalized email; private eligibility data; expiring/revocable credentials |
| Profiles | `community_profiles`, `dating_profiles`, `profile_photos`, `dating_preferences` | Separate public/private projections; explicit discoverability |
| Interests | `interests`, `user_interests` | Unique user/interest pair |
| Communities | `communities`, `community_memberships` | Unique slug and user/community pair; membership role/status |
| Discussions | `posts`, `comments`, `post_reactions` | Community/author references; reply parent must belong to the same post; unique user/post reaction |
| Dating | `dating_actions`, `matches` | No self-like; unique directed action; canonical unique user pair for matches; explicit match status |
| Messages | `messages`, `conversation_read_states` | Messages reference a match; unique match/sender/client-message ID; membership checked on access |
| Safety | `blocks`, `reports`, `moderation_actions`, `role_assignments` | Unique directed block; valid report target; scoped roles and auditable decisions |
| Notifications | `notifications`, `notification_preferences`, `outbox_jobs` | Idempotency keys; recipient ownership; retries and failure status |
| Later push support | `push_devices` | Token ownership, rotation, and logout cleanup |

Use database constraints for uniqueness and referential integrity, not just handler checks. For reports, use checked nullable foreign keys or a target registry so exactly one valid target exists.

Use UTC timestamps and stable identifiers. Add indexes for membership lookups, community feeds, comment threads, match lookup, message history, unread notifications, and moderation queues. Feed/message cursors should use a stable `(created_at, id)` ordering. Test migrations on an empty database and an upgraded database.

Define deletion/retention behavior for each entity before launch. Soft deletion is a visibility mechanism, not permanent erasure; purge jobs must cover database rows, files, cached content, and backup retention rules.

## 9. Proposed API surface

Only the health endpoints exist today. The following routes are a planning draft; document final request/response schemas in OpenAPI as each slice is implemented.

| Area | Main routes |
| --- | --- |
| Authentication | `POST /api/v1/auth/request-code`, `POST /api/v1/auth/verify-code`, `POST /api/v1/auth/logout`, session list/revoke |
| Account | `GET/PATCH/DELETE /api/v1/me` |
| Profiles | `GET/PATCH /api/v1/me/community-profile`, `GET/PATCH /api/v1/me/dating-profile`, `GET/PATCH /api/v1/me/preferences` |
| Media | Authorized upload initialization/finalization and photo removal |
| Communities | `GET /api/v1/communities`, `GET /api/v1/communities/:id`, `PUT/DELETE /api/v1/communities/:id/membership` |
| Feed/posts | `GET /api/v1/feed`, `GET/POST /api/v1/communities/:id/posts`, `GET/PATCH/DELETE /api/v1/posts/:id` |
| Discussions | `GET/POST /api/v1/posts/:id/comments`, `PATCH/DELETE /api/v1/comments/:id`, `PUT/DELETE /api/v1/posts/:id/reaction` |
| Dating | `GET /api/v1/discovery`, `POST /api/v1/dating-actions`, `GET /api/v1/matches`, `DELETE /api/v1/matches/:id` |
| Messaging | `GET/POST /api/v1/matches/:id/messages`, read-state update |
| Notifications | `GET /api/v1/notifications`, read-state and preference updates |
| Safety | `POST /api/v1/reports`, own block list and block/unblock routes |
| Administration | Role-authorized community, report, moderation-action, and account-status routes |

Every protected endpoint needs authentication, object-level authorization, bounded input, consistent error responses, and rate limits appropriate to the action. Retryable operations need explicit idempotency behavior. Avoid returning private fields by reusing unrestricted database structs as JSON responses.

## 10. Delivery roadmap

The sequence is dependency-based. Estimate dates after agreeing team capacity, providers, and the decisions in section 14. Build vertical slices that include the schema, API, UI, and relevant checks.

| Phase | Work | Completion criteria |
| --- | --- | --- |
| 0 — Foundation | Existing app/API/database scaffold | **Complete:** development stack connects and setup is documented |
| 1 — Product rules and engineering baseline | Finalize eligibility, visibility, identity fields, community rules; introduce Router, migrations, API conventions, and CI | Screen flow and access matrix documented; migrations work from empty DB; CI runs existing checks |
| 2 — Account and trust foundation | Verification, sessions, onboarding, roles, blocking/reporting primitives, deletion design, private media pipeline | Two test users can onboard and revoke sessions; unauthorized requests and expired/reused codes fail; report queue is accessible only to authorized staff |
| 3 — Community vertical slice | Directory, joins, combined feed, posts, comments/replies, reactions, editing/deletion, moderation | Two eligible users can discuss a post end to end; outsiders cannot read restricted content; block/removal policies work across feed/detail/notifications |
| 4 — Dating profiles and discovery | Profile photos/prompts, preferences, visibility, discovery, likes/passes, transactional matching | Reciprocal preferences and private-profile access enforced; concurrent likes create exactly one match; community-only users stay out of discovery |
| 5 — Conversations and account lifecycle | Persistent text chat, unread states, notifications, unmatch, deletion/purge implementation, support flow | Only active matches can send messages; retries do not duplicate messages; blocking/revocation stops communication; deletion completes across storage |
| 6 — Closed campus beta | Staging/release builds, device QA, operator training, backups/restore, invited adult student cohort | Launch gates in section 12 pass; critical defects resolved; moderation owner and support process operating |
| 7 — Improve from evidence | Feed usability, onboarding friction, matching quality, optional push/realtime improvements | Each change has a measured problem, hypothesis, and outcome |
| 8 — Selected expansion | Evaluate date plans, fest mode, mutual crushes, double dates, richer communities | Implement only the options selected after beta feedback |

Moderation and authorization ship with each feature, not as a final cleanup phase. Phase 2 introduces reusable controls; phases 3–5 apply them to each content type.

## 11. Testing and engineering workflow

### Meaningful automated checks

- **Backend unit tests:** visibility rules, eligibility transitions, matching rules, input validation, and moderation permissions.
- **PostgreSQL integration tests:** migrations, concurrent mutual likes, duplicate requests, membership checks, message access, and deletion behavior.
- **Frontend tests:** onboarding transitions, feed pagination/retry behavior, composer failures, private-profile states, and chat retry/reconnect behavior.
- **End-to-end tests:** account setup → join → post → reply; dating opt-in → mutual match → chat; block/report; session revoke; account deletion.
- **Security-focused cases:** guessed IDs, nonmember post access, hidden profile/media access, cross-account sessions, rate limits, CSRF, and privileged-route access.
- **Operational tests:** restore a backup, simulate email failure, retry a notification job, and verify a failed migration prevents an unsafe rollout.

Use synthetic users and disposable databases in automated tests. Do not copy real dating profiles, messages, or student emails into test fixtures or logs.

### Per-change checks

- Run backend tests/vet/build when backend code changes.
- Run frontend lint/typecheck when frontend code changes; check relevant native/web bundles after dependency or navigation changes.
- Use integration/UI tests for meaningful behavioral changes, rather than tests that merely mirror implementation.
- Keep dependencies locked and review audit findings when changing packages.
- Maintain `.env.example`, API documentation, and README when setup changes.
- Use focused `codex/` feature branches and descriptive commits for future work; merge reviewed, passing changes into `main`.
- Keep `.env`, credentials, binaries, local database data, and generated bundles out of Git.

## 12. Deployment and launch gates

### Deployment plan

- Select hosting, PostgreSQL, private object storage, email, and error-tracking providers within an agreed budget.
- Use separate staging and production data, accounts, credentials, and service endpoints.
- Configure HTTPS, restricted database access, production secrets, request limits, and redacted logging.
- Run controlled database migrations as a deployment step; prefer changes that remain compatible with the previous app/API version.
- Preserve compatibility with installed mobile clients; do not assume users upgrade immediately.
- Define rollback procedures and test backup restoration before inviting real users.
- Set alerts for API failures, database readiness, mail failures, job backlog, and moderation backlog.
- Validate Android on physical devices. Validate iOS on physical devices before offering an iOS release; browser/bundle checks are not native-device testing.
- Recheck current store requirements, privacy disclosures, age ratings, account deletion, and reporting/support flows before submission.

### Closed-beta readiness checklist

- [ ] Eligibility rules and verification limitations are documented and reflected in the UI.
- [ ] Privacy notice, community rules, support contact, and retention/deletion policy are available.
- [ ] Community participation and dating visibility are separate and clearly explained.
- [ ] Membership, profile, media, message, and administrator authorization tests pass.
- [ ] Blocking, reporting, moderation, and appeals/support have an assigned operator.
- [ ] Account deletion and session revocation work end to end.
- [ ] Core community and dating journeys work on target physical devices.
- [ ] Crash/error monitoring and actionable alerts are in place.
- [ ] Backup restoration and rollback procedures have been exercised.
- [ ] Beta users explicitly opt in; demo accounts/content are confined to clearly identified test environments.

## 13. Product measurement

Define event names and privacy boundaries before adding analytics. Measure aggregate behavior without recording message bodies, post drafts, photos, or raw private preferences.

| Question | Candidate measure |
| --- | --- |
| Can students get started? | Eligible onboarding completion and time to first useful action |
| Are communities useful? | Weekly active participants, posts receiving a reply, and time to first reply |
| Are conversations mutual? | Percentage of matches with a two-way conversation, using counts rather than message content |
| Is the experience comfortable? | Voluntary feedback, reported issues, and moderation response time |
| Are people returning? | Cohort retention split by community participation and dating opt-in |
| Does the service work reliably? | Error rate, measured API latency, crash-free sessions, and job delivery failures |

Set numerical targets after observing the first cohort. Treat reports and blocks as safety signals requiring context, not metrics to minimize at all costs. Ask about real-world meetups only through optional feedback; do not infer them from location tracking.

## 14. Decisions to resolve at the relevant milestone

| Decision | Proposed starting point | Needed before |
| --- | --- | --- |
| Who is eligible? | Current NITR students aged 18+; define program/graduation handling | Authentication implementation |
| How is student status established? | Verify supported student email formats and agree exceptions/re-verification | Authentication implementation |
| Can someone join only for communities? | Yes, with dating separately enabled | Onboarding design |
| Community access and identity | Members-only content; stable display identity; no anonymous posting | Community implementation |
| Launch communities | Developers, Designers, plus a small student-selected set | Community seed data |
| Dating intentions | Let users state intentions; decide supported options and reciprocal filters | Discovery implementation |
| Privacy defaults | Dating opt-in, optional badges, hidden private account data | Profile implementation |
| Moderation ownership | Named operator, scoped moderators, response targets and escalation | External beta |
| Retention and deletion | Define limits by data type and implement purge/backup policies | Collecting real user data |
| Distribution priority | Android-first beta is a proposal; confirm iOS/web scope | Release planning |
| Providers and spending limit | Compare options against expected beta use and operating budget | Deploying external services |
| First post-MVP differentiator | Select using feedback: plans, fest mode, mutual crushes, or another need | Phase 8 |

## 15. Immediate next work

1. Agree the onboarding, eligibility, identity, and visibility rules in section 14.
2. Sketch onboarding, Communities/feed, post detail/composer, and profile/privacy screens.
3. Add the migration workflow, application navigation, API conventions, and CI baseline.
4. Build the account/trust foundation.
5. Deliver the first complete community slice: verified member → join Developers/Designers → publish a post → another member replies → author receives a notification → either member can report/block.
6. Extend the same identity and authorization foundation into dating discovery, matching, and messaging.

Update this plan as decisions are made. Mark work complete only after the implemented behavior and its relevant checks have been verified.
