# Dating discovery

Dating is off until a member saves a complete profile and explicitly enables it. An enabled profile needs a 10–500 character bio, one private photo, gender, one or more gender preferences, an age range within 18–120, and intention. The prompt is optional. Removing the last photo pauses discovery.

Discovery enforces reciprocal age/gender preferences, active accounts, photos and visibility; it excludes prior decisions, any existing match and blocks in either direction. Candidates are ordered by compatible intentions, shared interests and recency. No synthetic compatibility percentage is shown. Shared community names appear only when both people opt in. Private account fields and exact preferences never appear in the public dating response.

`GET/PUT /me/dating-profile`, `DELETE /me/dating-profile/discovery` (pause), `GET /discovery`, `GET /dating-profiles/{id}`, `POST /dating-actions` (`target_id`, `action: like|pass`), `DELETE /me/passes` (explicitly reconsider passes), `GET /matches`, `DELETE /matches/{id}`. Prefix all routes with `/api/v1`.

**Likes** shows Sent, Received and Matches via `GET /me/likes?filter=sent|received|matches`. The first two lists show one-sided likes for visible profiles. Use `DELETE /me/likes/{user_id}` to undo a sent like before a conversation starts. From Sent you can send [one introduction](conversations.md). The recipient can reply or like back to unlock chat. Matches shows active mutual likes, while `GET /matches` serves the Chats inbox including introductions. Migration `0007_introductions.sql` preserves existing matches as mutual.

Like/pass decisions persist. Identical repeated likes are safe. Sorted participant row locks and a unique canonical user pair ensure simultaneous mutual likes create one match. Match notifications are inserted in the same transaction with unique deduplication keys.

Pausing preserves existing matches and their profile access. Unmatching ends access to the dating profile/photos and never recreates the pair automatically. Blocking ends any match and hides content in both directions; unblocking does not restore that match. Communities confer no dating-photo access.

Tests exercise reciprocal discovery, private response fields, photo permissions, paused visibility, concurrent mutual likes and notification deduplication, unmatch and photo revocation. Native bundle compilation is checked separately from device testing.
