# Android Studio and standalone APK

The app is plain React Native 0.88.1. Android source is checked in and must not be regenerated. The default API is `https://fufu-ofqd.onrender.com`; Neon and Cloudinary credentials remain on the backend.

## Run directly in Android Studio

1. Run `npm ci` in `frontend` after cloning or changing dependencies.
2. Open **D:\developer\fufu\frontend\android** in Android Studio.
3. Set Gradle JDK to the bundled JDK 21, let Gradle sync, and select an emulator/device.
4. Select the **app** run configuration and **debug** build variant, then press **Run**.

The default debug variant embeds JavaScript and fonts, so Metro is not required. Rebuild/Run after changing JavaScript. From a terminal with `ANDROID_HOME` and `JAVA_HOME` configured, `npm run android` does the same build/install.

For optional Fast Refresh, use `npm start` in one terminal and `npm run android:metro` in another (or select **metroDebug** in Studio). This is the standard React Native Metro server.

A debug build cannot update a release-signed installation. Use the signed release script below when updating the previously distributed APK; do not uninstall it just to bypass a signature mismatch.

## Build a signed release on this computer

From the repository root, after `npm ci` in `frontend`:

```powershell
./scripts/build-android.ps1 `
  -ApiUrl 'https://fufu-ofqd.onrender.com' `
  -AndroidSdk 'D:\Android\Sdk' `
  -JavaHome 'C:\Program Files\Android\Android Studio\jbr'
```

The toolchain uses JDK 21, Android SDK/build tools 37, target SDK 36, NDK 27.1.12297006, and Gradle 9.4.1. The first native build downloads dependencies. Native compilation is bounded to one Gradle worker and two Ninja jobs; retain the CMake object-path limit of 250 for Windows.

The script uses the existing signing key, builds and verifies the APK, and writes `artifacts/android/fufu-1.0.3.apk` plus `release.json`. The package ID remains `com.priyanshunitr.fufu` with version 1.0.3 and version code 4. It includes arm64-v8a phones and x86_64 emulators. Release traffic requires HTTPS.

## Signing, configuration, and updates

Back up both `frontend/.local/android-signing/fufu-release.jks` and `credentials.json` privately. Keep the same key/package for updates. Increase `versionCode` and `versionName` in `frontend/android/app/build.gradle` for each distributed update. Release tasks refuse missing credentials and never fall back to debug signing.

`frontend/src/config.ts` holds the default public API origin. `-ApiUrl` temporarily overrides it for a release and restores the file afterwards. For local development, set `http://10.0.2.2:8080` for the Android emulator, or your computer's LAN IP for a physical phone, then rebuild. Never add backend secrets to this file.

Native sessions now use Android Keystore/iOS Keychain through react-native-keychain. Existing Expo installations need to sign in again once; server-side accounts, photos, matches, messages, and preferences are retained.

## Install

```powershell
& 'D:\Android\Sdk\platform-tools\adb.exe' install -r './artifacts/android/fufu-1.0.3.apk'
```

Sign in with an email/password account. Accounts created under code-free development login need operator-assisted password setup; see [authentication](authentication.md). If the hosted API is asleep, retry after it wakes.

## iOS and web

The matching plain React Native iOS project is checked in. On macOS, install the Gemfile dependencies, run `bundle exec pod install` in `frontend/ios`, then open `fufu.xcworkspace`. iOS native compilation must be verified on a Mac. Web remains available through `npm run web` and `npm run build:web`.

See [keeping the two clients in sync](hosting-handoff.md#keeping-the-two-clients-in-sync) for how to test the same account in Android and the browser.

## Verified build — 1.0.3

The signed APK has version code 4 and SHA-256 `e1939f9d5c09e07fa143088bff8bf29a3da4aacffe1067c0661a1914a94a476f`. Its signing certificate matches 1.0.2. Signature and 16 KiB alignment checks passed. The bundle contains the existing HTTPS API origin.

Browser checks used two Chrome pages with a local test API. They covered swipes, profile changes, messages, photo uploads, preferences and feed updates. An Android-to-browser session against the live API remains untested.

## Verified build — 1.0.2, 2026-12-06

`artifacts/android/fufu-1.0.2.apk` is 42,952,082 bytes (version code 3), built
with the photo-grid layout fix in `dac1f20` and the six-character password hints.
SHA-256: `a0f58c51bfddfcf10f63f910170b31a90d6a2a9f80c37729046df6fb007102db`.

Signature verification passed with the existing release certificate, as did
16 KiB ZIP alignment. The APK includes both arm64-v8a and x86_64, bundled JS and
fonts, the Render origin and the updated photo/password copy. The local fixture
origin and test app are absent, as are the configured backend/signing secrets.
The manifest retains minimum SDK 24, target SDK 36, no debuggable flag, disabled
backups and disabled cleartext traffic.

The production debug build installed and launched without startup errors. Escape
stopped emulator controls during visual follow-up, so the fixed three/six-photo
states and release-mode interactions still need manual confirmation.

## Verified build — 1.0.1, 2026-12-06

The plain React Native release built successfully from `e52cfb7` as
`artifacts/android/fufu-1.0.1.apk` (42,951,842 bytes, version code 2). It uses
`https://fufu-ofqd.onrender.com` and includes arm64-v8a and x86_64.

SHA-256: `6101d5008c27f3976f640f09a45295fcb8a6f528e8d8e9b8a74a91a29fb85f29`.

APK signature verification and 16 KiB ZIP alignment passed. Its signing
certificate matches the previous 1.0.0 APK, preserving the update path.
Inspection confirmed bundled JavaScript and fonts, the Render origin, absence
of the temporary fixture origin and configured backend/signing secrets, minimum
SDK 24, target SDK 36, no debuggable flag, backups disabled and cleartext traffic
disabled. The source API configuration was restored after building.

This release APK has not been installed for a release-mode interaction test;
the migration's debug startup and remaining native smoke-test limitations are
recorded in [progress](progress.md). The older build record below is historical.

## Verified build — 2026-12-05

The signed 1.0.0 APK is 57.4 MiB, with SHA-256 `e9145eb45986dfff35c8d422f63b3ddcec1b12b8e8f004ac659d3da03dc79fc4`. Android signature verification passed with the dedicated 3072-bit RSA certificate, and 16 KiB native-library alignment passed. The packaged manifest has minimum SDK 24, target SDK 36, no debuggable flag, and cleartext traffic disabled.

Inspection of the actual APK confirmed both architectures, bundled JavaScript, the Render origin, and absence of the local emulator API fallback. A scan of every packaged file found none of the configured backend/provider/signing secrets. Frontend lint and typecheck passed. The hosted API returned a connected database, password sign-in mode, the original Alex account's five discovery profiles and match, and an authenticated Cloudinary image.

Standalone emulator and physical-device smoke tests remain pending; the owner chose to test the APK directly. The temporary APK QA account was marked for deletion through the hosted API.
