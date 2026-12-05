# Android release APK

The standalone app uses `https://fufu-ofqd.onrender.com` for its API. It does not need Expo Go, Metro, a running local backend, or an Expo account. Neon and Cloudinary remain server-side services; their credentials are never included in the app.

## Build on this Windows computer

Install the frontend dependencies with `npm ci` in `frontend/` first. From the repository root, run:

```powershell
./scripts/build-android.ps1 `
  -ApiUrl 'https://fufu-ofqd.onrender.com' `
  -AndroidSdk 'D:\Android\Sdk' `
  -JavaHome 'C:\Program Files\Android\Android Studio\jbr'
```

The current Expo 58 / React Native 0.88 toolchain uses JDK 21, Android SDK platform/build tools 37, and NDK 27.1.12297006. Gradle can download missing SDK packages when their licenses have been accepted. The first native build also downloads Gradle and Maven dependencies.

The script runs one Gradle worker with Kotlin compilation in-process. A config plugin caps Ninja at two compiler/linker jobs per module to avoid exhausting Windows memory; Gradle's worker limit alone does not constrain Ninja. It also limits CMake object paths to 250 characters, keeping generated filenames within the older SDK-bundled Ninja's Windows path limit while leaving room for generated component names.

The script generates the Android project through Expo, builds a release with bundled JavaScript, verifies its signature, and writes:

- `artifacts/android/fufu-1.0.0.apk`
- `artifacts/android/release.json` with the API origin, package/version, file size, architectures and SHA-256 checksum.

The package is `com.priyanshunitr.fufu`, version 1.0.0 / version code 1. This APK includes `arm64-v8a` for 64-bit Android phones and `x86_64` for the emulator. It does not include 32-bit Android architectures. Release traffic requires HTTPS.

## Signing and updates

The first build generates a dedicated release key under `frontend/.local/android-signing/`. Back up **both** `fufu-release.jks` and `credentials.json` in private, durable storage. They are ignored by Git, as are generated native projects and APK artifacts. Never share the credentials file with APK testers.

Keep this signing key and package name for future updates. Increase `expo.android.versionCode` in `frontend/app.json` for each distributed update. The build script refuses incomplete signing files; the config plugin refuses a release without its signing environment rather than falling back to the Expo template's debug key.

An API origin change requires a new APK build. Use `-ApiUrl` to select another HTTPS origin. Do not add backend `.env` variables or private provider keys to the frontend.

## Install and test

Copy the APK to an Android device and open it to install, allowing installation from that file source when Android prompts. On a connected emulator/device, installation can also be performed with:

```powershell
& 'D:\Android\Sdk\platform-tools\adb.exe' install -r './artifacts/android/fufu-1.0.0.apk'
```

Sign in with an email/password account, or create a new account. Accounts originally created with code-free local login need an operator-assisted password setup; see [authentication](authentication.md). They cannot be claimed simply by re-registering the same email.

If the Render service is on the free plan, an idle service can take about a minute to wake up. The app may show a timeout during that first request; retry after it wakes. See [Render's idle service behavior](https://render.com/docs/free#spinning-down-on-idle).

Physical-device QA and store submission are separate from producing this APK. Hosting/worker operations remain in the [hosting handoff](hosting-handoff.md).

## Verified build — 2026-12-05

The signed 1.0.0 APK is 57.4 MiB, with SHA-256 `e9145eb45986dfff35c8d422f63b3ddcec1b12b8e8f004ac659d3da03dc79fc4`. Android signature verification passed with the dedicated 3072-bit RSA certificate, and 16 KiB native-library alignment passed. The packaged manifest has minimum SDK 24, target SDK 36, no debuggable flag, and cleartext traffic disabled.

Inspection of the actual APK confirmed both architectures, bundled JavaScript, the Render origin, and absence of the local emulator API fallback. A scan of every packaged file found none of the configured backend/provider/signing secrets. Frontend lint and typecheck passed. The hosted API returned a connected database, password sign-in mode, the original Alex account's five discovery profiles and match, and an authenticated Cloudinary image.

Standalone emulator and physical-device smoke tests remain pending; the owner chose to test the APK directly. The temporary APK QA account was marked for deletion through the hosted API.
