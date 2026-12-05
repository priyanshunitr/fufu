# Buffered discovery

6 December 2026.

Discover retains the API's existing batch of up to 20 profiles instead of fetching a replacement after every swipe. At 15 remaining, it starts a background refill while keeping the existing cards visible. Incoming profiles are deduplicated against the queue and decisions made during the request. A smaller exhausted pool does not trigger a request after every swipe; Check again or returning to Discover revalidates availability.

The current cover and the next 10 covers are prefetched with the existing authenticated media headers and memory-only caching. The next cover is rendered beneath the current card. A cache scope unique to each visit prevents reuse of these private photo URLs after returning from preferences, reports, or a different session. Only cover photos are prefetched; additional photos load when selected. Availability and network speed still determine how many photos can be ready, and the image cache can be evicted under memory pressure.

The next card appears when the outgoing animation finishes. Saving the like/pass happens in the background. Failed saves pause further swipes and retain the exact decision for an idempotent retry. Permanently unavailable targets are skipped with an error. Concurrent match responses are queued instead of replacing each other. Pending decisions live in memory, not a persistent offline outbox; force-closing the app before an unsaved decision succeeds does not guarantee it is saved.

Reconsidering passes is disabled while decisions are pending or failed. Returning to Discover aborts obsolete fetches and reloads eligibility. Backend validation remains authoritative; no backend or database changes were needed.

Validation: 10 queue tests cover delayed saves, early refills, duplicate/stale responses, small pools, retry behavior, unavailable profiles, refocus and out-of-order matches. All 16 frontend tests, typecheck, lint and Android JavaScript export pass. Native-device performance testing and a rebuilt APK remain separate from this source change.
