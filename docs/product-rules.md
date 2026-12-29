# Product rules

These implementation defaults reflect the owner's 5 December clarification: fufu is open beyond NITR, and will be built locally before providers are selected.

- Adults aged 18+ can join with a valid email; no institute domain restriction. Development sign-in temporarily skips email verification; the address selects a local test account and does not prove ownership. Staging/production retain email-code verification, which means control of an inbox, not proof of student status or identity.
- Community participation is independent of dating. Dating starts disabled. Gender, preferences, birthday, and private photos never appear in community responses.
- Community directory metadata is visible to members of the app; post content requires community membership. Authors may manage their own content after leaving.
- Posts are plain text (4,000 characters), comments 1,000 characters, with one reply level. Each post belongs to one community. A post reaction is distinct from a dating like.
- Archived communities are read-only. Suspended users cannot authenticate or interact. Blocks hide content and prevent interactions in both directions.
- Dating requires a complete adult profile, at least one photo, and reciprocal preferences. Passed people remain excluded until the user changes the action. Unmatched pairs are not recreated automatically.
- A dating like allows one introduction. A reply or mutual like unlocks chat for both participants. Ending the conversation stops sending and preserves reporting. Community membership grants no messaging rights.
- Members may remove their own content and accounts. Deleted comments can leave a text-free tombstone to preserve replies. Deletion immediately revokes access; physical cleanup is retried by a worker.
- Local email goes only to a local Mailpit inbox. External delivery, public beta, provider spending, and store submission remain inactive until configured.
- Support and moderation contacts, production retention limits, and provider details must be supplied before real-user release.

## Access matrix

| Resource | Guest | Signed-in adult | Community member | Active match participant | Authorized moderator |
| --- | --- | --- | --- | --- | --- |
| Health / sign-in | Yes | Yes | Yes | Yes | Yes |
| Own account | No | Owner only | Owner only | Owner only | No blanket access |
| Community directory | No | Yes | Yes | Yes | Yes |
| Community posts | No | Own managed content only | Read/create; edit own | Membership still required | Assigned scope |
| Dating profile | No | Only discoverable, reciprocally eligible targets or own profile | No extra rights | Matched profile access, subject to blocks | Report evidence only |
| Messages | No | Own introductions and conversations only | No extra rights | Own match only | Reported evidence only |
| Reports | No | Create and view own status | Same | Same | Assigned scope |
| Roles/account sanctions | No | No | No | No | Platform/admin scope |

## Screen flow

Welcome → email verification → adult onboarding → Communities. Persistent tabs: Communities, Discover, Chats, Profile. Authenticated deep links recheck permissions on the API. Profile exposes privacy, sessions, notifications, blocked accounts, own content, deletion, and support. Community and post screens expose contextual report/block controls.
