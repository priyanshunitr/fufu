# Cloudinary photo storage

The Go API uploads re-encoded JPEGs to Cloudinary as **authenticated** assets. Neon stores photo IDs and ownership; no Cloudinary secret or signed download URL is sent to the frontend. Every photo read goes through the API's existing ownership/discovery/match/block checks, with `Cache-Control: private, no-store`.

The server fetches the original through a signed, one-minute private download URL. Cloudinary documents this API delivery as uncached and charged at twice its normal delivery bandwidth, so include that in your hosting/Cloudinary budget. This preserves immediate application access checks. See [authenticated media and private downloads](https://cloudinary.com/documentation/control_access_to_media).

## Credentials

In the [Cloudinary Console](https://console.cloudinary.com/), find **Cloud name** on the dashboard and open **Settings → API Keys** for the API key/secret. Cloudinary may require an email confirmation code. Save values only in ignored `backend/.env`, or your host's secret settings:

```dotenv
MEDIA_STORAGE=local
CLOUDINARY_CLOUD_NAME=your_cloud_name
CLOUDINARY_API_KEY=your_api_key
CLOUDINARY_API_SECRET=your_api_secret
CLOUDINARY_PREFIX=fufu/photos/
```

Use the same values for the API, migration command and cleanup worker. Use a distinct prefix/product environment for staging. Do not change the prefix after uploading unless you deliberately migrate the corresponding files. Do not add credentials to `frontend/.env` or any `EXPO_PUBLIC_` variable. No unsigned upload preset is needed.

The runtime needs permission to upload, download and destroy authenticated images, plus Admin API listing within the configured prefix. Keep other projects outside this prefix. Prefer a dedicated restricted key for deployment; the local integration can use an existing key without creating or changing account permissions.

## Migrate the existing local photos

1. Stop the API and worker so uploads and deletions cannot race the copy.
2. From `backend/`, run `go run ./cmd/media-migrate`.
3. Run `go run ./cmd/media-migrate -verify-only`.
4. Only after both succeed, set `MEDIA_STORAGE=cloudinary` and restart the API and worker.

The migration compares each downloaded original byte for byte, preserves the current IDs and local source files, skips matching remote copies, and refuses to overwrite conflicting images. If interrupted, rerun it before switching. Local source files are a temporary migration backup, not a second live storage backend. Account deletion after the switch only purges the active provider; retire the migration backup under your retention policy. Do not switch back to local after new Cloudinary-only uploads without copying those assets back first.

## Deletion and cleanup

Uploads explicitly disable asset backups and overwriting. Deletion requests destroy authenticated assets with cache invalidation. Missing assets are treated as success so cleanup can retry. A failed photo removal loses app visibility immediately and is retried by orphan cleanup; account deletion jobs remain pending if storage deletion fails.

The worker processes account deletion every 30 seconds and scans the app's orphan prefix hourly (500 images per page). Unreferenced images older than 24 hours are removed. Startup validates credentials with one scoped listing. This avoids listing the whole account or using the Admin API on every image read. Run `go run ./cmd/worker -once` for an immediate pass. Monitor worker failures and Cloudinary usage; large libraries may need a resumable scan strategy.

Do not enable backups or externally change assets to public delivery without revisiting privacy/deletion handling. Cloudinary's own infrastructure retention is governed by its service terms, separate from application asset deletion.

## Verification

Unit tests exercise real SDK requests against a fake HTTP server: signatures, authenticated delivery, no overwrite/backups, pagination isolation, retryable deletion and sanitized errors. Existing application tests cover who may view photos and account cleanup.

To explicitly check the configured Cloudinary account, from `backend/`:

```powershell
$env:CLOUDINARY_TEST_LIVE='true'
go test ./internal/media -run '^TestCloudinaryLive$' -v -count=1
Remove-Item Env:CLOUDINARY_TEST_LIVE
```

This uploads a generated test JPEG, verifies its exact private download, checks that unsigned original/transformed URLs are denied, and removes the test asset. It does not change account permissions or touch unrelated photos.
