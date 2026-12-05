# API conventions

- Product endpoints live under `/api/v1`. Health checks remain `/health/live` and `/health/ready`.
- JSON errors use `{ "error": { "code": "...", "message": "..." } }`. Never return SQL errors or credentials.
- Successful collection responses use `{ "items": [], "next_cursor": null }`.
- Cursor pagination uses descending server creation time and ID, with a capped page size. Cursor values are validated before SQL execution.
- Native requests use an opaque bearer session. Web uses HttpOnly cookies and an explicit same-origin/CSRF policy. Authorization always runs server-side.
- Inputs have bounded body/field lengths. Unknown JSON fields are rejected. Retryable creation operations use client IDs or idempotent PUT/DELETE semantics.
- Health checks disclose availability only. Protected reads apply membership, block, ownership, and active-account checks on every request.
- SQL migrations are immutable after application, checksum-verified, and transactionally applied with a database advisory lock. Run the migration command before starting a new API version.
