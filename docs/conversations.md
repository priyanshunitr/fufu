# Conversations and account lifecycle

**Chats → People you liked** reads existing sent likes from `GET /api/v1/me/likes?filter=sent`. Tap a profile to view it or choose **Message** to send an introduction. Profile details include `pending_like` for the viewer's own like before a conversation exists. Chats lists people with a conversation under **Messages** and paginates the two lists independently. Opening Chats creates no threads and requires no repeat likes.

After liking an eligible profile, send one introduction with `POST /api/v1/me/likes/{user_id}/message`. The response includes the message `id` and conversation `match_id`. A reply **or** a like back opens chat for both people. A read receipt leaves the sender waiting. A mutual match is open from the start. Replying alone does not create a mutual match. Joining a community grants no messaging rights.

The inbox and conversation details include `mutual` and a viewer-specific `phase`. While an introduction is unanswered the sender sees `waiting` and the recipient sees `reply`. Both see `open` after either unlocking action. An `ended` conversation stays read-only. A like back preserves the conversation ID and messages. Message creation takes `body` (1–2,000 characters) and `client_id` (UUID). Identical retries return the same server message. The message and in-app notification are committed together.

Routes (all prefixed `/api/v1`): `GET /matches/{id}`, `GET/POST /matches/{id}/messages`, `PUT /matches/{id}/read` with `message_id`, `DELETE /matches/{id}/inbox` for ended conversations, `GET/PUT /me/notification-preferences` with separate `community` and `dating` booleans. Lists use cursor pagination. The UI polls every five seconds only while the conversation is focused and the app is active, and reconnects on foregrounding.

Unread counts use a monotonic server message sequence. Read updates never move backwards. Unmatching stops sending and leaves reportable read-only history. Hiding an ended conversation removes it only from that person's inbox. Blocking hides communication in both directions and ends the match; unblocking does not recreate it. `POST /reports` also accepts a `message_id`; report evidence is copied at submission, and scoped community moderators cannot inspect private-message reports.

## Deletion

Request a fresh code through the normal email-code route, then `DELETE /me` with `code` and `confirmation: DELETE`. Successful verification consumes the code, sets the account to deleting, disables discovery, ends matches, revokes every session and creates a cleanup job in one transaction. A deleting account cannot sign in again while cleanup is pending.

Run `go run ./cmd/worker` from backend alongside the API. It processes deletion jobs every 30 seconds. `--once` runs a single pass for operations/tests. The job removes owned media files, posts, messages, matches, account-associated reports/support requests and the account. Replies on other people's posts become anonymous empty tombstones. Failed media deletion leaves the job queued for another attempt. Orphan image files older than 24 hours are cleaned separately to avoid racing an upload. Expired credentials/rate limits are cleaned, and notifications/resolved support requests expire after 30 days.

This local policy does not claim legal compliance or erase independent backups. Production retention, narrowly retained moderation evidence, backup expiry, and provider deletion must be settled before launch.

## Support

Signed-in users submit `/support/tickets` and read `/me/support`. A public, rate-limited `/support/appeals` accepts requests from unavailable accounts without confirming account existence. Public appeal identity is unverified. Recently authenticated platform moderators review `/admin/support`; administrators can explicitly restore a suspended account after review. Responses to signed-in requests appear in the app. No email is sent and no support response time is promised in this local build. Assign an operator and contact channel before release.

Tests cover private conversation isolation, concurrent retries, read/unread behavior, unmatch reporting, notification preferences, block/unblock behavior, revoked sessions, and repeatable database/file cleanup. Browser QA verifies persisted messages after reload using synthetic local accounts.
