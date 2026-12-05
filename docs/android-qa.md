# Android emulator verification — 5 December 2026

Historical pre-migration QA. The current app uses plain React Native; see [Android setup](android-release.md).

Tested the local app in Expo Go (SDK 58) on the existing Pixel_8a Android 14 / API 34 emulator. PostgreSQL, the Go API, worker, and Mailpit ran locally. The emulator used `http://10.0.2.2:8080`; Metro ran on port 8082.

The primary account, `android.alex.20261205@example.test` (Android QA Alex), was created, signed in, and exercised through the Android UI using ADB input, accessibility dumps, and screenshots. A second synthetic account, Android QA Sam, was prepared through the local API to supply reciprocal likes, replies, and messages. This was one emulator plus an API-driven counterpart, not two devices. No real email was delivered and no real people's profiles or photos were used.

## Results

| Flow | Observed result |
| --- | --- |
| Email sign-in | Requested a code in the emulator, retrieved the captured Mailpit message, and verified it in the app. |
| Adult onboarding | Saved the synthetic display name, birthday, and rules acceptance; reached Communities. |
| Community profile | Saved a bio and Design/Development interests; values persisted and were returned by the API. |
| Community directory/membership | Explored communities and joined Developers; the member count increased and the composer became available. |
| Posts | Created a synthetic post, liked it, and edited its title; content and reaction count persisted. |
| Discussion | Posted an Android reply; the counterpart posted a second reply; the discussion displayed both in its reply count. |
| Edit indicators | Confirmed unedited posts/replies have no Edited label, and editing a post adds the label. |
| Native photo selection/upload | Selected a synthetic image in Android's photo picker, cropped it, uploaded it, and verified the stored JPEG. |
| Private photo display | Visually confirmed the owner's uploaded image and the matched person's image render on Android after the fixes below. |
| Dating preferences | Saved bio, prompt, gender, reciprocal preferences, shared-community visibility, and explicit discovery opt-in. |
| Discovery | Displayed the compatible synthetic account, shared Design/Development interests, and shared Developers community. |
| Mutual matching | A counterpart like followed by an Android like created one active match and the mutual-match confirmation. |
| Chat | Sent a message from Android; confirmed receipt via the counterpart; displayed the incoming reply and outgoing Read status. |
| Unread state | A new message sent while the conversation was closed produced 1 unread; opening it reduced the server-side unread count to 0. |
| Notifications | Displayed discussion-reply, mutual-match, and message notifications; a discussion notification opened the correct post with two replies. |
| Notification preferences | Disabled community notifications, saved, reopened to verify persistence, then restored both preferences to enabled. |
| Session persistence | Reloaded Expo; SecureStore restored the signed-in account and persisted community content. |
| Pause discovery | Paused from Discover; the existing match and its private profile remained accessible. |
| Report submission | Submitted a clearly labeled synthetic report under Other; received confirmation and verified an open report in the account API. |

## Bugs fixed during the run

1. **Android uploads rejected URI descriptors.** Expo SDK 58's global fetch rejected the old `{uri, name, type}` FormData value with `Unsupported FormDataPart implementation`. Native uploads now use an `expo-file-system` File; the browser continues to use the picker-provided File. The Android select → crop → upload sequence then succeeded. This follows the [SDK 58 file upload API](https://docs.expo.dev/versions/v58.0.0/sdk/filesystem/#uploading-files-using-expofetch).
2. **Private images were blank on Android.** React Native Image requests returned HTTP 401 despite the source containing authorization headers. Both private-photo surfaces now use Expo Image; the same authenticated sources rendered successfully. `cachePolicy="none"` avoids retaining private images in its image cache. See [Expo Image source headers and cache policy](https://docs.expo.dev/versions/v58.0.0/sdk/image/).
3. **New posts/replies were incorrectly marked Edited.** The API returns null for an absent edit timestamp. The frontend types and display condition now handle that explicitly; verified before and after an actual post edit.

## Build checks and limits

Frontend lint, TypeScript, Android/iOS/web exports, and Expo Doctor (20/20) passed after the final fixes. The first Doctor attempt hit a temporary DNS failure for exp.host; a retry completed successfully. Dependency installation reported zero known vulnerabilities. Backend code was unchanged in this run.

This is a local functional smoke test, not a signed release or physical-device test. iOS runtime behavior, offline/retry edge cases, accessibility with TalkBack, load, push delivery, production providers, moderator MFA workflows, blocking/unmatching, and account deletion were not exercised on the emulator in this run. The existing backend integration coverage remains separate from this UI evidence.

Screenshots and synthetic fixture helpers are retained locally under ignored `backend/.local/android-qa/`; session credentials and local fixtures are not committed.

The emulator is left signed in as Android QA Alex. Its dating discovery is paused, notifications are enabled, and the match/conversation with Android QA Sam remains available for further local testing.
