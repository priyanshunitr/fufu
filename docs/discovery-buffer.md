# Buffered discovery

`GET /api/v1/discovery` returns up to 20 eligible profiles per page. Supply the response's `next_cursor` as the next request's `cursor`. The cursor uses the last profile's ID to look up the existing order by intention, shared interests, account recency and ID. A like or pass on the last card does not shift the next page. Eligibility is checked on every request.

Discover fetches the next page while browsing with ten or fewer cards ahead. It removes duplicates and ignores cards acted on during the request. The header shows the current position and how many cards are loaded. A plus sign means the API supplied a continuation cursor. Older servers without cursors can only refill the first batch as decisions free up space. Returning to Discover revalidates previously browsed pages before restoring the selected profile.

The current cover and the next 10 covers are prefetched with the existing authenticated media headers and memory-only caching. The next cover is rendered beneath the current card. A cache scope unique to each visit prevents reuse of these private photo URLs after returning from preferences, reports, or a different session. Only cover photos are prefetched; additional photos load when selected. Availability and network speed still determine how many photos can be ready, and the image cache can be evicted under memory pressure.

The next card appears when the outgoing animation finishes. Vertical browsing leaves the queue intact. A like or pass removes just the selected profile and saves the decision in the background. Failed saves retain the exact decision for retry while other cards remain usable. Permanently unavailable targets are skipped with an error. Concurrent match responses are queued instead of replacing each other. Pending decisions live in memory and may be lost if the app closes before the save completes.

Reconsider waits for pending saves before clearing passes. A failed save must be retried first. After a successful reset, Discover reloads eligible profiles and moves the latest available pass to the front, falling back to a newly available card or the current card. The other cards remain reachable by swiping up. Likes are preserved.

From `frontend/`, run `npm test` for queue behavior and `npm run test:web` for Chrome tests with mocked API requests. The Go API's discovery tests use synthetic profiles in a disposable PostgreSQL test database.
