# Communities and discussions

Authenticated adults can browse the community directory. Joining grants access to its posts, replies and feed. The six initial communities are Developers, Designers, Music, Gaming, Photography and Sports.

Posts allow an optional 120-character title and 4,000-character body. Replies allow 1,000 characters and one level of threading. Post/reply creation takes a client UUID; identical retries return the existing record. Reactions and memberships are idempotent. Feeds use stable descending timestamp/ID cursors with 30 items per page.

Leaving removes read/write participation, while Profile → Your posts / Your replies retains ownership management. Archived communities remain readable to existing members; new content and joins stop. Deletions leave reply tombstones. Block checks apply in both directions across feed, details, replies and notifications. Content removal preserves the report's original evidence for staff review.

Key routes: `GET /communities`, `GET /communities/{id}`, `PUT/DELETE /communities/{id}/membership`, `GET /feed`, `GET/POST /communities/{id}/posts`, `GET/PATCH/DELETE /posts/{id}`, `GET/POST /posts/{id}/comments`, `PATCH/DELETE /comments/{id}`, `PUT/DELETE /posts/{id}/reaction`, `GET /me/posts`, `GET /me/comments`, `GET /notifications`, `PUT /notifications/{id}/read`. Prefix all with `/api/v1`. List endpoints expose `items` and `next_cursor`.

Reports accept exactly one of `user_id`, `post_id`, `comment_id`, plus `category` and `details`. Content reports retain a snapshot. Moderators can review, warn or remove reported content; platform moderators can suspend ordinary accounts. Every decision records the actor, note and timestamp. Scoped moderators cannot see unrelated reports or suspend accounts. All moderation requires recent TOTP verification.

Local scoped moderator provisioning, after onboarding: `go run ./cmd/admin --email moderator@example.test --community developers`. Omit `--community` for a platform administrator. Authenticator provisioning data is private and must never be committed. Existing provisioned accounts are not overwritten. Administrator-only community creation/update endpoints are `POST /admin/communities` and `PATCH /admin/communities/{id}`; send name, description, rules and slug (creation) or status (update).

Verification covers membership isolation, owner permissions after leaving, stable pagination, archived read-only behavior, duplicate replies/reactions/notifications, bidirectional blocks, report evidence and scoped moderation. Browser QA uses clearly labelled synthetic local posts.
